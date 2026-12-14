package platform

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
)

const cloudNoticeVersion = 1

type cloudAI interface {
	Provider(provider, key string) ai.Provider
	Check(ctx context.Context, provider, model, key string) error
}

type aiSelection struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

func (s *Server) privateService(selection aiSelection) (*ai.Service, error) {
	if selection == (aiSelection{}) {
		if s.ai == nil {
			return nil, ai.Unavailable
		}
		return s.ai, nil
	}
	if s.cloud == nil {
		return nil, apiFailure{503, "cloud_ai_disabled", "Cloud processing is disabled. Choose manual editing or local Ollama."}
	}
	if selection.Model == "" || selection.Model != ai.CloudModel(selection.Provider) {
		return nil, ai.UnsupportedModel
	}
	return s.cloudRuns, nil
}

type consentStatus struct {
	Provider string `json:"provider"`
	Notice   int    `json:"notice_version"`
	Self     bool   `json:"self_granted"`
	Both     bool   `json:"both_granted"`
}

func lockCloudConsent(ctx context.Context, tx pgx.Tx, agreement, provider string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('promiseledger:ai-consent:' || $1::uuid::text || ':' || $2,0))`, agreement, provider)
	return err
}

func readCloudConsent(ctx context.Context, tx pgx.Tx, agreement, actor, provider string) (consentStatus, [2]string, error) {
	status := consentStatus{Provider: provider, Notice: cloudNoticeVersion}
	var revisions [2]string
	rows, err := tx.Query(ctx, `SELECT c.revision::text,c.user_id=$2::uuid
		FROM public.agreement_ai_consents c JOIN public.memberships m
		ON m.agreement_id=c.agreement_id AND m.user_id=c.user_id
		WHERE c.agreement_id=$1 AND c.provider=$3 AND c.notice_version=$4 AND c.granted
		ORDER BY c.user_id LIMIT 3`, agreement, actor, provider, cloudNoticeVersion)
	if err != nil {
		return status, revisions, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var revision string
		var self bool
		if err := rows.Scan(&revision, &self); err != nil {
			return status, revisions, err
		}
		if count < len(revisions) {
			revisions[count] = revision
		}
		count++
		status.Self = status.Self || self
	}
	status.Both = count == 2 && status.Self
	return status, revisions, rows.Err()
}

func (s *Server) cloudConsent(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	if s.cloud == nil {
		s.failPrivate(w, r, apiFailure{503, "cloud_ai_disabled", "Cloud processing is disabled."})
		return
	}
	provider, agreement := r.URL.Query().Get("provider"), r.PathValue("id")
	if ai.CloudModel(provider) == "" {
		s.failPrivate(w, r, ai.UnsupportedModel)
		return
	}
	var input struct {
		Granted *bool `json:"granted"`
		Notice  int   `json:"notice_version"`
	}
	if r.Method == http.MethodPut {
		if !parseAIRequest(w, r, &input) {
			return
		}
		if input.Granted == nil || input.Notice != cloudNoticeVersion {
			s.failPrivate(w, r, invalid("Review the current external processing disclosure and choose whether to grant permission."))
			return
		}
	}
	var status consentStatus
	ctx := r.Context()
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		if err := lockPrivateMembership(ctx, tx, agreement, true); err != nil {
			return err
		}
		if input.Granted != nil {
			if err := lockCloudConsent(ctx, tx, agreement, provider); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO public.agreement_ai_consents(agreement_id,user_id,provider,notice_version,granted)
				VALUES($1,$2,$3,$4,$5) ON CONFLICT(agreement_id,user_id,provider) DO UPDATE
				SET notice_version=excluded.notice_version,granted=excluded.granted,revision=gen_random_uuid(),updated_at=now()
				WHERE agreement_ai_consents.notice_version<>excluded.notice_version OR agreement_ai_consents.granted<>excluded.granted`,
				agreement, actor, provider, cloudNoticeVersion, *input.Granted)
			if err != nil {
				return err
			}
		}
		var err error
		status, _, err = readCloudConsent(ctx, tx, agreement, actor, provider)
		return err
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, status)
}

func checkCloudConsent(ctx context.Context, tx pgx.Tx, agreement, actor string, binding ai.SourceBinding) error {
	if err := lockCloudConsent(ctx, tx, agreement, binding.Provider); err != nil {
		return err
	}
	status, revisions, err := readCloudConsent(ctx, tx, agreement, actor, binding.Provider)
	if err != nil {
		return err
	}
	if !status.Both || revisions != binding.Consent {
		return ai.StalePreview
	}
	return nil
}

func consumeCloudAttempt(ctx context.Context, tx pgx.Tx, actor string) error {
	tag, err := tx.Exec(ctx, `INSERT INTO public.user_ai_dispatch_limits(user_id,window_start,attempts)
		VALUES($1,statement_timestamp(),1) ON CONFLICT(user_id) DO UPDATE
		SET window_start=CASE WHEN user_ai_dispatch_limits.window_start <= excluded.window_start-interval '1 minute'
			THEN excluded.window_start ELSE user_ai_dispatch_limits.window_start END,
			attempts=CASE WHEN user_ai_dispatch_limits.window_start <= excluded.window_start-interval '1 minute'
			THEN 1 ELSE user_ai_dispatch_limits.attempts+1 END
		WHERE user_ai_dispatch_limits.window_start <= excluded.window_start-interval '1 minute'
			OR user_ai_dispatch_limits.attempts < 6`, actor)
	if err == nil && tag.RowsAffected() == 0 {
		return ai.RateLimited
	}
	return err
}

func (s *Server) cloudConnection(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	if s.cloud == nil {
		s.failPrivate(w, r, apiFailure{503, "cloud_ai_disabled", "Cloud processing is disabled."})
		return
	}
	var input struct {
		aiSelection
		APIKey string `json:"api_key"`
	}
	if !parseAIRequest(w, r, &input) {
		return
	}
	if input.Model == "" || input.Model != ai.CloudModel(input.Provider) {
		s.failPrivate(w, r, ai.UnsupportedModel)
		return
	}
	if !ai.ValidAPIKey(input.APIKey) {
		s.failPrivate(w, r, ai.InvalidKey)
		return
	}
	if err := s.transact(r, actor, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO public.profiles(id) VALUES($1) ON CONFLICT DO NOTHING`, actor); err != nil {
			return err
		}
		return consumeCloudAttempt(r.Context(), tx, actor)
	}); err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if err := s.cloud.Check(r.Context(), input.Provider, input.Model, input.APIKey); err != nil {
		s.failPrivate(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
