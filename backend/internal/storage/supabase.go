package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const SignedURLTTL = 60 * time.Second
const MaxUploadBytes int64 = 10 << 20

type ObjectStore interface {
	Put(context.Context, string, string, int64, io.Reader) error
	CreateSignedDownloadURL(context.Context, string, time.Duration) (string, error)
}
type ObjectDeleter interface {
	Delete(context.Context, string) error
}
type ObjectReader interface {
	Read(context.Context, string, int64) ([]byte, error)
}
type MembershipChecker interface {
	IsMember(context.Context, string, string) (bool, error)
}

type AuthorizedDownloader struct {
	Store      ObjectStore
	Membership MembershipChecker
}

type StoredUpload struct {
	ObjectKey        string
	OriginalFilename string
	MediaType        string
	SizeBytes        int64
	SHA256           string
}

type AuthorizedUploader struct {
	Store      ObjectStore
	Membership MembershipChecker
}

func (u AuthorizedUploader) Upload(ctx context.Context, actorID, agreementID, objectID, filename, mediaType string, size int64, body io.Reader) (StoredUpload, error) {
	if u.Store == nil || u.Membership == nil || body == nil {
		return StoredUpload{}, errors.New("storage authorization is unavailable")
	}
	if err := ValidateUpload(filename, mediaType, size); err != nil {
		return StoredUpload{}, err
	}
	if err := ValidateUUID(agreementID); err != nil {
		return StoredUpload{}, errors.New("invalid agreement identifier")
	}
	if err := ValidateUUID(objectID); err != nil {
		return StoredUpload{}, errors.New("invalid object identifier")
	}
	member, err := u.Membership.IsMember(ctx, actorID, agreementID)
	if err != nil {
		return StoredUpload{}, errors.New("membership could not be verified")
	}
	if !member {
		return StoredUpload{}, errors.New("agreement membership required")
	}
	key := BuildObjectKey(agreementID, objectID)
	limited := io.LimitReader(body, MaxUploadBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil || int64(len(data)) != size || int64(len(data)) > MaxUploadBytes {
		return StoredUpload{}, errors.New("uploaded file size did not match its declared size")
	}
	if err := ValidateContent(mediaType, data); err != nil {
		return StoredUpload{}, err
	}
	if err := u.Store.Put(ctx, key, mediaType, size, bytes.NewReader(data)); err != nil {
		return StoredUpload{}, err
	}
	digest := sha256.Sum256(data)
	return StoredUpload{ObjectKey: key, OriginalFilename: filename, MediaType: mediaType, SizeBytes: size, SHA256: hex.EncodeToString(digest[:])}, nil
}

func ValidateUpload(filename, mediaType string, size int64) error {
	if filename == "" || len(filename) > 255 || filename == "." || filename == ".." || strings.ContainsAny(filename, "/\\\r\n\x00") {
		return errors.New("invalid original filename")
	}
	if size < 1 || size > MaxUploadBytes {
		return errors.New("file size must be between 1 byte and 10 MiB")
	}
	parsed, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		return errors.New("unsupported file type")
	}
	parsed = strings.ToLower(parsed)
	extension, ok := allowedMediaTypes[parsed]
	if !ok || !containsFold(extension, filepath.Ext(filename)) {
		return errors.New("file type and filename extension are not allowed")
	}
	return nil
}

func ValidateContent(mediaType string, data []byte) error {
	parsed, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		return errors.New("unsupported file type")
	}
	switch strings.ToLower(parsed) {
	case "application/pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return errors.New("file content does not match declared PDF type")
		}
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		if !bytes.HasPrefix(data, []byte{'P', 'K', 3, 4}) {
			return errors.New("file content does not match declared DOCX type")
		}
	case "image/jpeg":
		if len(data) < 3 || !bytes.Equal(data[:3], []byte{0xff, 0xd8, 0xff}) {
			return errors.New("file content does not match declared JPEG type")
		}
	case "image/png":
		if !bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
			return errors.New("file content does not match declared PNG type")
		}
	case "text/plain":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return errors.New("text file is not valid UTF-8 text")
		}
	default:
		return errors.New("unsupported file type")
	}
	return nil
}

func containsFold(options []string, value string) bool {
	for _, option := range options {
		if strings.EqualFold(option, value) {
			return true
		}
	}
	return false
}

func BuildObjectKey(agreementID, objectID string) string {
	return "agreements/" + strings.ToLower(agreementID) + "/objects/" + strings.ToLower(objectID)
}

func ValidateUUID(value string) error {
	if !uuidPattern.MatchString(value) {
		return errors.New("invalid UUID")
	}
	return nil
}

func ValidateAgreementObjectKey(agreementID, key string) error {
	if err := ValidateUUID(agreementID); err != nil {
		return errors.New("invalid agreement identifier")
	}
	if err := ValidateObjectKey(key); err != nil {
		return err
	}
	if !objectPathPattern.MatchString(key) || !strings.HasPrefix(key, "agreements/"+strings.ToLower(agreementID)+"/objects/") {
		return errors.New("object key is outside the agreement namespace")
	}
	return nil
}

func (d AuthorizedDownloader) DownloadURL(ctx context.Context, actorID, agreementID, key string) (string, error) {
	if d.Store == nil || d.Membership == nil {
		return "", errors.New("storage authorization is unavailable")
	}
	if err := ValidateAgreementObjectKey(agreementID, key); err != nil {
		return "", err
	}
	member, err := d.Membership.IsMember(ctx, actorID, agreementID)
	if err != nil {
		return "", errors.New("membership could not be verified")
	}
	if !member {
		return "", errors.New("agreement membership required")
	}
	return d.Store.CreateSignedDownloadURL(ctx, key, SignedURLTTL)
}

type Supabase struct {
	BaseURL    string
	BackendKey string
	Bucket     string
	Client     *http.Client
}

func (s Supabase) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
}

func ValidateObjectKey(key string) error {
	if key == "" || len(key) > 1024 || strings.HasPrefix(key, "/") || strings.Contains(key, "\\") || strings.Contains(key, "?") || strings.Contains(key, "#") || strings.Contains(key, "://") {
		return errors.New("invalid private object key")
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("invalid private object key")
		}
	}
	for _, segment := range strings.Split(key, "/") {
		if !objectSegmentPattern.MatchString(segment) {
			return errors.New("invalid private object key")
		}
	}
	return nil
}

func (s Supabase) Put(ctx context.Context, key, contentType string, size int64, body io.Reader) error {
	if err := s.validate(key); err != nil {
		return err
	}
	if size < 1 || size > MaxUploadBytes || !isAllowedMediaType(contentType) || body == nil {
		return errors.New("upload metadata is invalid")
	}
	if s.BackendKey == "" {
		return errors.New("storage backend is not configured")
	}
	endpoint, err := s.objectEndpoint(key)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(body, MaxUploadBytes+1))
	if err != nil || int64(len(data)) != size || int64(len(data)) > MaxUploadBytes {
		return errors.New("upload size did not match declared metadata")
	}
	if err := ValidateContent(contentType, data); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return errors.New("storage request could not be created")
	}
	if !strings.HasPrefix(s.BackendKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.BackendKey)
	}
	req.Header.Set("apikey", s.BackendKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "false")
	res, err := s.client().Do(req)
	if err != nil {
		return errors.New("private storage is unavailable")
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("private storage returned status %d", res.StatusCode)
	}
	return nil
}

func (s Supabase) Delete(ctx context.Context, key string) error {
	if err := s.validate(key); err != nil {
		return err
	}
	endpoint, err := s.objectEndpoint(key)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", s.BackendKey)
	if !strings.HasPrefix(s.BackendKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.BackendKey)
	}
	resp, err := s.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return errors.New("private object delete failed")
	}
	return nil
}

// Read is server-only. The caller checks ownership and expected content digest.
func (s Supabase) Read(ctx context.Context, key string, size int64) ([]byte, error) {
	if err := s.validate(key); err != nil {
		return nil, err
	}
	if size < 1 || size > MaxUploadBytes || s.BackendKey == "" {
		return nil, errors.New("invalid private read")
	}
	endpoint, err := s.objectEndpoint(key)
	if err != nil {
		return nil, err
	}
	endpoint = strings.Replace(endpoint, "/storage/v1/object/", "/storage/v1/object/authenticated/", 1)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("private read could not be created")
	}
	req.Header.Set("apikey", s.BackendKey)
	if !strings.HasPrefix(s.BackendKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.BackendKey)
	}
	res, err := s.client().Do(req)
	if err != nil {
		return nil, errors.New("private storage is unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("private storage read failed")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, size+1))
	if err != nil || int64(len(data)) != size {
		return nil, errors.New("private object size changed")
	}
	return data, nil
}

func (s Supabase) CreateSignedDownloadURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if err := s.validate(key); err != nil {
		return "", err
	}
	if s.BackendKey == "" {
		return "", errors.New("storage backend is not configured")
	}
	if ttl <= 0 || ttl > SignedURLTTL {
		return "", errors.New("signed URL lifetime exceeds policy")
	}
	endpoint, err := s.signedObjectEndpoint(key)
	if err != nil {
		return "", err
	}
	payload, _ := json.Marshal(map[string]int64{"expiresIn": int64(ttl / time.Second)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", errors.New("storage request could not be created")
	}
	if !strings.HasPrefix(s.BackendKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.BackendKey)
	}
	req.Header.Set("apikey", s.BackendKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client().Do(req)
	if err != nil {
		return "", errors.New("private storage is unavailable")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<10))
	if err != nil || len(body) >= 16<<10 {
		return "", errors.New("storage response was invalid")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("private storage returned status %d", res.StatusCode)
	}
	var response struct {
		SignedURL string `json:"signedURL"`
	}
	if err := json.Unmarshal(body, &response); err != nil || response.SignedURL == "" {
		return "", errors.New("storage response did not include a signed URL")
	}
	return s.validateSignedURL(response.SignedURL)
}

func (s Supabase) validate(key string) error {
	if err := ValidateObjectKey(key); err != nil {
		return err
	}
	if !objectPathPattern.MatchString(key) {
		return errors.New("object key must use the server-controlled agreement namespace")
	}
	base, err := url.Parse(s.BaseURL)
	if err != nil || base.Host == "" || base.User != nil || base.Path != "" || base.RawQuery != "" || base.Fragment != "" || (base.Scheme != "https" && !(base.Scheme == "http" && (base.Hostname() == "localhost" || base.Hostname() == "127.0.0.1"))) {
		return errors.New("Supabase storage URL must use HTTPS")
	}
	if !bucketPattern.MatchString(s.Bucket) {
		return errors.New("private storage bucket is invalid")
	}
	return nil
}
func (s Supabase) objectEndpoint(key string) (string, error) {
	u, err := url.Parse(strings.TrimRight(s.BaseURL, "/"))
	if err != nil {
		return "", errors.New("Supabase storage URL is invalid")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/storage/v1/object/" + s.Bucket + "/" + key
	return u.String(), nil
}

func (s Supabase) signedObjectEndpoint(key string) (string, error) {
	u, err := url.Parse(strings.TrimRight(s.BaseURL, "/"))
	if err != nil {
		return "", errors.New("Supabase storage URL is invalid")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/storage/v1/object/sign/" + s.Bucket + "/" + key
	return u.String(), nil
}
func (s Supabase) validateSignedURL(raw string) (string, error) {
	base, err := url.Parse(strings.TrimRight(s.BaseURL, "/"))
	if err != nil {
		return "", errors.New("Supabase URL is invalid")
	}
	result, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("storage signed URL is invalid")
	}
	prefix := "/storage/v1/object/sign/" + s.Bucket + "/"
	if result.IsAbs() {
		if result.User != nil || result.Fragment != "" || result.Scheme != base.Scheme || !strings.EqualFold(result.Host, base.Host) || !strings.HasPrefix(result.Path, prefix) {
			return "", errors.New("storage returned an unexpected signed URL origin or path")
		}
		return result.String(), nil
	}
	if !strings.HasPrefix(result.Path, "/") {
		return "", errors.New("storage returned an invalid signed URL path")
	}
	if strings.HasPrefix(result.Path, "/storage/v1/") {
		base.Path = result.Path
	} else {
		base.Path = strings.TrimRight(base.Path, "/") + "/storage/v1" + result.Path
	}
	base.RawQuery = result.RawQuery
	if !strings.HasPrefix(base.Path, prefix) {
		return "", errors.New("storage returned a non-signed object URL")
	}
	return base.String(), nil
}

var bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)
var objectSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]{0,254}$`)
var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var objectPathPattern = regexp.MustCompile(`(?i)^agreements/[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/objects/[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var allowedMediaTypes = map[string][]string{
	"application/pdf": {".pdf"},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": {".docx"},
	"text/plain": {".txt"},
	"image/jpeg": {".jpg", ".jpeg"},
	"image/png":  {".png"},
}

func isAllowedMediaType(value string) bool {
	parsed, _, err := mime.ParseMediaType(value)
	if err != nil {
		return false
	}
	_, ok := allowedMediaTypes[strings.ToLower(parsed)]
	return ok
}
