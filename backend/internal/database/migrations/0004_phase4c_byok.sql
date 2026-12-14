ALTER TABLE public.user_ai_preferences DROP CONSTRAINT user_ai_preferences_provider_check,
    ADD CONSTRAINT user_ai_preferences_provider_check CHECK (provider IN ('disabled','ollama','gemini','openai')),
    ADD COLUMN cloud_revision uuid NOT NULL DEFAULT gen_random_uuid();

CREATE FUNCTION public.rotate_ai_preference_revision() RETURNS trigger
    LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF old.provider IS DISTINCT FROM new.provider THEN
        new.cloud_revision := gen_random_uuid();
    END IF;
    RETURN new;
END $$;
CREATE TRIGGER rotate_ai_preference_revision BEFORE UPDATE OF provider ON public.user_ai_preferences
    FOR EACH ROW EXECUTE FUNCTION public.rotate_ai_preference_revision();
REVOKE ALL ON FUNCTION public.rotate_ai_preference_revision() FROM PUBLIC;

ALTER TABLE public.ai_execution_runs DROP CONSTRAINT ai_execution_runs_provider_check,
    ADD CONSTRAINT ai_execution_runs_provider_check CHECK (provider IN ('ollama','gemini','openai'));

CREATE TABLE public.agreement_ai_consents (
    agreement_id uuid NOT NULL,
    user_id uuid NOT NULL,
    provider text NOT NULL CHECK (provider IN ('gemini','openai')),
    notice_version integer NOT NULL CHECK (notice_version > 0),
    revision uuid NOT NULL DEFAULT gen_random_uuid(),
    granted boolean NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (agreement_id,user_id,provider),
    FOREIGN KEY (agreement_id,user_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE CASCADE
);

CREATE TABLE public.user_ai_dispatch_limits (
    user_id uuid PRIMARY KEY REFERENCES public.profiles(id) ON DELETE CASCADE,
    window_start timestamptz NOT NULL,
    attempts integer NOT NULL CHECK (attempts BETWEEN 1 AND 6)
);

ALTER TABLE public.agreement_ai_consents ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.agreement_ai_consents FORCE ROW LEVEL SECURITY;
ALTER TABLE public.user_ai_dispatch_limits ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.user_ai_dispatch_limits FORCE ROW LEVEL SECURITY;

CREATE POLICY agreement_ai_consents_member_read ON public.agreement_ai_consents FOR SELECT
    USING (public.actor_is_agreement_member(agreement_id));
CREATE POLICY agreement_ai_consents_self_insert ON public.agreement_ai_consents FOR INSERT
    WITH CHECK (user_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));
CREATE POLICY agreement_ai_consents_self_update ON public.agreement_ai_consents FOR UPDATE
    USING (user_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id))
    WITH CHECK (user_id = nullif(current_setting('app.user_id',true),'')::uuid AND public.actor_is_agreement_member(agreement_id));
CREATE POLICY user_ai_dispatch_limits_self ON public.user_ai_dispatch_limits
    USING (user_id = nullif(current_setting('app.user_id',true),'')::uuid)
    WITH CHECK (user_id = nullif(current_setting('app.user_id',true),'')::uuid);

REVOKE ALL ON public.agreement_ai_consents,public.user_ai_dispatch_limits FROM PUBLIC;
DO $$
DECLARE browser_role text;
BEGIN
    FOREACH browser_role IN ARRAY ARRAY['anon','authenticated'] LOOP
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname=browser_role) THEN
            EXECUTE format('REVOKE ALL ON public.agreement_ai_consents,public.user_ai_dispatch_limits FROM %I', browser_role);
        END IF;
    END LOOP;
END $$;
GRANT SELECT,INSERT,UPDATE ON public.agreement_ai_consents,public.user_ai_dispatch_limits TO promiseledger_app;
