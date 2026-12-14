package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}
type jwks struct {
	Keys []jwk `json:"keys"`
}
type keyEntry struct {
	key any
	alg string
}

type KeySet struct {
	url         string
	client      *http.Client
	mu          sync.Mutex
	keys        map[string]keyEntry
	expires     time.Time
	nextRefresh time.Time
}

func NewKeySet(url string, client *http.Client) *KeySet {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &KeySet{url: url, client: client}
}

func (s *KeySet) Key(ctx context.Context, kid, alg string) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if k, ok := s.keys[kid]; now.Before(s.expires) && ok && (k.alg == "" || k.alg == alg) {
		return k.key, nil
	}
	if now.Before(s.nextRefresh) {
		return nil, errors.New("signing key unavailable")
	}
	s.nextRefresh = now.Add(5 * time.Second)
	if err := s.refresh(ctx); err != nil {
		return nil, err
	}
	if k, ok := s.keys[kid]; ok && (k.alg == "" || k.alg == alg) {
		return k.key, nil
	}
	return nil, errors.New("signing key not found")
}

func (s *KeySet) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return errors.New("JWKS request could not be created")
	}
	res, err := s.client.Do(req)
	if err != nil {
		return errors.New("JWKS endpoint unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("JWKS endpoint returned an unsuccessful status")
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		return errors.New("JWKS response was invalid")
	}
	var data jwks
	if err := json.Unmarshal(body, &data); err != nil {
		return errors.New("JWKS response was invalid")
	}
	keys := make(map[string]keyEntry, len(data.Keys))
	for _, item := range data.Keys {
		if item.Kid == "" || item.Use != "" && item.Use != "sig" {
			continue
		}
		key, err := parseJWK(item)
		if err == nil {
			keys[item.Kid] = keyEntry{key: key, alg: item.Alg}
		}
	}
	if len(keys) == 0 {
		return errors.New("JWKS contained no supported signing keys")
	}
	ttl := 5 * time.Minute
	if v := res.Header.Get("Cache-Control"); v != "" {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "max-age=") {
				if n, e := strconv.Atoi(strings.TrimPrefix(part, "max-age=")); e == nil {
					if n < 60 {
						n = 60
					}
					if n > 600 {
						n = 600
					}
					ttl = time.Duration(n) * time.Second
				}
			}
		}
	}
	s.keys = keys
	s.expires = time.Now().Add(ttl)
	return nil
}

func parseJWK(k jwk) (any, error) {
	switch k.Kty {
	case "RSA":
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, err
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, err
		}
		if len(e) == 0 || len(n) < 256 {
			return nil, errors.New("invalid RSA key size")
		}
		ev := 0
		for _, b := range e {
			ev = ev<<8 | int(b)
		}
		if ev < 3 || ev%2 == 0 {
			return nil, errors.New("invalid RSA exponent")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: ev}, nil
	case "EC":
		if k.Crv != "P-256" {
			return nil, errors.New("unsupported elliptic curve")
		}
		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, err
		}
		y, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, err
		}
		curve := elliptic.P256()
		if !curve.IsOnCurve(new(big.Int).SetBytes(x), new(big.Int).SetBytes(y)) {
			return nil, errors.New("invalid EC point")
		}
		return &ecdsa.PublicKey{Curve: curve, X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}, nil
	default:
		return nil, errors.New("unsupported JWK key type")
	}
}
