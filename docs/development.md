# Development and testing

Run Next.js, Go and Ollama locally. Use the approved hosted Supabase project for PostgreSQL, Auth and private Storage. Reserve Docker PostgreSQL for isolated regressions and migration rehearsals. Use synthetic data only. [Hosted cutover evidence](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

## Prerequisites

- Go 1.26.12 or a newer supported release. The minimum is in [go.mod](../backend/go.mod).
- Node.js 22.18+ and npm 10+ for Next.js. Dependencies are pinned by the frontend and Mermaid lockfiles and Go module checksums.
- PowerShell 7 for the repository scripts, Docker for isolated PostgreSQL tests, and optional Ollama and Python 3 for local AI and PDF extraction respectively.
- An approved synthetic Supabase project for live development Auth, PostgreSQL and private Storage. The disposable PostgreSQL harness covers local database tests.

## Environment files

From the repository root:

```powershell
Copy-Item backend/.env.example backend/.env
Copy-Item frontend/.env.example frontend/.env.local
notepad backend/.env
notepad frontend/.env.local
```

Do not commit either private file. They are ignored by Git. Do not paste values into chat, logs, screenshots, issue trackers or evidence.

### Backend variables

| Variable | Purpose |
|---|---|
| `APP_ENV`, `APP_MODE` | `development` and `local` for local work; `cloud` rejects enabled Ollama. |
| `PORT` | Go HTTP listener, default `8080`. |
| `DATABASE_URL` | PostgreSQL Session Pooler URL from **Connect**, port 5432, with URL-encoded password, `sslmode=verify-full`, `sslrootcert=<URL-encoded-absolute-CA-path>` and `sslcertmode=disable`. |
| `MIGRATION_DATABASE_URL` | Required for explicit migration; no runtime URL fallback. Use session mode for advisory locks. |
| `MIGRATION_EXPECTED_HOST`, `MIGRATION_EXPECTED_PORT`, `MIGRATION_EXPECTED_DATABASE`, `MIGRATION_EXPECTED_USER` | Required exact migration target values, checked before connecting. Copy from the independently verified Connect settings and preflight. |
| `TEST_DATABASE_URL` | Optional disposable PostgreSQL database for destructive/rollback integration tests. Never point it at the hosted project. |
| `SUPABASE_URL` | Supabase project URL, used to derive trusted Auth issuer/JWKS URL. |
| `SUPABASE_PUBLISHABLE_KEY` | Public project key used for the backend Auth lookup that verifies the invitee’s current confirmed email. |
| `INVITATION_TOKEN_SECRET` | Stable server-only 32 random bytes encoded as 64 hex characters. Preserve across restarts to support replay of issued links. Changing it invalidates regeneration of existing unexpired links. |
| `SUPABASE_JWT_AUDIENCE`, `SUPABASE_JWT_ALLOWED_ALGORITHMS` | JWT audience and explicit algorithm allowlist; current project read-only metadata advertised ES256. |
| `SUPABASE_JWT_HS256_SECRET` | Only for a project actually configured for HS256; backend-only and at least 32 bytes. Leave empty for asymmetric signing. |
| `CORS_ALLOWED_ORIGINS` | Exact comma-separated browser origins, such as `http://localhost:3000`; no wildcard/path. |
| `REQUEST_TIMEOUT_SECONDS`, `REQUEST_BODY_LIMIT_BYTES`, `LOG_LEVEL` | API operational limits and structured log level. |
| `SUPABASE_STORAGE_BACKEND_KEY`, `SUPABASE_STORAGE_BUCKET` | Server-only `sb_secret_` key and the private `promiseledger-private` bucket. Never expose the key to the browser. |
| `AI_OLLAMA_ENABLED`, `OLLAMA_BASE_URL`, `OLLAMA_MODEL` | Set `true`, `http://127.0.0.1:11434` and the installed model tag for local inference. Disable Ollama cloud features. |
| `AI_PRIVATE_ENABLED`, `AI_PRIVATE_HOSTED_PROJECT_REF`, `AI_PDF_PYTHON` | Enable Phase 4B explicitly and use the same approved synthetic project for Auth, Storage and PostgreSQL. Use an absolute isolated Python path with `pypdf==7.3.1` for static text PDFs. |
| `AI_BYOK_ENABLED`, `AI_BYOK_TIMEOUT_SECONDS` | Cloud AI is disabled by default. Enable for the Phase 4C loopback app with an authorized database at `0004`. Default provider timeout is 12 seconds. [Phase 4C setup and key procedure](development.md#byok-verification) |

Obtain the project URL and browser publishable key from Supabase project settings. Copy the exact Session Pooler host and username from **Connect**, then use the official CA. The existing owner connection bypasses database RLS and owner privilege limits, so the Go API must explicitly authorize every action. Keep the Storage secret key server-side and use the existing private bucket. [Verified TLS instructions](deployment.md#verified-tls-for-postgresql-clients)

### Frontend variables

Set only `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, and `NEXT_PUBLIC_API_URL` in `frontend/.env.local` or `frontend/.env`. The helper prefers `.env.local` and otherwise reads `.env`, matching Next.js development use. These public browser variables must never contain a database password, secret key, Storage key or other backend secret. Configure Supabase Auth redirect allowlist for `http://localhost:3000/auth/callback`. Use exact HTTPS callback origins for a later hosted deployment. Preconfirmed synthetic accounts cover development login. Public registration and recovery require the [SMTP and redirect checks](deployment.md#authentication-and-email).

## Install and run

Open two PowerShell terminals at the repository root. Install pinned dependencies:

```powershell
.\scripts\dev.ps1 -Target backend -Action install
.\scripts\dev.ps1 -Target frontend -Action install
```

The hosted development ledger already contains migrations `0001`–`0004`. Startup does not migrate. Migrations `0001`–`0005` are available locally. Run fresh and upgrade migrations against the disposable local databases below. The [deployment runbook](deployment.md#database-and-tls) owns any separately authorized hosted cutover. [Hosted migration record](../evidence/phase-4c/hosted-acceptance.md)

Start the backend and frontend in separate terminals:

```powershell
.\scripts\dev.ps1 -Target backend -Action dev
.\scripts\dev.ps1 -Target frontend -Action dev
```

Backend tests, analysis, and build:

```powershell
.\scripts\dev.ps1 -Target backend -Action test
.\scripts\dev.ps1 -Target backend -Action vet
Push-Location backend; go build ./...; Pop-Location
```

The helper wraps `go mod download` and `npm ci` for installation and runs Go and Next.js in separate terminals. Frontend checks and build from the repository root follow.

```powershell
.\scripts\dev.ps1 -Target frontend -Action lint
.\scripts\dev.ps1 -Target frontend -Action typecheck
.\scripts\dev.ps1 -Target frontend -Action test
.\scripts\dev.ps1 -Target frontend -Action build
```

For a production frontend build, set the three `NEXT_PUBLIC_*` values from the [production template](../frontend/production.env.example) to exact HTTPS origins and a publishable Supabase key before running `npm run build` in `frontend/`. CI supplies non-routable fixture origins. The landing and Auth shell render locally while a configured API and Auth project are needed for the dashboard.

Run `npm ci --prefix tools/mermaid` and `npm run validate --prefix tools/mermaid` to render Mermaid diagrams. Run `node scripts/check-secrets.mjs` at the repository root for the repository secret check. See [CI](../.github/workflows/ci.yml) for the Go formatting, PostgreSQL, Go vet/build, frontend verification and diagram jobs.

If a running backend has a healthy database, `Invoke-RestMethod http://localhost:8080/health/live` returns liveness and `/health/ready` returns readiness. Readiness returns 503 without PostgreSQL. The API's health responses do not reveal infrastructure details. The sample database URL is a placeholder; never run migrations against an uninspected or shared target.

## PostgreSQL integration tests

Use the isolated Windows PowerShell harness from the repository root:

```powershell
.\scripts\postgres-test.ps1 -Action Start -Port 55433
.\scripts\postgres-test.ps1 -Action Test -Port 55433
.\scripts\postgres-test.ps1 -Action Stop -Port 55433
```

The harness uses official `postgres:17.12-bookworm`, binds only to loopback, generates dedicated credentials in ignored `.test-postgres17.env`, and sets the explicit `TEST_DATABASE_URL`. Tests validate loopback, test login, allowed database names and URL options. They never fall back to `DATABASE_URL`; a missing test URL causes integration cases to skip. The `Test` action recreates only the harness's `promiseledger_fresh` and `promiseledger_upgrade` databases, runs both migration scenarios, then runs the complete Go suite in `promiseledger_test`. `Stop` preserves the PG17 volume; `Reset` deletes only the dedicated PG17 Compose volume. The local server version was verified as `17.12 (Debian 17.12-1.pgdg12+1)`.

From `backend/`, the explicit embedded runner is `go run ./cmd/api migrate`. Supply the disposable target’s own `MIGRATION_DATABASE_URL` and all four independently checked `MIGRATION_EXPECTED_*` values. The command rejects mismatches before connection, holds one session advisory lock, verifies recorded SHA-256 hashes and writes each migration and ledger row in one transaction. Recovery uses an authorized restore or forward fix. See the [deployment runbook](deployment.md#database-and-tls) for preflight and backup procedures.

The Docker report records local compatibility and migration rehearsal results. The hosted cutover report records real Supabase Auth, Storage and authorization behavior. [Isolated PostgreSQL verification](../evidence/phase-3/docker-postgres-verification.md) · [Hosted cutover](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

## Ollama (optional)

Phase 4B uses `qwen2.5:3b` on loopback. Set `OLLAMA_NO_CLOUD=1` before launching Ollama. Manual is the default personal setting. For a new machine, install the approved model before testing.

```powershell
$env:OLLAMA_NO_CLOUD = '1'
ollama serve
# In another terminal, if the model is missing:
ollama pull qwen2.5:3b
ollama list
```

Never bind Ollama to a public interface. Installing a model does not make the rest of the application offline; Auth, PostgreSQL and private Storage still use Supabase in this setup. Review model licensing before redistribution or commercial use.

### Local AI and PDF setup

Use `APP_ENV=development`, `APP_MODE=local` and `AI_OLLAMA_ENABLED=true` with `OLLAMA_BASE_URL=http://127.0.0.1:11434` and an installed `OLLAMA_MODEL`. Set `AI_PRIVATE_ENABLED=true` for the workspace. Match `AI_PRIVATE_HOSTED_PROJECT_REF` to the approved synthetic Supabase project when using hosted development. Leave the project flag empty for the isolated loopback fixture. Keep BYOK off for ordinary local Ollama work. When the private workspace is off, the development-only paste panel can still be used. [Ollama local-only setup](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features)

TXT needs no additional parser. For static text PDF, create a separate Python 3 virtual environment and set `AI_PDF_PYTHON` to the absolute venv interpreter path.

```powershell
python -m venv private/pdf-venv
.\private\pdf-venv\Scripts\python.exe -m pip install pypdf==7.3.1
```

The ignored `private/` directory keeps this environment machine-local. See [PDF boundaries](ai-governance.md#private-source-import).

## BYOK verification

Use the loopback development app and an authorized target at `0004` or a disposable fixture with the required migrations applied. Set `AI_PRIVATE_ENABLED=true` and explicitly opt in with `AI_BYOK_ENABLED=true`. `AI_BYOK_TIMEOUT_SECONDS` accepts 1–45 and defaults to 12 seconds. The API request deadline still applies. The Docker harness and frontend tests use synthetic data and dummy provider credentials.

For a separately authorized live smoke, use the two synthetic accounts and a provider account authorized by the requester. Enter each key directly into the masked workspace field. Keep keys out of shells, config files, traces, screenshots and evidence. Use **Check provider connection** for model metadata, then have both parties grant permission for the particular provider. Confirm one small synthetic extraction and one cited draft generation per provider after preview, using each requester’s own key. Check private history and selective sharing. Clear the field and sign out afterward. Both live cloud-provider checks remain open. [Consent and verification contract](ai-governance.md#credentials-and-consent)

## Scope and evidence boundary

The synthetic development workflow covers Auth, agreements, execution and the Phase 4B workspace. Use the hosted integration report for live results and the isolated reports for fixture coverage. Keep real agreements, credentials and tokens out of evidence. [Hosted results](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)
