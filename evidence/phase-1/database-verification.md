# Database and Supabase verification

## PostgreSQL migration

Implemented in `backend/internal/database/migrations/0001_foundation.sql` and embedded through the Go migration runner. It contains one initial Foundation schema migration. Integration tests use only synthetic fixtures and require a dedicated `TEST_DATABASE_URL`.

**Not executed against PostgreSQL.** Docker CLI 29.2.1 was installed but its engine was not available; no local PostgreSQL/`psql`, runtime URL, migration URL or disposable test URL was configured. The five database integration test cases explicitly skipped. Do not claim SQL syntax, migration success, RLS behavior or trigger correctness as verified. CI is configured with a PostgreSQL 16 service, but has not run on GitHub.

## Authorized Supabase read-only check

The user explicitly authorized read-only checks. On 2026-11-30, HTTPS GETs to the configured project's public Auth JWKS endpoint and Auth settings endpoint succeeded. The JWKS contained an ES256 signing key; Auth settings indicated the email provider was available. These checks did not authenticate a user or modify the project. Values and keys are intentionally omitted.

Not checked: PostgreSQL connectivity, TLS certificate/pooler behavior, migration role grants, runtime `promiseledger_app` RLS, Auth redirect allowlist, real email delivery, user sign-in, or private Storage bucket/policies/signing. These remain blocked for lack of authorized server-only database/Storage credentials and a synthetic test account.
