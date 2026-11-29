# Go API foundation

## Requirements

- Go 1.25 or newer.
- A dedicated PostgreSQL 14+ development/test database. PostgreSQL integration tests must not target production or an unrelated database.
- A Supabase project is required for live Auth and Storage checks; the API itself can build and start without it.

## Environment

Copy `.env.example` to `.env`. The local PowerShell helper loads it without printing values:

```powershell
Copy-Item backend/.env.example backend/.env
notepad backend/.env
Copy-Item frontend/.env.example frontend/.env.local
notepad frontend/.env.local
```

Set these values in `backend/.env`:

- `DATABASE_URL`: runtime database login. It must be a dedicated non-owner, non-superuser, `NOBYPASSRLS` login that is a member of the `promiseledger_app` role created by migration. Use TLS with `sslmode=verify-full` for remote databases.
- `MIGRATION_DATABASE_URL`: separate migration/owner connection. Required only for `migrate`; use a session-compatible direct or session-pooler connection because the runner holds a PostgreSQL advisory lock on one connection. Never give this credential to the frontend or API runtime.
- `SUPABASE_URL`: project URL. The backend derives issuer and JWKS endpoints from it.
- `SUPABASE_JWT_AUDIENCE`: usually `authenticated`.
- `SUPABASE_JWT_ALLOWED_ALGORITHMS`: explicit comma-separated allowed algorithms. Defaults to `ES256,RS256`, matching the read-only Phase 1 JWKS observation. Use HS256 only when the project is configured for it and keep its secret server-side.
- `CORS_ALLOWED_ORIGINS`: exact origins, comma-separated, with no wildcard or trailing path.
- `SUPABASE_STORAGE_BACKEND_KEY`: backend-only Storage signing/upload credential. It is absent in the current environment and must never be put in a frontend variable.
- `SUPABASE_STORAGE_BUCKET`: must refer to a manually configured private bucket.
- `AI_OLLAMA_ENABLED`, `AI_BYOK_ENABLED`, `OLLAMA_BASE_URL`, and `OLLAMA_MODEL`: reserved configuration only; no AI route is implemented in Phase 1. Ollama is allowed only on loopback in local mode and is rejected in cloud mode.

The Supabase project URL, publishable key, API URL and Auth redirect URL allowlist are managed in the Supabase Dashboard. Obtain database URLs from the project's **Connect** panel. A database administrator must create a dedicated login and grant it membership in `promiseledger_app`; the migration role is not the runtime login. Keep the login password and any Supabase secret/service-role key in backend-only environment settings. Do not place them in `frontend/.env.local`.

For browser Auth, set only `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, and `NEXT_PUBLIC_API_URL` in `frontend/.env.local`. Add the local redirect `http://localhost:3000/auth/callback` and the exact deployed callback URL to the Supabase Auth redirect allowlist. Real email delivery and sign-up have not been verified.

## PowerShell commands

From the repository root:

```powershell
.\scripts\dev.ps1 -Target backend -Action install
.\scripts\dev.ps1 -Target backend -Action migrate
.\scripts\dev.ps1 -Target backend -Action dev
.\scripts\dev.ps1 -Target backend -Action test
.\scripts\dev.ps1 -Target backend -Action vet
```

The API exposes `GET /health/live`, `GET /health/ready`, and authenticated `GET /api/v1/me`. `/me` bootstraps only the verified JWT subject's profile with `INSERT ... ON CONFLICT DO NOTHING`; it accepts no caller-supplied identity. Liveness works without a database; readiness returns 503 if PostgreSQL cannot be pinged. Optional AI providers do not affect readiness.

## Authentication and authorization boundary

The backend verifies signature, configured signing algorithm, issuer, audience, required expiry, optional not-before, and UUID subject. RS256/ES256 use the Supabase JWKS endpoint with a bounded cache; HS256 is permitted only when explicitly configured with at least 32 bytes of secret. No development signature bypass exists. JWT claims never supply agreement roles.

The migration creates a non-login `promiseledger_app` role with `NOBYPASSRLS`, enables RLS, and revokes direct domain-table privileges from Supabase `anon` and `authenticated` roles when present. The Go backend sets `app.user_id` transaction-locally and resolves membership from PostgreSQL. A security-definer predicate allows the trusted backend role to read both members of an agreement only when the actor is a member of that same agreement. The API still must enforce membership and party-role authorization on every route. The backend database login is trusted; direct browser DB access is not supported.

## Migration safety and database test boundary

`go run ./cmd/api migrate` uses only `MIGRATION_DATABASE_URL`. The runner applies sorted embedded migrations under a session advisory lock, checks SHA-256 checksums, and wraps each migration and ledger write in a transaction. It does not roll back an applied shared-history migration automatically; recovery is restore/forward-fix, never cascade-drop shared data. The v1.2 foundation migration has not been applied to a live database in this environment.

Set `TEST_DATABASE_URL` only to a disposable dedicated PostgreSQL database to run migration, RLS and domain constraint integration tests. If it is absent, those tests skip. Go unit tests use in-memory HTTP transports and do not constitute live Supabase integration evidence.

## Phase 1 boundary

The migration establishes profile, agreement, membership, invitation, version, terms, approval, obligation, submission, evidence, payment, correction-approval, document, dispute, audit, and idempotency records. Complete invite redemption, agreement approval/activation, amendments, submission review, payment HTTP workflows, evidence routes, AI, and deployment are deferred. Storage code supplies private object-store and membership-aware upload/download helpers; it does not expose an upload/download route.
