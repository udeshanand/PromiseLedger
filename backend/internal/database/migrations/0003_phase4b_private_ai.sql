ALTER TABLE public.documents
    ADD COLUMN parser_version text,
    ADD COLUMN deleting_at timestamptz,
    ADD CONSTRAINT documents_owner_key UNIQUE (agreement_id,id,uploaded_by);

DROP POLICY documents_member ON public.documents;
CREATE POLICY documents_owner ON public.documents
    USING (uploaded_by = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id))
    WITH CHECK (uploaded_by = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));

CREATE TABLE public.ai_execution_runs (
    id uuid PRIMARY KEY,
    agreement_id uuid NOT NULL,
    requester_id uuid NOT NULL,
    document_id uuid,
    operation text NOT NULL CHECK (operation IN ('extract','generate')),
    idempotency_key text NOT NULL CHECK (length(idempotency_key) BETWEEN 8 AND 200),
    provider text NOT NULL DEFAULT 'ollama' CHECK (provider = 'ollama'),
    model text NOT NULL,
    source_sha256 text NOT NULL CHECK (source_sha256 ~ '^[0-9a-f]{64}$'),
    source_page integer CHECK (source_page BETWEEN 1 AND 100),
    source_start integer NOT NULL CHECK (source_start >= 0),
    source_end integer CHECK (source_end > source_start),
    schema_version integer NOT NULL,
    status text NOT NULL CHECK (status IN ('admitted','succeeded','failed')),
    failure_code text,
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    usage jsonb,
    UNIQUE (agreement_id,id,requester_id),
    UNIQUE (requester_id,agreement_id,idempotency_key),
    FOREIGN KEY (agreement_id,requester_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,document_id,requester_id) REFERENCES public.documents(agreement_id,id,uploaded_by) ON DELETE CASCADE,
    CHECK ((operation = 'extract') = (document_id IS NOT NULL))
);
CREATE INDEX ai_execution_runs_history ON public.ai_execution_runs (agreement_id,requester_id,started_at DESC,id DESC);

CREATE TABLE public.ai_generated_artifacts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    run_id uuid NOT NULL UNIQUE,
    owner_id uuid NOT NULL,
    content jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object' AND octet_length(content::text) <= 98304),
    UNIQUE (agreement_id,id,owner_id),
    FOREIGN KEY (agreement_id,run_id,owner_id) REFERENCES public.ai_execution_runs(agreement_id,id,requester_id) ON DELETE CASCADE
);

CREATE TABLE public.ai_shared_suggestions (
    artifact_id uuid PRIMARY KEY,
    agreement_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    content jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object' AND octet_length(content::text) <= 98304),
    shared_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (agreement_id,artifact_id,owner_id) REFERENCES public.ai_generated_artifacts(agreement_id,id,owner_id) ON DELETE RESTRICT
);
CREATE INDEX ai_shared_suggestions_agreement ON public.ai_shared_suggestions (agreement_id,shared_at DESC,artifact_id DESC);

CREATE TABLE public.user_ai_preferences (
    user_id uuid PRIMARY KEY REFERENCES public.profiles(id) ON DELETE CASCADE,
    provider text NOT NULL CHECK (provider IN ('disabled','ollama'))
);

ALTER TABLE public.ai_execution_runs ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.ai_generated_artifacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.ai_shared_suggestions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.user_ai_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.ai_execution_runs FORCE ROW LEVEL SECURITY;
ALTER TABLE public.ai_generated_artifacts FORCE ROW LEVEL SECURITY;
ALTER TABLE public.ai_shared_suggestions FORCE ROW LEVEL SECURITY;
ALTER TABLE public.user_ai_preferences FORCE ROW LEVEL SECURITY;

CREATE POLICY ai_runs_owner ON public.ai_execution_runs
    USING (requester_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id))
    WITH CHECK (requester_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));
CREATE POLICY ai_artifacts_owner ON public.ai_generated_artifacts
    USING (owner_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id))
    WITH CHECK (owner_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));
CREATE POLICY ai_shared_member ON public.ai_shared_suggestions FOR SELECT
    USING (public.actor_is_agreement_member(agreement_id));
CREATE POLICY ai_shared_owner_insert ON public.ai_shared_suggestions FOR INSERT
    WITH CHECK (owner_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));
CREATE POLICY ai_preferences_owner ON public.user_ai_preferences
    USING (user_id = nullif(current_setting('app.user_id',true),'')::uuid)
    WITH CHECK (user_id = nullif(current_setting('app.user_id',true),'')::uuid);

REVOKE ALL ON public.ai_execution_runs,public.ai_generated_artifacts,public.ai_shared_suggestions,public.user_ai_preferences FROM PUBLIC;
DO $$
DECLARE browser_role text;
BEGIN
    FOREACH browser_role IN ARRAY ARRAY['anon','authenticated'] LOOP
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname=browser_role) THEN
            EXECUTE format('REVOKE ALL ON public.ai_execution_runs,public.ai_generated_artifacts,public.ai_shared_suggestions,public.user_ai_preferences,public.documents FROM %I', browser_role);
        END IF;
    END LOOP;
END $$;
GRANT SELECT,INSERT,UPDATE ON public.ai_execution_runs,public.user_ai_preferences TO promiseledger_app;
GRANT SELECT,INSERT ON public.ai_generated_artifacts,public.ai_shared_suggestions TO promiseledger_app;
GRANT DELETE ON public.documents TO promiseledger_app;
