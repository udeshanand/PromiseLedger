\set ON_ERROR_STOP on
-- Run as the migration owner after 0005. Set the login password separately with \password.
BEGIN;
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='promiseledger_runtime') THEN
        CREATE ROLE promiseledger_runtime LOGIN INHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
    END IF;
    IF EXISTS (SELECT FROM pg_roles WHERE rolname='promiseledger_runtime'
        AND (NOT rolcanlogin OR NOT rolinherit OR rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls)) THEN
        RAISE EXCEPTION 'Existing runtime role has unexpected attributes';
    END IF;
    IF NOT EXISTS (SELECT FROM public.schema_migrations WHERE version='0005_restricted_runtime') THEN
        RAISE EXCEPTION 'Migration 0005 is required';
    END IF;
END $$;
GRANT promiseledger_app TO promiseledger_runtime;
DO $$
BEGIN
    IF has_schema_privilege('promiseledger_runtime','public','CREATE')
       OR has_database_privilege('promiseledger_runtime',current_database(),'CREATE')
       OR EXISTS (SELECT FROM pg_roles r WHERE r.rolname NOT IN ('promiseledger_runtime','promiseledger_app')
           AND pg_has_role('promiseledger_runtime',r.oid,'MEMBER'))
       OR EXISTS (SELECT FROM pg_roles r WHERE r.rolname='promiseledger_app'
           AND (r.rolcanlogin OR r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication))
       OR EXISTS (SELECT FROM pg_auth_members m WHERE m.member='promiseledger_runtime'::regrole AND m.admin_option)
       OR EXISTS (SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace
           AND pg_has_role('promiseledger_runtime',c.relowner,'MEMBER')) THEN
        RAISE EXCEPTION 'Runtime role has inherited administrative or ownership privileges';
    END IF;
END $$;
COMMIT;
