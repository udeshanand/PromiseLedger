package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
)

type privateArtifact struct {
	ID         string        `json:"artifact_id"`
	Agreement  string        `json:"-"`
	RunID      string        `json:"run_id"`
	DocumentID *string       `json:"-"`
	Model      string        `json:"model"`
	Extraction ai.Extraction `json:"extraction"`
}

func readPrivateArtifact(r *http.Request, tx pgx.Tx, id, actor string) (privateArtifact, error) {
	var a privateArtifact
	err := tx.QueryRow(r.Context(), `SELECT a.id::text,a.agreement_id::text,a.run_id::text,r.document_id::text,r.model,a.content
		FROM public.ai_generated_artifacts a JOIN public.ai_execution_runs r ON r.id=a.run_id
		WHERE a.id=$1 AND a.owner_id=$2 AND public.actor_is_agreement_member(a.agreement_id)
		AND (r.document_id IS NULL OR EXISTS(SELECT 1 FROM public.documents d WHERE d.id=r.document_id AND d.deleting_at IS NULL))`,
		id, actor).Scan(&a.ID, &a.Agreement, &a.RunID, &a.DocumentID, &a.Model, &a.Extraction)
	if errors.Is(err, pgx.ErrNoRows) {
		err = inaccessible()
	}
	return a, err
}

func (s *Server) getArtifact(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("artifact")
	if !validID(id) {
		s.failPrivate(w, r, inaccessible())
		return
	}
	var a privateArtifact
	var shared json.RawMessage
	err := s.transact(r, actor, func(tx pgx.Tx) (err error) {
		a, err = readPrivateArtifact(r, tx, id, actor)
		var failure apiFailure
		if !errors.As(err, &failure) || failure.status != 404 {
			return err
		}
		err = tx.QueryRow(r.Context(), `SELECT content FROM public.ai_shared_suggestions
			WHERE artifact_id=$1 AND public.actor_is_agreement_member(agreement_id)`, id).Scan(&shared)
		if errors.Is(err, pgx.ErrNoRows) {
			return inaccessible()
		}
		return err
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if shared != nil {
		writeJSON(w, 200, map[string]json.RawMessage{"shared": shared})
		return
	}
	writeJSON(w, 200, a)
}

type shareSelection struct {
	Term   int      `json:"term"`
	Fields []string `json:"fields"`
}

type sharedTerm struct {
	Description        *string  `json:"description,omitempty"`
	AcceptanceCriteria []string `json:"acceptance_criteria,omitempty"`
	DueAt              *string  `json:"due_at,omitempty"`
	AmountMinor        *int64   `json:"amount_minor,omitempty"`
}

type sharedArtifact struct {
	ArtifactID    string       `json:"artifact_id"`
	RunID         string       `json:"run_id"`
	Provider      string       `json:"provider"`
	Model         string       `json:"model"`
	SchemaVersion int          `json:"schema_version"`
	SourceSHA256  string       `json:"source_sha256"`
	Terms         []sharedTerm `json:"terms"`
}

func shareProjection(a privateArtifact, selections []shareSelection) (sharedArtifact, error) {
	out := sharedArtifact{
		ArtifactID: a.ID, RunID: a.RunID, Provider: "ollama", Model: a.Model, SchemaVersion: a.Extraction.SchemaVersion,
		SourceSHA256: a.Extraction.SourceSHA256, Terms: []sharedTerm{},
	}
	if len(selections) < 1 || len(selections) > len(a.Extraction.Terms) {
		return out, invalid("Select at least one available field to share.")
	}
	lastTerm := -1
	for _, selection := range selections {
		if selection.Term <= lastTerm || selection.Term >= len(a.Extraction.Terms) || len(selection.Fields) < 1 || len(selection.Fields) > 4 {
			return out, invalid("Invalid suggestion selection.")
		}
		lastTerm = selection.Term
		term := a.Extraction.Terms[selection.Term]
		fields := make(map[string]bool, len(selection.Fields))
		for _, field := range selection.Fields {
			if fields[field] {
				return out, invalid("A field can only be shared once.")
			}
			fields[field] = true
		}
		var shared sharedTerm
		for field := range fields {
			switch {
			case field == "description" && term.Description != "":
				shared.Description = &term.Description
			case field == "acceptance_criteria" && len(term.AcceptanceCriteria) > 0:
				shared.AcceptanceCriteria = term.AcceptanceCriteria
			case field == "due_at" && term.DueAt != nil:
				shared.DueAt = term.DueAt
			case field == "amount_minor" && term.AmountMinor != nil:
				shared.AmountMinor = term.AmountMinor
			default:
				return out, invalid("Select only grounded fields present in the suggestion.")
			}
		}
		out.Terms = append(out.Terms, shared)
	}
	return out, nil
}

func (s *Server) shareArtifact(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("artifact")
	if !validID(id) {
		s.failPrivate(w, r, inaccessible())
		return
	}
	var input struct {
		Selections []shareSelection `json:"selections"`
		Confirm    bool             `json:"confirm"`
		Digest     string           `json:"projection_sha256,omitempty"`
	}
	if !parseAIRequest(w, r, &input) {
		return
	}
	var projection sharedArtifact
	var digest string
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		a, err := readPrivateArtifact(r, tx, id, actor)
		if err != nil {
			return err
		}
		if err := lockPrivateMembership(r.Context(), tx, a.Agreement, false); err != nil {
			return err
		}
		if a.DocumentID != nil && input.Confirm {
			if _, err := ownedDocument(r.Context(), tx, actor, *a.DocumentID, true); err != nil {
				return err
			}
		}
		projection, err = shareProjection(a, input.Selections)
		if err != nil {
			return err
		}
		content, err := json.Marshal(projection)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(content)
		digest = hex.EncodeToString(hash[:])
		if !input.Confirm {
			return nil
		}
		if input.Digest != digest {
			return conflict("The selected fields changed. Preview what will be shared again.")
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO public.ai_shared_suggestions(artifact_id,agreement_id,owner_id,content)
			VALUES($1,$2,$3,$4) ON CONFLICT(artifact_id) DO NOTHING`, a.ID, a.Agreement, actor, content)
		if err != nil {
			return err
		}
		var same bool
		err = tx.QueryRow(r.Context(), `SELECT content=$2::jsonb FROM public.ai_shared_suggestions WHERE artifact_id=$1`, a.ID, content).Scan(&same)
		if err == nil && !same {
			err = conflict("This result was already shared with a different selection.")
		}
		return err
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"shared": input.Confirm, "projection_sha256": digest, "projection": projection})
}

func (s *Server) listSharedSuggestions(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	items := []json.RawMessage{}
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT content FROM public.ai_shared_suggestions
			WHERE agreement_id=$1 AND public.actor_is_agreement_member(agreement_id) ORDER BY shared_at DESC,artifact_id DESC LIMIT 50`, r.PathValue("id"))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item json.RawMessage
			if err := rows.Scan(&item); err != nil {
				return err
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, items)
}
