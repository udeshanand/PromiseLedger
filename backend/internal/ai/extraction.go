package ai

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	SchemaVersion     = 1
	MaxSourceBytes    = 2400
	MaxCandidateBytes = 24 << 10
	maxTerms          = 8
	maxCriteria       = 6
)

type Failure string

func (f Failure) Error() string { return string(f) }

const (
	InvalidSource    Failure = "invalid_source"
	InvalidOutput    Failure = "invalid_ai_output"
	Unavailable      Failure = "ai_unavailable"
	Timeout          Failure = "ai_timeout"
	Refused          Failure = "ai_refused"
	StalePreview     Failure = "preview_stale"
	Busy             Failure = "ai_busy"
	InvalidKey       Failure = "ai_invalid_key"
	UnsupportedModel Failure = "ai_unsupported_model"
	RateLimited      Failure = "ai_rate_limited"
	Cancelled        Failure = "ai_cancelled"
)

type Source struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
	Text   string `json:"text"`
}

func NormalizeSource(text string) (string, error) {
	return normalizeText(text, MaxSourceBytes)
}

func normalizeText(text string, limit int) (string, error) {
	if len(text) > limit || !utf8.ValidString(text) {
		return "", InvalidSource
	}
	text = norm.NFC.String(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"))
	if len(text) > limit || strings.TrimSpace(text) == "" || strings.ContainsRune(text, utf8.RuneError) {
		return "", InvalidSource
	}
	for _, ch := range text {
		if (unicode.IsControl(ch) && ch != '\n' && ch != '\t') || unicode.Is(unicode.Bidi_Control, ch) {
			return "", InvalidSource
		}
	}
	return text, nil
}

func sourceDigest(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:])
}

type Input struct {
	Source    Source
	Model     string
	Operation string
}

type Usage struct {
	InputTokens  *int   `json:"input_tokens"`
	OutputTokens *int   `json:"output_tokens"`
	LatencyMS    int64  `json:"latency_ms"`
	LoadMS       *int64 `json:"load_ms,omitempty"`
	PromptMS     *int64 `json:"prompt_ms,omitempty"`
	GenerationMS *int64 `json:"generation_ms,omitempty"`
}

type Provider interface {
	Infer(context.Context, Input) (Candidate, Usage, error)
}

type Candidate struct {
	SchemaVersion int             `json:"schema_version"`
	SourceID      string          `json:"source_id"`
	SourceSHA256  string          `json:"source_sha256"`
	Terms         []CandidateTerm `json:"terms"`
	Warnings      []string        `json:"warnings"`
}

type CandidateTerm struct {
	Description        string          `json:"description"`
	AcceptanceCriteria []string        `json:"acceptance_criteria"`
	DueAt              json.RawMessage `json:"due_at"`
	AmountMinor        json.RawMessage `json:"amount_minor"`
	NeedsReview        *bool           `json:"needs_review"`
	Citations          []Citation      `json:"citations"`
}

type Citation struct {
	Field string `json:"field"`
	Start *int   `json:"start"`
	End   *int   `json:"end"`
	Quote string `json:"quote"`
}

type GroundedCitation struct {
	Citation
	SourceID       string `json:"source_id"`
	SourceSHA256   string `json:"source_sha256"`
	Page           *int   `json:"page"`
	DocumentSHA256 string `json:"document_sha256,omitempty"`
}

type Term struct {
	Description        string             `json:"description"`
	AcceptanceCriteria []string           `json:"acceptance_criteria"`
	DueAt              *string            `json:"due_at"`
	AmountMinor        *int64             `json:"amount_minor"`
	NeedsReview        bool               `json:"needs_review"`
	Citations          []GroundedCitation `json:"citations"`
}

type Extraction struct {
	SchemaVersion int      `json:"schema_version"`
	SourceID      string   `json:"source_id"`
	SourceSHA256  string   `json:"source_sha256"`
	Terms         []Term   `json:"terms"`
	Warnings      []string `json:"warnings"`
}

var jsonField = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// DecodeJSON rejects case aliases, duplicate fields, excessive depth, and trailing data before parsing into DTOs.
func DecodeJSON(data []byte, target any) error {
	if err := checkDocument(data); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(target) != nil {
		return InvalidOutput
	}
	return nil
}

func checkDocument(data []byte) error {
	return checkJSONDocument(data, jsonField)
}

func checkJSONDocument(data []byte, fieldPattern *regexp.Regexp) error {
	if !utf8.Valid(data) {
		return InvalidOutput
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return InvalidOutput
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := checkValue(d, 0, fieldPattern); err != nil {
		return InvalidOutput
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return InvalidOutput
	}
	return nil
}

func checkValue(d *json.Decoder, depth int, fieldPattern *regexp.Regexp) error {
	if depth > 10 {
		return InvalidOutput
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	keys := make(map[string]bool)
	for d.More() {
		if token == json.Delim('{') {
			keyToken, err := d.Token()
			key, ok := keyToken.(string)
			if err != nil || !ok || !fieldPattern.MatchString(key) || keys[strings.ToLower(key)] {
				return InvalidOutput
			}
			keys[strings.ToLower(key)] = true
		}
		if err := checkValue(d, depth+1, fieldPattern); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func Validate(input Input, candidate Candidate) (Extraction, error) {
	source := input.Source
	if candidate.SchemaVersion != SchemaVersion || candidate.SourceID != source.ID || candidate.SourceSHA256 != source.SHA256 ||
		candidate.Terms == nil || len(candidate.Terms) > maxTerms || candidate.Warnings == nil || len(candidate.Warnings) > 1 ||
		(len(candidate.Warnings) == 1 && candidate.Warnings[0] != "manual_review") {
		return Extraction{}, InvalidOutput
	}
	result := Extraction{SchemaVersion: SchemaVersion, SourceID: source.ID, SourceSHA256: source.SHA256,
		Terms: make([]Term, 0, len(candidate.Terms)), Warnings: []string{}}
	text := []rune(source.Text)
	seen := make(map[int]bool)
	missingAmount, missingDate := false, false
	for _, term := range candidate.Terms {
		grounded, start, err := validateTerm(source, text, term)
		if err != nil || seen[start] {
			return Extraction{}, InvalidOutput
		}
		seen[start] = true
		result.Terms = append(result.Terms, grounded)
		missingAmount = missingAmount || grounded.AmountMinor == nil
		missingDate = missingDate || grounded.DueAt == nil
	}
	if missingAmount {
		result.Warnings = append(result.Warnings, "amount_missing")
	}
	if missingDate {
		result.Warnings = append(result.Warnings, "due_date_missing")
	}
	return result, nil
}

func validateTerm(source Source, text []rune, candidate CandidateTerm) (Term, int, error) {
	if candidate.Description == "" || len(candidate.Description) > 480 || candidate.AcceptanceCriteria == nil ||
		len(candidate.AcceptanceCriteria) > maxCriteria || candidate.NeedsReview == nil || len(candidate.Citations) == 0 ||
		len(candidate.Citations) > maxCriteria+3 || candidate.AmountMinor == nil || candidate.DueAt == nil {
		return Term{}, 0, InvalidOutput
	}
	term := Term{Description: candidate.Description, AcceptanceCriteria: candidate.AcceptanceCriteria, NeedsReview: true}
	if json.Unmarshal(candidate.AmountMinor, &term.AmountMinor) != nil || (term.AmountMinor != nil && (*term.AmountMinor < 0 || *term.AmountMinor > 9007199254740991)) ||
		json.Unmarshal(candidate.DueAt, &term.DueAt) != nil {
		return Term{}, 0, InvalidOutput
	}
	if term.DueAt != nil && !utcDateTime(*term.DueAt) {
		return Term{}, 0, InvalidOutput
	}
	var description, amount, due *Citation
	criteria := make(map[string]bool)
	for i := range candidate.Citations {
		citation := &candidate.Citations[i]
		if citation.Start == nil || citation.End == nil || *citation.Start < 0 || *citation.End > len(text) || *citation.Start >= *citation.End ||
			len(citation.Quote) > 520 || strings.ContainsRune(citation.Quote, '\n') || string(text[*citation.Start:*citation.End]) != citation.Quote ||
			!wholeLine(text, *citation.Start, *citation.End, citation.Quote) {
			return Term{}, 0, InvalidOutput
		}
		switch citation.Field {
		case "description":
			if description != nil || strings.TrimPrefix(citation.Quote, "Deliverable: ") != candidate.Description {
				return Term{}, 0, InvalidOutput
			}
			description = citation
		case "acceptance_criteria":
			value := strings.TrimPrefix(citation.Quote, "Acceptance: ")
			if criteria[value] {
				return Term{}, 0, InvalidOutput
			}
			criteria[value] = true
		case "amount_minor":
			if amount != nil || term.AmountMinor == nil {
				return Term{}, 0, InvalidOutput
			}
			amount = citation
		case "due_at":
			if due != nil || term.DueAt == nil {
				return Term{}, 0, InvalidOutput
			}
			due = citation
		default:
			return Term{}, 0, InvalidOutput
		}
		term.Citations = append(term.Citations, GroundedCitation{Citation: *citation, SourceID: source.ID, SourceSHA256: source.SHA256})
	}
	if description == nil || len(criteria) != len(candidate.AcceptanceCriteria) || (term.AmountMinor != nil && amount == nil) || (term.DueAt != nil && due == nil) {
		return Term{}, 0, InvalidOutput
	}
	for _, criterion := range candidate.AcceptanceCriteria {
		if len(criterion) > 480 || !criteria[criterion] {
			return Term{}, 0, InvalidOutput
		}
		delete(criteria, criterion)
	}
	start, end := sourceBlock(text, *description.Start)
	for _, citation := range term.Citations {
		if *citation.Start < start || *citation.End > end {
			return Term{}, 0, InvalidOutput
		}
	}
	block := string(text[start:end])
	if amount != nil {
		value := uniqueLineValue(block, "Amount: INR ", amount.Quote)
		minor, ok := inrMinor(value)
		if !ok || *term.AmountMinor != minor {
			term.AmountMinor = nil
		}
	}
	if due != nil && uniqueLineValue(block, "Due: ", due.Quote) != *term.DueAt {
		term.DueAt = nil
	}
	term.Citations = filterUnsetCitations(term)
	return term, *description.Start, nil
}

// Financial and timing values are grounded only by unique labeled lines in the cited paragraph.
func uniqueLineValue(block, prefix, quote string) string {
	var value string
	count := 0
	label := strings.SplitN(prefix, ":", 2)[0] + ":"
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), strings.ToLower(label)) {
			count++
		}
		if line == quote && strings.HasPrefix(line, prefix) {
			value = strings.TrimPrefix(line, prefix)
		}
	}
	if count != 1 {
		return ""
	}
	return value
}

func sourceBlock(text []rune, offset int) (int, int) {
	start, end := 0, len(text)
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			continue
		}
		j := i + 1
		for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
			j++
		}
		if j < len(text) && text[j] == '\n' {
			if i >= offset {
				end = i
				break
			}
			if j < offset {
				start = j + 1
			}
		}
	}
	return start, end
}

func wholeLine(text []rune, start, end int, quote string) bool {
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	for end < len(text) && text[end] != '\n' {
		end++
	}
	return strings.TrimSpace(string(text[start:end])) == quote
}

var inrPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})(\.[0-9]{1,2})?$`)

func inrMinor(value string) (int64, bool) {
	if !inrPattern.MatchString(value) {
		return 0, false
	}
	whole, decimal, _ := strings.Cut(value, ".")
	minor, err := strconv.ParseInt(whole+(decimal + "00")[:2], 10, 64)
	return minor, err == nil && minor <= 9007199254740991
}

func utcDateTime(value string) bool {
	parsed, err := time.Parse(time.RFC3339, value)
	return err == nil && strings.HasSuffix(value, "Z") && parsed.Format(time.RFC3339) == value
}

func filterUnsetCitations(term Term) []GroundedCitation {
	filtered := term.Citations[:0]
	for _, citation := range term.Citations {
		if (citation.Field == "amount_minor" && term.AmountMinor == nil) || (citation.Field == "due_at" && term.DueAt == nil) {
			continue
		}
		filtered = append(filtered, citation)
	}
	return filtered
}
