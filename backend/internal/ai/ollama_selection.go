package ai

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"
)

type ollamaSelection struct {
	SourceID     string `json:"source_id"`
	SourceSHA256 string `json:"source_sha256"`
	Terms        []int  `json:"terms"`
}

func canonicalLines(text string) []Citation {
	lines := []Citation{}
	offset := 0
	for line := range strings.SplitSeq(text, "\n") {
		quote := strings.TrimSpace(line)
		start := offset + utf8.RuneCountInString(line[:strings.Index(line, quote)])
		end := start + utf8.RuneCountInString(quote)
		lines = append(lines, Citation{Start: &start, End: &end, Quote: quote})
		offset += utf8.RuneCountInString(line) + 1
	}
	return lines
}

func descriptionLines(lines []Citation) []int {
	allowed := []int{}
	start := 0
	for start < len(lines) {
		end := start
		labelled := false
		for end < len(lines) && lines[end].Quote != "" {
			labelled = labelled || strings.HasPrefix(lines[end].Quote, "Deliverable: ")
			end++
		}
		for i := start; i < end; i++ {
			quote := strings.ToLower(lines[i].Quote)
			if strings.HasPrefix(lines[i].Quote, "Deliverable: ") ||
				(!labelled && !strings.HasPrefix(quote, "amount:") && !strings.HasPrefix(quote, "due:") && !strings.HasPrefix(quote, "acceptance:")) {
				allowed = append(allowed, i+1)
			}
		}
		start = end + 1
	}
	return allowed
}

// Resolve line selections against the exact confirmed source. Validate still
// checks the resulting scalar offsets, values, source identity and paragraph.
func (s ollamaSelection) candidate(source Source, lines []Citation, allowed []int) (Candidate, error) {
	if s.SourceID != source.ID || s.SourceSHA256 != source.SHA256 || s.Terms == nil || len(s.Terms) > min(maxTerms, len(allowed)) {
		return Candidate{}, InvalidOutput
	}
	result := Candidate{
		SchemaVersion: SchemaVersion, SourceID: s.SourceID, SourceSHA256: s.SourceSHA256,
		Terms: make([]CandidateTerm, 0, len(s.Terms)), Warnings: []string{},
	}
	review := true
	text := []rune(source.Text)
	for _, number := range s.Terms {
		if !slices.Contains(allowed, number) {
			return Candidate{}, InvalidOutput
		}
		description := lines[number-1]
		description.Field = "description"
		term := CandidateTerm{
			Description: strings.TrimPrefix(description.Quote, "Deliverable: "), AcceptanceCriteria: []string{},
			DueAt: json.RawMessage("null"), AmountMinor: json.RawMessage("null"), NeedsReview: &review,
			Citations: []Citation{description},
		}
		start, end := sourceBlock(text, *description.Start)
		block := string(text[start:end])
		for _, citation := range lines {
			if *citation.Start < start || *citation.End > end {
				continue
			}
			switch {
			case strings.HasPrefix(citation.Quote, "Acceptance: "):
				term.AcceptanceCriteria = append(term.AcceptanceCriteria, strings.TrimPrefix(citation.Quote, "Acceptance: "))
				citation.Field = "acceptance_criteria"
				term.Citations = append(term.Citations, citation)
			case strings.HasPrefix(citation.Quote, "Amount: INR "):
				if amount, ok := inrMinor(uniqueLineValue(block, "Amount: INR ", citation.Quote)); ok {
					term.AmountMinor, _ = json.Marshal(amount)
					citation.Field = "amount_minor"
					term.Citations = append(term.Citations, citation)
				}
			case strings.HasPrefix(citation.Quote, "Due: "):
				if date := uniqueLineValue(block, "Due: ", citation.Quote); utcDateTime(date) {
					term.DueAt, _ = json.Marshal(date)
					citation.Field = "due_at"
					term.Citations = append(term.Citations, citation)
				}
			}
		}
		result.Terms = append(result.Terms, term)
	}
	return result, nil
}
