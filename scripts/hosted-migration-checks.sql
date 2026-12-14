-- Read-only inspection. Run with psql -X -v ON_ERROR_STOP=1 before and after an approved migration.
-- Compare project identity and ledger values with the developer-approved target; never export row contents.
SELECT current_database() AS database_name, current_user AS login_role,
       inet_server_addr() AS server_address, inet_server_port() AS server_port,
       current_setting('server_version') AS postgres_version;

SELECT version, checksum, applied_at FROM public.schema_migrations ORDER BY version;

SELECT to_regclass('public.agreements') AS agreements,
       to_regclass('public.evidence') AS evidence,
       to_regclass('public.closure_votes') AS closure_votes,
       EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema='public' AND table_name='evidence' AND column_name='obligation_id') AS evidence_obligation_link,
       to_regprocedure('public.actor_is_agreement_member(uuid)') AS membership_function;

SELECT name, pg_size_pretty(pg_total_relation_size(to_regclass(name))) AS total_size,
       c.reltuples::bigint AS estimated_rows
FROM (VALUES ('public.agreements'),('public.versions'),('public.obligations'),
             ('public.submissions'),('public.evidence'),('public.payments'),
             ('public.audit_events'),('public.closure_votes')) AS tables(name)
LEFT JOIN pg_class c ON c.oid=to_regclass(name);

SELECT (SELECT count(*) FROM public.agreements) AS agreements,
       (SELECT count(*) FROM public.versions) AS versions,
       (SELECT count(*) FROM public.obligations) AS obligations,
       (SELECT count(*) FROM public.evidence) AS evidence,
       (SELECT count(*) FROM public.payments) AS payments,
       (SELECT count(*) FROM public.audit_events) AS audit_events;

SELECT pid, usename, state, wait_event_type, wait_event,
       now()-xact_start AS transaction_age
FROM pg_stat_activity
WHERE datname=current_database() AND pid<>pg_backend_pid() AND xact_start IS NOT NULL
ORDER BY xact_start;

SELECT c.relname, l.mode, l.granted, count(*) AS holders
FROM pg_locks l JOIN pg_class c ON c.oid=l.relation
WHERE c.relnamespace='public'::regnamespace AND c.relname IN
      ('agreements','versions','obligations','evidence','payments','closure_votes')
GROUP BY c.relname,l.mode,l.granted ORDER BY c.relname,l.mode,l.granted;

SELECT r.rolname, r.rolcanlogin, r.rolsuper, r.rolbypassrls,
       has_schema_privilege(r.oid,'public','USAGE') AS public_usage,
       has_table_privilege(r.oid,'public.agreements','SELECT') AS agreements_select,
       CASE WHEN to_regclass('public.closure_votes') IS NOT NULL
            THEN has_table_privilege(r.oid,'public.closure_votes','SELECT') END AS closure_votes_select
FROM pg_roles r WHERE r.rolname IN ('anon','authenticated','promiseledger_app',current_user)
ORDER BY r.rolname;

SELECT defaclrole::regrole AS owner_role, defaclnamespace::regnamespace AS target_schema,
       defaclobjtype, defaclacl
FROM pg_default_acl WHERE defaclnamespace='public'::regnamespace;

SELECT c.relname,c.relrowsecurity,c.relforcerowsecurity
FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relname IN
     ('agreements','evidence','payments','closure_votes') ORDER BY c.relname;

SELECT tablename,policyname,cmd,roles FROM pg_policies
WHERE schemaname='public' AND tablename IN ('agreements','evidence','payments','closure_votes')
ORDER BY tablename,policyname;

SELECT c.conrelid::regclass AS table_name,c.conname,c.contype,c.convalidated
FROM pg_constraint c
WHERE c.conrelid IN (to_regclass('public.evidence'),to_regclass('public.closure_votes'))
ORDER BY c.conrelid::regclass::text,c.conname;

SELECT tablename,indexname,indexdef FROM pg_indexes
WHERE schemaname='public' AND indexname IN
      ('evidence_obligation_idx','closure_votes_agreement_idx')
ORDER BY tablename,indexname;

SELECT c.relname,t.tgname FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid
WHERE t.tgrelid=to_regclass('public.closure_votes') AND NOT t.tgisinternal;

SELECT extname,extversion FROM pg_extension ORDER BY extname;
