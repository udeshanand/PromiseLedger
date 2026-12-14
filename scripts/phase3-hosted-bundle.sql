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
     OR (SELECT count(*) FROM public.schema_migrations) <> 1
     OR NOT EXISTS (SELECT 1 FROM public.schema_migrations
                    WHERE version='0001_foundation'
                      AND checksum='96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901')
     OR to_regclass('public.closure_votes') IS NOT NULL
     OR to_regclass('public.evidence_obligation_idx') IS NOT NULL
     OR EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_schema='public' AND table_name='evidence' AND column_name='obligation_id')
  THEN RAISE EXCEPTION 'Phase 3 baseline or target identity mismatch';
  END IF;
END $$;

\i backend/internal/database/migrations/0002_phase3_closure_votes.sql
REVOKE ALL PRIVILEGES ON TABLE public.closure_votes FROM PUBLIC, anon, authenticated, service_role;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles r
             CROSS JOIN unnest(ARRAY['SELECT','INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER','MAINTAIN']) p(privilege)
             WHERE r.rolname IN ('anon','authenticated','service_role')
               AND has_table_privilege(r.oid,'public.closure_votes'::regclass,p.privilege))
     OR EXISTS (SELECT 1 FROM pg_roles r
                WHERE r.rolname IN ('anon','authenticated','service_role')
                  AND has_any_column_privilege(r.oid,'public.closure_votes'::regclass,'SELECT,INSERT,UPDATE,REFERENCES'))
     OR NOT has_table_privilege(current_user,'public.closure_votes'::regclass,'SELECT,INSERT')
  THEN RAISE EXCEPTION 'Phase 3 closure privilege postcondition failed';
  END IF;
END $$;

INSERT INTO public.schema_migrations(version,checksum)
VALUES ('0002_phase3_closure_votes','a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11');
COMMIT;
