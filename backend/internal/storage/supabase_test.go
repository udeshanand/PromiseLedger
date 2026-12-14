package storage

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type memberResult bool

func (m memberResult) IsMember(context.Context, string, string) (bool, error) { return bool(m), nil }

type fakeStore struct {
	called bool
	ttl    time.Duration
	key    string
}

func (s *fakeStore) Put(_ context.Context, key, _ string, size int64, body io.Reader) error {
	s.called = true
	s.key = key
	data, err := io.ReadAll(body)
	if err != nil || int64(len(data)) != size {
		return err
	}
	return nil
}
func (s *fakeStore) CreateSignedDownloadURL(_ context.Context, _ string, ttl time.Duration) (string, error) {
	s.called = true
	s.ttl = ttl
	return "https://storage.example/signed", nil
}

func TestAuthorizedDownloaderChecksMembershipBeforeSigning(t *testing.T) {
	store := &fakeStore{}
	downloader := AuthorizedDownloader{Store: store, Membership: memberResult(false)}
	const agreement = "01234567-89ab-4cde-8fab-0123456789ab"
	key := BuildObjectKey(agreement, "11234567-89ab-4cde-8fab-0123456789ab")
	if _, err := downloader.DownloadURL(context.Background(), "actor", agreement, key); err == nil {
		t.Fatal("nonmember download was allowed")
	}
	if store.called {
		t.Fatal("signed URL generated before authorization")
	}
	downloader.Membership = memberResult(true)
	if _, err := downloader.DownloadURL(context.Background(), "actor", agreement, key); err != nil {
		t.Fatal(err)
	}
	if store.ttl != 60*time.Second {
		t.Fatalf("TTL = %v, want 60s", store.ttl)
	}
}

func TestAuthorizedUploaderValidatesMembershipPathSizeAndContent(t *testing.T) {
	const agreement = "01234567-89ab-4cde-8fab-0123456789ab"
	const objectID = "11234567-89ab-4cde-8fab-0123456789ab"
	store := &fakeStore{}
	uploader := AuthorizedUploader{Store: store, Membership: memberResult(false)}
	if _, err := uploader.Upload(context.Background(), "actor", agreement, objectID, "terms.pdf", "application/pdf", int64(len("%PDF-1.7 synthetic")), strings.NewReader("%PDF-1.7 synthetic")); err == nil {
		t.Fatal("nonmember upload was allowed")
	}
	if store.called {
		t.Fatal("upload reached object store before membership check")
	}
	uploader.Membership = memberResult(true)
	content := "%PDF-1.7 synthetic"
	result, err := uploader.Upload(context.Background(), "actor", agreement, objectID, "terms.pdf", "application/pdf", int64(len(content)), strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if result.ObjectKey != BuildObjectKey(agreement, objectID) || result.OriginalFilename != "terms.pdf" || result.SizeBytes != int64(len(content)) || result.SHA256 == "" {
		t.Fatalf("unexpected upload result: %+v", result)
	}
	if store.key != result.ObjectKey {
		t.Fatalf("store key %q did not match server key %q", store.key, result.ObjectKey)
	}
	if _, err := uploader.Upload(context.Background(), "actor", agreement, objectID, "terms.txt", "text/plain", 1, strings.NewReader("%PDF-1.7 synthetic")); err == nil {
		t.Fatal("declared size mismatch was accepted")
	}
	if _, err := uploader.Upload(context.Background(), "actor", agreement, objectID, "terms.exe", "application/pdf", 4, strings.NewReader("MZxx")); err == nil {
		t.Fatal("unsupported extension or mismatched content was accepted")
	}
}

func TestValidateObjectKeyRejectsTraversalAndPublicURLs(t *testing.T) {
	for _, key := range []string{"", "/absolute", "../secret", "a/../secret", "https://example.com/file", "a/%2e%2e/b", "a\\b", "a//b"} {
		if err := ValidateObjectKey(key); err == nil {
			t.Errorf("accepted unsafe object key %q", key)
		}
	}
	if err := ValidateObjectKey("agreement-123/evidence-456.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestSupabaseSignedURLUsesShortTTLAndExpectedOrigin(t *testing.T) {
	key := BuildObjectKey("01234567-89ab-4cde-8fab-0123456789ab", "11234567-89ab-4cde-8fab-0123456789ab")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/storage/v1/object/sign/private/"+key {
			t.Errorf("unexpected signing path %q", r.URL.Path)
		}
		if r.Header.Get("apikey") != "sb_secret_synthetic" || r.Header.Get("Authorization") != "" {
			t.Error("modern secret key must be sent only as apikey")
		}
		payload, _ := json.Marshal(map[string]string{"signedURL": "/object/sign/private/" + key + "?token=opaque"})
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(string(payload))), Request: r}, nil
	})}
	store := Supabase{BaseURL: "https://project.example", BackendKey: "sb_secret_synthetic", Bucket: "private", Client: client}
	got, err := store.CreateSignedDownloadURL(context.Background(), key, SignedURLTTL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, store.BaseURL+"/storage/v1/object/sign/private/") {
		t.Fatalf("unexpected signed URL %q", got)
	}
	if _, err := store.CreateSignedDownloadURL(context.Background(), key, time.Minute+time.Second); err == nil {
		t.Fatal("TTL above policy was accepted")
	}
}

func TestSupabaseUploadUsesModernSecretKeyHeader(t *testing.T) {
	key := BuildObjectKey("01234567-89ab-4cde-8fab-0123456789ab", "11234567-89ab-4cde-8fab-0123456789ab")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("apikey") != "sb_secret_synthetic" || r.Header.Get("Authorization") != "" {
			t.Error("modern secret key must be sent only as apikey")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})}
	store := Supabase{BaseURL: "https://project.example", BackendKey: "sb_secret_synthetic", Bucket: "private", Client: client}
	if err := store.Put(context.Background(), key, "text/plain", 9, strings.NewReader("synthetic")); err != nil {
		t.Fatal(err)
	}
}

func TestSupabaseLegacyKeyRetainsBearerHeader(t *testing.T) {
	key := BuildObjectKey("01234567-89ab-4cde-8fab-0123456789ab", "11234567-89ab-4cde-8fab-0123456789ab")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("apikey") != "legacy-synthetic" || r.Header.Get("Authorization") != "Bearer legacy-synthetic" {
			t.Error("legacy key headers changed")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})}
	store := Supabase{BaseURL: "https://project.example", BackendKey: "legacy-synthetic", Bucket: "private", Client: client}
	if err := store.Put(context.Background(), key, "text/plain", 9, strings.NewReader("synthetic")); err != nil {
		t.Fatal(err)
	}
}

func TestSupabaseDeleteHeadersAndFailure(t *testing.T) {
	key := BuildObjectKey("01234567-89ab-4cde-8fab-0123456789ab", "11234567-89ab-4cde-8fab-0123456789ab")
	for _, tc := range []struct{ name, secret, bearer string }{
		{"modern", "sb_secret_synthetic", ""},
		{"legacy", "legacy-synthetic", "Bearer legacy-synthetic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodDelete || r.URL.Path != "/storage/v1/object/private/"+key || r.Header.Get("apikey") != tc.secret || r.Header.Get("Authorization") != tc.bearer {
					t.Error("incorrect delete request")
				}
				return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(strings.NewReader("synthetic")), Request: r}, nil
			})}
			store := Supabase{BaseURL: "https://project.example", BackendKey: tc.secret, Bucket: "private", Client: client}
			if err := store.Delete(context.Background(), key); err == nil || strings.Contains(err.Error(), "synthetic") {
				t.Error("delete failure was not safely reported")
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSupabaseRejectsExternalSignedOrigin(t *testing.T) {
	store := Supabase{BaseURL: "https://project.supabase.co", Bucket: "private"}
	if _, err := store.validateSignedURL("https://attacker.example/object/sign/private/a?token=x"); err == nil {
		t.Fatal("external signed URL accepted")
	}
}
