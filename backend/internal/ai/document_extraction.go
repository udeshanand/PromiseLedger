package ai

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/promiseledger/promiseledger/backend/internal/storage"
)

const (
	DocumentParserVersion = "text-v1"
	MaxDocumentText       = 64 << 10
	MaxDocumentPages      = 100
)

var (
	ErrDocumentFormat = errors.New("unsupported or invalid document")
	ErrDocumentEmpty  = errors.New("document has no extractable text")
	ErrDocumentLimit  = errors.New("document exceeds processing limits")
	ErrPDFUnavailable = errors.New("local PDF parser unavailable")
	pdfSlot           = make(chan struct{}, 1)
)

//go:embed pdf_text_extractor.py
var pdfScript string

// ParseDocument returns canonical text by page. The single TXT entry has no page number.
func ParseDocument(ctx context.Context, media string, data []byte, python string) ([]string, error) {
	if len(data) > int(storage.MaxUploadBytes) {
		return nil, ErrDocumentLimit
	}
	if media != "text/plain" && media != "application/pdf" || storage.ValidateContent(media, data) != nil {
		return nil, ErrDocumentFormat
	}
	raw := []string{string(data)}
	if media == "text/plain" && bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, ErrDocumentFormat
	}
	if media == "application/pdf" {
		var err error
		raw, err = pdfText(ctx, python, data)
		if err != nil {
			return nil, err
		}
	}
	total, nonempty := 0, false
	for i, page := range raw {
		if len(page) > MaxDocumentText-total {
			return nil, ErrDocumentLimit
		}
		page = strings.TrimPrefix(page, "\ufeff")
		if strings.TrimSpace(page) == "" {
			raw[i] = ""
			continue
		}
		normalized, err := normalizeText(page, MaxDocumentText-total)
		if err != nil {
			return nil, ErrDocumentFormat
		}
		raw[i] = normalized
		total += len(normalized)
		nonempty = true
	}
	if !nonempty {
		return nil, ErrDocumentEmpty
	}
	return raw, nil
}

func pdfText(ctx context.Context, python string, data []byte) ([]string, error) {
	if !filepath.IsAbs(python) {
		return nil, ErrPDFUnavailable
	}
	select {
	case pdfSlot <- struct{}{}:
		defer func() { <-pdfSlot }()
	default:
		return nil, Busy
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-I", "-B", "-c", pdfScript)
	cmd.Dir = filepath.Dir(python)
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot")}
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 250 * time.Millisecond
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil, ErrPDFUnavailable
	}
	const outputLimit = 6*MaxDocumentText + 4096
	result, readErr := io.ReadAll(io.LimitReader(out, outputLimit+1))
	if len(result) > outputLimit || readErr != nil {
		cancel()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return nil, ErrDocumentLimit
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			switch exit.ExitCode() {
			case 10:
				return nil, ErrPDFUnavailable
			case 12:
				return nil, ErrDocumentLimit
			}
		}
		return nil, ErrDocumentFormat
	}
	var pages []string
	if json.Unmarshal(result, &pages) != nil || len(pages) == 0 || len(pages) > MaxDocumentPages {
		return nil, ErrDocumentFormat
	}
	return pages, nil
}
