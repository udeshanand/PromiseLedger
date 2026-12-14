package ai

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestPrivateTXTParsing(t *testing.T) {
	for _, test := range []struct {
		name  string
		media string
		data  string
		want  string
		err   error
	}{
		{"canonical text", "text/plain", "\ufeffDeliverable: Cafe\u0301\r\nAcceptance: Example\r", "Deliverable: Café\nAcceptance: Example\n", nil},
		{"empty", "text/plain", " \r\n", "", ErrDocumentEmpty},
		{"unsupported", "image/png", "synthetic", "", ErrDocumentFormat},
		{"wrong media", "text/plain", "%PDF-1.4", "", ErrDocumentFormat},
		{"binary", "text/plain", "\xff", "", ErrDocumentFormat},
		{"bidi control", "text/plain", "a\u202eb", "", ErrDocumentFormat},
		{"too much text", "text/plain", strings.Repeat("a", MaxDocumentText+1), "", ErrDocumentLimit},
		{"too much input", "text/plain", strings.Repeat("a", 10<<20+1), "", ErrDocumentLimit},
	} {
		t.Run(test.name, func(t *testing.T) {
			pages, err := ParseDocument(context.Background(), test.media, []byte(test.data), "")
			if !errors.Is(err, test.err) {
				t.Fatalf("error=%v want=%v", err, test.err)
			}
			if err == nil && (len(pages) != 1 || pages[0] != test.want) {
				t.Fatalf("unexpected canonical text: %q", pages)
			}
		})
	}
}

func TestPrivatePDFParsing(t *testing.T) {
	python := os.Getenv("PROMISELEDGER_TEST_PDF_PYTHON")
	if python == "" {
		t.Skip("PROMISELEDGER_TEST_PDF_PYTHON must identify the isolated pinned interpreter")
	}
	for _, test := range []struct {
		name string
		data []byte
		err  error
	}{
		{"valid", textPDF("BT /F1 12 Tf 20 150 Td (Deliverable: Sample handbook) Tj ET", ""), nil},
		{"malformed", []byte("%PDF-1.4\ntruncated"), ErrDocumentFormat},
		{"scanned or empty", textPDF("", ""), ErrDocumentEmpty},
		{"active content", textPDF("BT /F1 12 Tf (Sample) Tj ET", "/OpenAction << /S /JavaScript /JS (test) >>"), ErrDocumentFormat},
		{"extracted size limit", textPDF("BT /F1 12 Tf ("+strings.Repeat("Z", MaxDocumentText+1)+") Tj ET", ""), ErrDocumentLimit},
	} {
		t.Run(test.name, func(t *testing.T) {
			pages, err := ParseDocument(context.Background(), "application/pdf", test.data, python)
			if !errors.Is(err, test.err) {
				t.Fatalf("error=%v want=%v", err, test.err)
			}
			if err == nil && (len(pages) != 1 || strings.TrimSpace(pages[0]) != "Deliverable: Sample handbook") {
				t.Fatalf("unexpected pages: %q", pages)
			}
		})
	}
}

func textPDF(stream, catalogExtra string) []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R " + catalogExtra + " >>",
		"<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 220 220] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for index, object := range objects {
		offsets = append(offsets, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return pdf.Bytes()
}
