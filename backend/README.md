# Go API foundation

## Requirements

- Go 1.26.12 or a newer supported release. The `go` directive in `backend/go.mod` sets the minimum, and CI reads that same file.
- PostgreSQL compatibility baseline: hosted Supabase reported PostgreSQL 17.12 by an independently executed read-only version query on 2026-12-03. Local Docker and GitHub Actions use the pinned official `postgres:17.12-bookworm` image. The actual local server reported `17.12 (Debian 17.12-1.pgdg12+1)`. Use only the isolated disposable database for destructive integration tests; do not infer complete Supabase compatibility from vanilla PostgreSQL.
- Normal development uses the existing synthetic Supabase project for PostgreSQL, Auth and private Storage. Phase 4B inference uses Ollama on loopback.

## Environment

Copy `.env.example` to `.env`. The local PowerShell helper loads it without printing values:

```powershell
Copy-Item backend/.env.example backend/.env
notepad backend/.env
Copy-Item frontend/.env.example frontend/.env.local
notepad frontend/.env.local
```

Set these values in `backend/.env`:

- `DATABASE_URL` uses the hosted Session Pooler on port 5432 with `sslmode=verify-full`, the URL-encoded absolute `sslrootcert` path to the official Supabase CA, and `sslcertmode=disable` for this password-based setup. The existing owner login bypasses RLS and is approved for the synthetic hackathon MVP.
- `MIGRATION_DATABASE_URL`: required for explicit migrations; no `DATABASE_URL` fallback. Also set `MIGRATION_EXPECTED_HOST`, `MIGRATION_EXPECTED_PORT`, `MIGRATION_EXPECTED_DATABASE`, and `MIGRATION_EXPECTED_USER` to the independently checked target. Use session mode because the runner holds an advisory lock on one connection.
- `TEST_DATABASE_URL`: explicit disposable database for destructive integration tests. The safety guard accepts only the generated `promiseledger_test` login, loopback host, and three approved local test database names. It never falls back to `DATABASE_URL`.
- `SUPABASE_URL`: project URL. The backend derives issuer and JWKS endpoints from it.
- `SUPABASE_PUBLISHABLE_KEY`: public project key used by the backend to ask Supabase Auth for the current confirmed email during invitation redemption. It may be copied from the frontend's publishable key; it is not a secret.
- `INVITATION_TOKEN_SECRET`: stable, server-only 32 random bytes encoded as 64 hex characters. Required to create Phase 2 invitations and replay their original links after restart. Generate once per environment and keep it in the ignored backend environment file or deployment secret store. Changing it invalidates regeneration of existing unexpired invitation links.
- `SUPABASE_JWT_AUDIENCE`: usually `authenticated`.
- `SUPABASE_JWT_ALLOWED_ALGORITHMS`: explicit comma-separated allowed algorithms. Defaults to `ES256,RS256`, matching the read-only Phase 1 JWKS observation. Use HS256 only when the project is configured for it and keep its secret server-side.
- `CORS_ALLOWED_ORIGINS`: exact origins, comma-separated, with no wildcard or trailing path.
- `SUPABASE_STORAGE_BACKEND_KEY`: backend-only `sb_secret_` Storage signing/upload credential; never put it in a frontend variable.
- `SUPABASE_STORAGE_BUCKET`: must refer to a manually configured private bucket.
- `AI_OLLAMA_ENABLED`, `OLLAMA_BASE_URL` and `OLLAMA_MODEL` enable loopback inference in local development. Set `AI_PRIVATE_ENABLED=true` and `AI_PRIVATE_HOSTED_PROJECT_REF` to the approved project reference for the private workspace. Keep `AI_BYOK_ENABLED=false`. Set `AI_PDF_PYTHON` to the isolated Python interpreter with `pypdf==7.3.1` for static text PDF support.

The Supabase project URL, publishable key, API URL and Auth redirect URL allowlist are managed in the Supabase Dashboard. Obtain the exact Session Pooler URL from **Connect** and URL-encode the PostgreSQL password. The restricted `promiseledger_app` role and RLS policies are retained for later hardening, but the owner runtime bypasses them. The Go API must explicitly authorize every operation. Keep the database password and Supabase secret key backend-only. Do not place them in `frontend/.env.local` or `frontend/.env`.

For browser Auth, set only `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, and `NEXT_PUBLIC_API_URL` in `frontend/.env.local` or `frontend/.env`. Add the local redirect `http://localhost:3000/auth/callback` and the exact deployed callback URL to the Supabase Auth redirect allowlist. Real email delivery and sign-up have not been verified.

## PowerShell commands

From the repository root:

```powershell
.\scripts\dev.ps1 -Target backend -Action install
.\scripts\dev.ps1 -Target backend -Action dev
.\scripts\dev.ps1 -Target backend -Action test
.\scripts\dev.ps1 -Target backend -Action vet
```

The API exposes `GET /health/live`, `GET /health/ready`, authenticated `GET /api/v1/me`, and the Phase 2 agreement/invitation/initial-version routes described in `docs/05-api.md`. `/me` bootstraps only the verified JWT subject's profile with `INSERT ... ON CONFLICT DO NOTHING`; it accepts no caller-supplied identity. Liveness works without a database; readiness returns 503 if PostgreSQL cannot be pinged. Optional AI providers do not affect readiness.

## Authentication and authorization boundary

The backend verifies signature, configured signing algorithm, issuer, audience, required expiry, optional not-before, and UUID subject. RS256/ES256 use the Supabase JWKS endpoint with a bounded cache; HS256 is permitted only when explicitly configured with at least 32 bytes of secret. No development signature bypass exists. JWT claims never supply agreement roles.

The migration creates a non-login `promiseledger_app` role with `NOBYPASSRLS`, enables RLS, and revokes direct domain-table privileges from Supabase `anon` and `authenticated` roles when present. The Go backend sets `app.user_id` transaction-locally and resolves membership from PostgreSQL. In MVP owner-login mode, the owner bypasses RLS and app-role privilege restrictions; this context setting does not restore those controls. The API must enforce membership and party-role authorization on every route. Direct browser domain-table access is not supported.

## Migration safety and database test boundary

The hosted project already contains `0001`–`0003`. The hosted bundles include the original migrations, grant corrections and ledger writes. Use the embedded runner for disposable local PostgreSQL. Follow the reviewed hosted migration procedure for Supabase. [Hosted cutover evidence](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

Phase 4C adds `0004_phase4c_byok.sql` for provider grants, admission quotas and non-secret preference/run metadata. Apply it to disposable PostgreSQL for testing. Hosted migration and activation require separate authorization. [Phase 4C setup and hosted procedure](../docs/16-phase-4c-byok.md)

`go run ./cmd/api migrate` requires `MIGRATION_DATABASE_URL` and all four `MIGRATION_EXPECTED_*` values; it rejects missing or mismatched host, port, database, or user before connecting. Normal API startup does not migrate. The runner applies sorted embedded migrations under a session advisory lock, checks SHA-256 checksums, and wraps each migration and ledger write in a transaction. It does not roll back an applied shared-history migration automatically; recovery is restore/forward-fix, never cascade-drop shared data. The foundation migration was applied to the inspected dedicated Supabase project on 2026-11-30; see `evidence/phase-1/` for observed catalog checks. Run `scripts/hosted-migration-checks.sql` read-only before and after a separately authorized hosted migration.

Set `TEST_DATABASE_URL` only to a disposable dedicated PostgreSQL database to run migration, RLS and domain constraint integration tests. If it is absent, those tests skip. Go unit tests use in-memory HTTP transports and do not constitute live Supabase integration evidence.

For the repository's isolated Docker test databases, use Windows PowerShell from the repository root:

```powershell
.\scripts\postgres-test.ps1 -Action Start -Port 55433
.\scripts\postgres-test.ps1 -Action Test -Port 55433
.\scripts\postgres-test.ps1 -Action Stop -Port 55433
```

The first run pulls official `postgres:17.12-bookworm`, creates a dedicated loopback-only container and named volume, and generates ignored `.test-postgres17.env` credentials. `Test` recreates only the named fresh/upgrade test databases, then runs both migration scenarios and the full Go suite against `promiseledger_test`. `Stop` preserves the volume; `Reset` removes only the PG17 Compose volume. The former PostgreSQL 18.7 volume is separate and was not mounted or deleted. Do not use the generated URL or credentials outside this isolated environment. Current verification details and remaining coverage gaps are in `evidence/phase-3/docker-postgres-verification.md`.

GitHub Actions also pins its ephemeral PostgreSQL service to `postgres:17.12-bookworm` and uses the allowlisted `promiseledger_test` role/database. This changes repository CI configuration only; hosted CI was not triggered.

## Phase boundaries

Migration `0001_foundation.sql` establishes the foundation. Phase 2 adds agreements, invitations, versions and hash-bound approvals. Phase 3 adds `0002_phase3_closure_votes.sql`, execution, evidence, payments, amendments, closure and reports. Phase 4B adds `0003_phase4b_private_ai.sql` for owner-scoped imports and runs plus explicit sharing. The hosted cutover report records the live integration evidence. [Hosted results](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)
