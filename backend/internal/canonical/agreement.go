package canonical

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"strconv"

	"github.com/ucarion/jcs"
	"golang.org/x/text/unicode/norm"
)

const SchemaVersion uint16 = 1

func Canonicalize(input []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("JSON contains trailing data")
	}
	if _, ok := value.(map[string]any); !ok {
		return nil, errors.New("canonical payload must be a JSON object")
	}
	formatted, err := jcs.Append(nil, value)
	if err != nil {
		return nil, errors.New("payload is outside the RFC 8785 supported subset")
	}
	return formatted, nil
}

func Hash(input []byte) (digest [32]byte, canonical []byte, err error) {
	canonical, err = Canonicalize(input)
	if err != nil {
		return digest, nil, err
	}
	digest = sha256.Sum256(canonical)
	return digest, canonical, nil
}

func Hex(digest [32]byte) string { return hex.EncodeToString(digest[:]) }

func decodeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, errors.New("invalid JSON payload")
	}
	switch value := token.(type) {
	case json.Delim:
		switch value {
		case '{':
			result := map[string]any{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, errors.New("invalid JSON object")
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, errors.New("JSON object key must be a string")
				}
				key = norm.NFC.String(key)
				if _, exists := result[key]; exists {
					return nil, errors.New("duplicate or normalization-colliding JSON object key")
				}
				child, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				result[key] = child
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim('}') {
				return nil, errors.New("unterminated JSON object")
			}
			return result, nil
		case '[':
			result := []any{}
			for decoder.More() {
				child, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				result = append(result, child)
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim(']') {
				return nil, errors.New("unterminated JSON array")
			}
			return result, nil
		default:
			return nil, errors.New("unexpected JSON delimiter")
		}
	case string:
		return norm.NFC.String(value), nil
	case json.Number:
		f, err := strconv.ParseFloat(string(value), 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, errors.New("invalid JSON number")
		}
		if rational, ok := new(big.Rat).SetString(string(value)); ok && rational.IsInt() {
			integer := new(big.Int).Quo(rational.Num(), rational.Denom())
			limit := big.NewInt(9007199254740991)
			if new(big.Int).Abs(integer).Cmp(limit) > 0 {
				return nil, errors.New("integer is outside the exactly representable I-JSON range")
			}
		}
		return f, nil
	case bool, nil:
		return value, nil
	default:
		return nil, errors.New("unsupported JSON value")
	}
}
