# Local development and environment setup

Run Next.js, Go and Ollama locally. Use the approved hosted Supabase project for PostgreSQL, Auth and private Storage. Reserve Docker PostgreSQL for isolated regressions and migration rehearsals. Use synthetic data only. [Hosted cutover evidence](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

## Machine and prerequisites observed

Current backend builds require Go 1.26.12 or a newer supported release. Run `go version` from `backend/` to check the active toolchain.

Phase 1 observed Go 1.25.0, Node.js 22.18.0, npm 10.9.3, Git 2.51.0, Docker 29.2.1 and Ollama 0.40.19. The hosted Supabase project supplies PostgreSQL for the MVP; Docker and local PostgreSQL are not required for normal startup. A dedicated disposable database is required when rerunning the seven write/rollback integration tests; they were executed successfully against disposable PostgreSQL 18 during Phase 2 verification. The exact pinned dependencies are in `backend/go.sum`, `frontend/package-lock.json`, and `tools/mermaid/package-lock.json`.

If a prerequisite is missing, install it separately using its official Windows instructions; this repository does not install system software automatically.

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
| `SUPABASE_JWT_AUDIENCE`, `SUPABASE_JWT_ALLOWED_ALGORITHMS` | JWT audience and explicit algorithm allowlist; current project read-only metadata advertised ES256. |
| `SUPABASE_JWT_HS256_SECRET` | Only for a project actually configured for HS256; backend-only and at least 32 bytes. Leave empty for asymmetric signing. |
| `CORS_ALLOWED_ORIGINS` | Exact comma-separated browser origins, such as `http://localhost:3000`; no wildcard/path. |
| `REQUEST_TIMEOUT_SECONDS`, `REQUEST_BODY_LIMIT_BYTES`, `LOG_LEVEL` | API operational limits and structured log level. |
| `SUPABASE_STORAGE_BACKEND_KEY`, `SUPABASE_STORAGE_BUCKET` | Server-only `sb_secret_` key and private Storage bucket name. Never expose the key to the browser. |
| `AI_OLLAMA_ENABLED`, `OLLAMA_BASE_URL`, `OLLAMA_MODEL` | Set `true`, `http://127.0.0.1:11434` and the installed model tag for local inference. Disable Ollama cloud features. |
| `AI_PRIVATE_ENABLED`, `AI_PRIVATE_HOSTED_PROJECT_REF`, `AI_PDF_PYTHON` | Enable Phase 4B explicitly and use the same approved synthetic project for Auth, Storage and PostgreSQL. Use an absolute isolated Python path with `pypdf==7.3.1` for static text PDFs. |
| `AI_BYOK_ENABLED`, `AI_BYOK_TIMEOUT_SECONDS` | Cloud AI is disabled by default. Enable for the Phase 4C loopback app with an authorized database at `0004`. Default provider timeout is 12 seconds. [Phase 4C setup and key procedure](16-phase-4c-byok.md#configuration-and-operator-verification) |

Obtain the project URL and browser publishable key from Supabase project settings. Copy the exact Session Pooler host and username from **Connect**, then use the official CA. The existing owner connection bypasses database RLS and owner privilege limits, so the Go API must explicitly authorize every action. Keep the Storage secret key server-side and use the existing private bucket. [Verified TLS instructions](10-deployment.md#verified-tls-for-postgresql-clients)

### Frontend variables

Set only `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, and `NEXT_PUBLIC_API_URL` in `frontend/.env.local` or `frontend/.env`. The helper prefers `.env.local` and otherwise reads `.env`, matching Next.js development use. These public browser variables must never contain a database password, secret key, Storage key or other backend secret. Configure Supabase Auth redirect allowlist for `http://localhost:3000/auth/callback`. Use exact HTTPS callback origins for a later hosted deployment. Email verification/delivery depends on Supabase project configuration and has not been verified here.

## Install and run

Open two PowerShell terminals at the repository root. Install pinned dependencies:

```powershell
.\scripts\dev.ps1 -Target backend -Action install
.\scripts\dev.ps1 -Target frontend -Action install
```

The hosted development ledger already contains migrations `0001`–`0004`. Startup does not migrate. For a separately authorized hosted cutover, use the reviewed per-phase bundle after verifying the target, ledger and TLS. Run fresh and upgrade migrations against the disposable local databases below. [Hosted migration record](../evidence/phase-4c/hosted-acceptance.md)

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

Frontend checks:

```powershell
.\scripts\dev.ps1 -Target frontend -Action lint
.\scripts\dev.ps1 -Target frontend -Action typecheck
.\scripts\dev.ps1 -Target frontend -Action test
.\scripts\dev.ps1 -Target frontend -Action build
```

If a running backend has a healthy database, `Invoke-RestMethod http://localhost:8080/health/live` returns liveness and `/health/ready` returns readiness. Readiness returns 503 without PostgreSQL. The API's health responses do not reveal infrastructure details. The sample database URL is a placeholder; never run migrations against an uninspected or shared target.

## PostgreSQL integration tests

Use the isolated Windows PowerShell harness from the repository root:

```powershell
.\scripts\postgres-test.ps1 -Action Start -Port 55433
.\scripts\postgres-test.ps1 -Action Test -Port 55433
.\scripts\postgres-test.ps1 -Action Stop -Port 55433
```

The harness uses official `postgres:17.12-bookworm`, binds only to loopback, generates dedicated credentials in ignored `.test-postgres17.env`, and sets the explicit `TEST_DATABASE_URL`. Tests validate loopback, test login, allowed database names and URL options. They never fall back to `DATABASE_URL`; a missing test URL causes integration cases to skip. The `Test` action recreates only the harness's `promiseledger_fresh` and `promiseledger_upgrade` databases, runs both migration scenarios, then runs the complete Go suite in `promiseledger_test`. `Stop` preserves the PG17 volume; `Reset` deletes only the dedicated PG17 Compose volume. The local server version was verified as `17.12 (Debian 17.12-1.pgdg12+1)`.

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

## Scope and evidence boundary

The synthetic development workflow covers Auth, agreements, execution and the Phase 4B workspace. Use the hosted integration report for live results and the isolated reports for fixture coverage. Keep real agreements, credentials and tokens out of evidence. [Hosted results](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)
