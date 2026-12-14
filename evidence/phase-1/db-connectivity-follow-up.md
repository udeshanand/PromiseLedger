# Phase 1 Supabase connection diagnostics — 2026-11-30

**Status:** BLOCKED before database authentication. No database mutation, migration, role change, test account, commit, push, or deployment occurred. Values from environment files were not printed or copied.

## Configuration inventory

The current `backend/.env` has the required Supabase project, JWT, CORS, Storage, and runtime PostgreSQL variable names. `frontend/.env` has the three intended public names. The backend key has the `sb_secret_` prefix and the frontend key has the `sb_publishable_` prefix; no values were exposed. Both files are Git ignored. `DATABASE_URL` is a syntactically valid PostgreSQL URL using a Supabase shared **Session Pooler** host on port 5432, with a canonically percent-encoded password component and `sslmode=verify-full`. This differs from the earlier acceptance report, which observed a missing TLS mode; the time or author of the configuration change is unknown. Syntax and round-trip decoding cannot prove the actual password is correct.

The runtime URL currently names the `postgres.<project-ref>` owner identity, not a restricted application login. No `sslrootcert` URL option, `PGSSLROOTCERT` environment variable, or default local PostgreSQL CA file was found. `MIGRATION_DATABASE_URL` and `TEST_DATABASE_URL` are absent. The backend requires those exact names for migrations and integration tests respectively; `DATABASE_URL` is the normal API runtime connection. A Supabase `sb_secret_` API key is **not** a PostgreSQL password or an Auth JWT. A `sb_publishable_` key is a browser API key, not a JWT signing secret.

## Staged read-only results

| Stage | Actual result | What remains unproved |
|---|---|---|
| URL syntax / password encoding | PostgreSQL URL parse and password percent-encoding round trip succeeded. | Password correctness. |
| DNS | Sandbox resolution failed; approved unsandboxed retry resolved the configured pooler host to two addresses. | Ongoing availability. |
| TCP | Connection to configured pooler port 5432 succeeded outside the sandbox. | PostgreSQL login or session behavior. |
| TLS | pgx with `sslmode=verify-full` failed with `x509.UnknownAuthorityError`. | CA trust and hostname match; no weaker TLS mode was tried. |
| PostgreSQL authentication | Not reached because TLS verification failed. | Password, role, database name, pooler login format. |
| Roles/schema/permissions | Not reached. | Existing schema, migration ledger, runtime inheritance, table ownership, RLS. |
| Supabase publishable key | Read-only HTTPS `GET /auth/v1/health` with `apikey` returned HTTP 200. | User sign-in lifecycle. |
| Supabase secret key / Storage | Read-only HTTPS bucket lookup with `apikey` returned HTTP 200; configured bucket reports `public=false`. | Upload, signed URL, policy behavior. |
| Docker/local disposable DB | Docker daemon reported server 29.2.1 outside the sandbox; no PostgreSQL container was present. | A running disposable test database. |

The read-only PostgreSQL probe used the configured `verify-full` URL in process memory and emitted only stage/error categories. It did not query records or alter the database. Temporary probe code was removed. No hostname check result should be inferred from a CA failure, and no database permission result should be inferred from an open TCP port.

## Supabase key compatibility fix

Current [Supabase API key guidance](https://supabase.com/docs/guides/getting-started/api-keys) identifies `sb_publishable_` and `sb_secret_` as opaque API keys and directs callers to send them on `apikey`, not as bearer JWTs. The frontend already passes the publishable key to `createClient`; the live Auth health check confirms that key works for that read-only endpoint. The backend Storage adapter previously placed the secret key on both `apikey` and `Authorization: Bearer`, which can trigger `Invalid JWT`. It now omits the bearer header for `sb_secret_` while retaining the existing legacy-key path. Unit tests cover modern-key upload and signed URL request headers. No live Storage write or URL signing was attempted.

The backend Auth verifier remains separate: it accepts a signed **user access JWT** with configured issuer, audience, algorithm and JWKS. Neither modern API key should be used as `SUPABASE_JWT_HS256_SECRET` or as the API bearer token.

## Runtime role design — SQL for developer review only

The foundation migration creates `promiseledger_app` as `NOLOGIN NOBYPASSRLS` and grants it scoped table/function permissions and RLS policies. It does **not** create a login or grant the app role to one. After the migration has been reviewed and safely applied to the dedicated project, a database owner can review the following one-time role provisioning. Inspect any existing role with this name before running it. Set a strong password through a secure administrator workflow; do not place a password literal in this file or a commit.

```sql
-- REVIEW ONLY. Not executed in this diagnostic pass.
CREATE ROLE promiseledger_runtime LOGIN INHERIT
  NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
GRANT promiseledger_app TO promiseledger_runtime;
GRANT CONNECT ON DATABASE postgres TO promiseledger_runtime;
```

The runtime Session Pooler username must be `promiseledger_runtime.<project-ref>` on the exact host copied from Supabase's Connect panel, port 5432. Keep `postgres.<project-ref>` in `MIGRATION_DATABASE_URL` only for owner-controlled migration runs; never use it as the permanent `DATABASE_URL`. Use a separate disposable `TEST_DATABASE_URL` for the seven write/rollback integration tests. Session mode is required for the migration runner's session advisory lock; transaction-pooler port 6543 is unsuitable for that lock. `WithActor` uses transaction-local `app.user_id`, which is compatible with session pooling by design, but actual role/RLS behavior still needs testing.

After TLS and login work, inspect `current_user`, role attributes, `pg_has_role`, table ownership, schema grants, migration ledger and existing tables before any migration. Confirm the target has no unrelated data. Then verify the runtime is non-owner, non-superuser, `NOBYPASSRLS`, inherits `promiseledger_app`, and is subject to RLS with the disposable test suite. Do not infer these properties from the SQL draft.

## Exact remaining developer actions

1. Download the project's trusted database CA from Supabase Database Settings, keep it outside the repository, and configure `sslrootcert` (or a verified pgx-supported trust path) for the pooler URL while retaining `sslmode=verify-full`. [Supabase connection guidance](https://supabase.com/docs/guides/database/connecting-to-postgres) and [PSQL TLS example](https://supabase.com/docs/guides/database/psql) describe the CA and hostname checks.
2. Provide a separate owner/session-pooler `MIGRATION_DATABASE_URL` and a disposable `TEST_DATABASE_URL` in the ignored backend environment. Do not copy the `sb_secret_` key into either URL. Confirm the dedicated target's existing schemas and ledger before migration.
3. Review/provision a restricted runtime login and its membership after the foundation migration, then replace the owner identity in `DATABASE_URL` with the custom pooler login. The application must not run permanently as `postgres.<project-ref>`.
4. Start or provide a disposable PostgreSQL test database. The Docker daemon is available, but no PostgreSQL container currently exists. The suite calls `RunMigrations`, inserts synthetic fixtures, and uses `SET LOCAL ROLE promiseledger_app`; its test login must be able to create the non-login role (or use a pre-provisioned safe role) and switch into it. Confirm those permissions and that the database is safe for write/rollback fixtures. This has not yet been exercised on Supabase.
5. Retry verified TLS, authentication and read-only role/schema inspection. Only after those checks pass should the migration and seven integration tests run on their respective safe targets.

Phase 1 remains **PARTIALLY COMPLETE**. The immediate blocker is certificate trust under `verify-full`; owner-role runtime configuration and missing migration/test URLs remain subsequent gates. Real Auth and browser acceptance also remain blocked by the absent controlled test identity noted in the prior report.

## Verification and work record

Commands observed in this pass: staged read-only DNS and TCP checks, a pgx `verify-full` connection probe, `docker info` and container inventory, HTTPS GETs to Auth health and the configured Storage bucket, `go fmt ./...`, `go test ./internal/storage`, `go test ./...`, `go vet ./...`, `go build ./...`, `node scripts/check-secrets.mjs`, and `git diff --check`. The storage package test and the full Go test suite exited 0 after the header change; the full suite still skips all seven PostgreSQL integration cases without `TEST_DATABASE_URL`. Vet/build exited 0. The secret scanner and whitespace check exited 0. The first full Go run overlapped a temporary diagnostic source file; the probe was removed and `go fmt ./...; go test ./...` was rerun successfully on the clean backend tree. DNS failed inside the sandbox and passed on approved unsandboxed retry. No browser E2E or database write test was run in this pass.

Files changed for this diagnostic pass: `backend/internal/storage/storage.go`, `backend/internal/storage/storage_test.go`, `docs/12-phase-1.md`, `evidence/phase-1/README.md`, and this report. Earlier uncommitted Phase 1 changes in the worktree are listed in `acceptance-follow-up.md`; they were preserved. No commit was created.

Skills: `security-audit` was read from `.agents/skills/security-audit/SKILL.md` and used in focused source-review mode for key/JWT separation, Storage headers, roles and TLS. Its reviewer did not run live probes because its execution rules require a stricter isolated sandbox; the explicitly requested read-only diagnostics were run separately. `ponytail` was read from the installed Codex plugin path and applied to the smallest Storage header change and focused tests. No frontend design skill was invoked because this pass made no frontend change. Independent subagents handled database diagnostics (offline configuration and staged read-only network checks) and security source review; the lead implemented/tested the Storage fix and assembled evidence. Actual model/effort metadata were not exposed and are recorded as UNKNOWN.
