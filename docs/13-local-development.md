# Local development and environment setup

Foundation v1.2 Phase 1 local setup is Windows PowerShell-oriented. It uses Next.js, Go, PostgreSQL/Supabase Auth and private Storage, and optional loopback Ollama. Supabase remains a hosted dependency in this setup; it is not fully offline. Use synthetic data only.

## Machine and prerequisites observed

Phase 1 observed Go 1.25.0, Node.js 22.18.0, npm 10.9.3, Git 2.51.0, Docker 29.2.1 and Ollama 0.40.19. Docker was installed but its engine was unavailable. No local PostgreSQL server, `psql`, or dedicated test database was available. The exact pinned dependencies are in `backend/go.sum`, `frontend/package-lock.json`, and `tools/mermaid/package-lock.json`.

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
| `DATABASE_URL` | Runtime PostgreSQL URL for the dedicated app login. Remote URLs require `sslmode=verify-full`. |
| `MIGRATION_DATABASE_URL` | Separate owner/migration URL, required only for `migrate`; use direct or session-pooler connection for advisory locks. |
| `SUPABASE_URL` | Supabase project URL, used to derive trusted Auth issuer/JWKS URL. |
| `SUPABASE_JWT_AUDIENCE`, `SUPABASE_JWT_ALLOWED_ALGORITHMS` | JWT audience and explicit algorithm allowlist; current project read-only metadata advertised ES256. |
| `SUPABASE_JWT_HS256_SECRET` | Only for a project actually configured for HS256; backend-only and at least 32 bytes. Leave empty for asymmetric signing. |
| `CORS_ALLOWED_ORIGINS` | Exact comma-separated browser origins, such as `http://localhost:3000`; no wildcard/path. |
| `REQUEST_TIMEOUT_SECONDS`, `REQUEST_BODY_LIMIT_BYTES`, `LOG_LEVEL` | API operational limits and structured log level. |
| `SUPABASE_STORAGE_BACKEND_KEY`, `SUPABASE_STORAGE_BUCKET` | Server-only private Storage credential and manually created private bucket name. Not configured in the current environment. |
| `AI_OLLAMA_ENABLED`, `AI_BYOK_ENABLED`, `OLLAMA_BASE_URL`, `OLLAMA_MODEL` | Reserved local AI configuration; Phase 1 has no AI execution route. Ollama must stay on loopback and is disabled in cloud mode. |

Obtain the project URL and browser publishable key from the Supabase project settings. Obtain database connection details from the project's **Connect** panel. Configure a dedicated runtime login with inherited membership in the migration-created `promiseledger_app` role; do not use the owner/migration login as the API login. Configure the migration URL separately. The Storage backend key is privileged and must stay server-side. Create the named bucket as private before enabling Storage use.

### Frontend variables

Set only `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, and `NEXT_PUBLIC_API_URL` in `frontend/.env.local`. These public browser variables must never contain a database password, service-role/secret key, Storage key or other backend secret. Configure Supabase Auth redirect allowlist for `http://localhost:3000/auth/callback`. Use exact HTTPS callback origins for a later hosted deployment. Email verification/delivery depends on Supabase project configuration and has not been verified here.

## Install and run

Open two PowerShell terminals at the repository root. Install pinned dependencies:

```powershell
.\scripts\dev.ps1 -Target backend -Action install
.\scripts\dev.ps1 -Target frontend -Action install
```

Apply migrations only to a dedicated development database after setting both DB URLs and confirming the target:

```powershell
.\scripts\dev.ps1 -Target backend -Action migrate
```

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

If a running backend has a healthy database, `Invoke-RestMethod http://localhost:8080/health/live` returns liveness and `/health/ready` returns readiness. Readiness returns 503 without PostgreSQL. The API's health responses do not reveal infrastructure details. The sample database URL is a placeholder; do not run migrations until the target is replaced with a dedicated database.

## PostgreSQL integration tests

Set `TEST_DATABASE_URL` only for a disposable dedicated PostgreSQL database. The integration suite runs the migration and writes synthetic fixtures. It checks migration/RLS, membership uniqueness and agreement-scoped references, transaction rollback, concurrent role uniqueness, payment roles/caps/corrections, idempotency replay/conflict/concurrency/cleanup, and concurrent audit-chain append. It must never target production or a shared project containing unrelated data. Without `TEST_DATABASE_URL`, the tests explicitly skip database integration.

## Ollama (optional)

Ollama was present at version 0.40.19 and the loopback API responded, but no model was installed during Phase 1. A suitable first candidate for the observed 16 GB RAM/6 GB VRAM is `qwen2.5:3b` (Ollama lists the default tag as Q4_K_M, 1.9 GB); no actual inference or quality result is claimed. If the owner approves downloading it:

```powershell
ollama serve
# In another terminal, after approval:
ollama pull qwen2.5:3b
ollama list
```

Never bind Ollama to a public interface. Installing a model does not make the rest of the application offline; Auth, PostgreSQL and private Storage still use Supabase in this setup. Review model licensing before redistribution or commercial use.

## Scope and evidence boundary

`GET /health/live`, `GET /health/ready`, and authenticated `GET /api/v1/me` are the implemented API routes. Complete agreement workflows, real auth browser proof, evidence routes, AI, notifications and deployment are not part of Phase 1. Record only actual commands/results in `evidence/phase-1/`; do not place secrets, real agreements or authentication tokens there.
