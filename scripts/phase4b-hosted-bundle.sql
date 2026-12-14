\set ON_ERROR_STOP on
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
SELECT pg_advisory_xact_lock(22601858518828370);

SELECT set_config('h2.expected_database', :'expected_database', true);
SELECT set_config('h2.expected_user', :'expected_user', true);
DO $$
BEGIN
  IF current_database() <> current_setting('h2.expected_database')
     OR current_user <> current_setting('h2.expected_user')
     OR session_user <> current_setting('h2.expected_user')
     OR (SELECT count(*) FROM public.schema_migrations) <> 2
     OR NOT EXISTS (SELECT FROM public.schema_migrations WHERE version='0001_foundation'
       AND checksum='96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901')
     OR NOT EXISTS (SELECT FROM public.schema_migrations WHERE version='0002_phase3_closure_votes'
       AND checksum='a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11')
     OR to_regclass('public.closure_votes') IS NULL
     OR to_regclass('public.ai_execution_runs') IS NOT NULL
     OR to_regclass('public.ai_generated_artifacts') IS NOT NULL
     OR to_regclass('public.ai_shared_suggestions') IS NOT NULL
     OR to_regclass('public.user_ai_preferences') IS NOT NULL
  THEN RAISE EXCEPTION 'Phase 4B baseline or target identity mismatch';
  END IF;
END $$;

\i backend/internal/database/migrations/0003_phase4b_private_ai.sql

-- Supabase gives its service role default table grants. The app uses this key for Auth and Storage only.
REVOKE ALL PRIVILEGES ON TABLE public.ai_execution_runs, public.ai_generated_artifacts,
  public.ai_shared_suggestions, public.user_ai_preferences FROM service_role;

DO $$
BEGIN
  IF EXISTS (
    SELECT FROM pg_class c CROSS JOIN pg_roles r
    WHERE c.oid IN ('public.documents'::regclass, 'public.closure_votes'::regclass,
      'public.ai_execution_runs'::regclass, 'public.ai_generated_artifacts'::regclass,
      'public.ai_shared_suggestions'::regclass, 'public.user_ai_preferences'::regclass)
      AND (r.rolname IN ('anon','authenticated') OR (r.rolname='service_role' AND c.relname <> 'documents'))
      AND (has_table_privilege(r.oid,c.oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,MAINTAIN')
        OR has_any_column_privilege(r.oid,c.oid,'SELECT,INSERT,UPDATE,REFERENCES'))
  ) THEN RAISE EXCEPTION 'Phase 4B effective privilege postcondition failed';
  END IF;
END $$;

INSERT INTO public.schema_migrations(version,checksum)
VALUES ('0003_phase4b_private_ai','92460d79d606aa90a73b3c9d079da881266ea45a98ba94de8fe3eaa90b159971');
COMMIT;
