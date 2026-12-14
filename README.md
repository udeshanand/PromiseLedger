# PromiseLedger

**Hosted development update (2026-12-12).** The existing synthetic Supabase project is the primary development datastore. Hosted migrations `0002` and `0003` committed separately with their original checksums and preserved existing records. The cutover report records application verification and remaining limits. [Hosted integration evidence](evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

PromiseLedger helps two parties establish shared agreements, track commitments, and maintain an auditable record of their obligations.

## Project status

Phase 5 prepares the production configuration and restricted runtime for a synthetic public demo. The hosted schema remains at `0004`. Applying `0005`, enabling both TLS legs, configuring external email and launching remain operator actions. [Deployment runbook](docs/17-production-deployment.md) · [Phase 5 readiness evidence](evidence/phase-5/deployment-readiness.md)

**PHASE 4C HOSTED MVP VERIFIED — EXPLICIT LIVE PROVIDER LIMITATIONS** (2026-12-14). The synthetic Supabase project is migrated through `0004`. Default-off Gemini and OpenAI BYOK passed hosted application checks using deterministic provider fixtures. Both live provider smokes remain open. [Phase 4C setup and contracts](docs/16-phase-4c-byok.md) · [Hosted Phase 4C acceptance](evidence/phase-4c/hosted-acceptance.md)

Foundation v1.2 is the approved engineering baseline. Phase 1 and Phase 2 are **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT LIMITATIONS**. Phase 3 execution and Phase 4B private AI passed their targeted synthetic hosted workflows. The prior local verification remains available. [Phase 3 evidence](evidence/phase-3/README.md) · [Phase 4A.1 browser evidence](evidence/phase-4/phase-4a1-browser-verification.md) · [Phase 4B verification](evidence/phase-4/phase-4b-verification.md)

The hosted experience is intended as a synthetic-data demonstration. Do not use real confidential agreements. PromiseLedger does not transfer money, provide escrow, or replace professional legal advice. No regulatory compliance or production-readiness claim is made.

**PHASE 4B ACCEPTED FOR LOCAL HACKATHON MVP — WITH EXPLICIT LIMITATIONS** (historical developer decision, 2026-12-12). The earlier local acceptance covers the isolated synthetic environment, including desktop and mobile browser checks. Live Ollama passed on an unchanged retry after the first brief returned an empty draft. [Local Phase 4B security and acceptance evidence](evidence/phase-4/phase-4b-security-remediation.md)

## Technology

- Next.js and TypeScript frontend.
- Go modular-monolith REST API.
- PostgreSQL with Supabase Auth and private Storage as the hosted target.
- Manual editing, optional local Ollama and optional user-funded Gemini or OpenAI BYOK.
- Vercel frontend and Render API remain planned public deployment targets.

## Repository guide

| Path | Purpose |
|---|---|
| `AGENTS.md` | Project and agent operating contract |
| `docs/01`–`docs/10` | Foundation v1.2 product, architecture, workflows, data, API, AI, security, delivery, evidence and deployment baseline |
| `docs/11-phase-0.md` | Historical Phase 0 findings and unresolved feasibility checks |
| `docs/12-phase-1.md` | Phase 1 scope, implementation status, local verification and blockers |
| `backend/` | Go API, tests, environment template and PostgreSQL migration |
| `frontend/` | Next.js authentication, agreement and Phase 3 execution UI and tests |
| `tools/mermaid/` | Pinned diagram renderer and validation script |
| `evidence/` | Phase evidence and risk register |
| `scripts/` | Windows PowerShell development and repository secret checks |

Read `AGENTS.md`, the docs in order, and phase evidence before continuing work. The developer authorized the original private-input 4B milestone. [Phase 4B setup and contracts](docs/16-phase-4b.md) · [Phase 4 evidence](evidence/phase-4/README.md)

## Local development

Requirements and exact Windows PowerShell commands are in [docs/12-phase-1.md](docs/12-phase-1.md), [backend/README.md](backend/README.md), and [frontend/README.md](frontend/README.md). In short:

1. Install Go 1.26.12 or a newer supported release, Node.js 22.18+ and npm.
2. Copy `backend/.env.example` to `backend/.env` and `frontend/.env.example` to `frontend/.env.local`; set only the required values.
3. Install pinned dependencies with `go mod download` and `npm ci`.
4. Use the existing synthetic Supabase project for PostgreSQL, Auth and private Storage. Set the Session Pooler to port 5432 with a URL-encoded password, `sslmode=verify-full`, and the official Supabase CA. The hosted ledger already contains `0001`–`0004`.
5. Start the Go API and Next.js in separate PowerShell terminals using `scripts/dev.ps1`. Run local Ollama with cloud features disabled for Phase 4B. Use Docker PostgreSQL for isolated regression tests and migration rehearsals. [Development commands](docs/13-local-development.md#install-and-run)

The Go API can start without a database for liveness; readiness returns HTTP 503 until PostgreSQL is reachable. The dashboard requires Supabase Auth and the Go profile endpoint. Never put a database password, service-role/secret key or backend credential in frontend variables.

## Verification

Run backend checks from `backend/`: `go test ./...`, `go vet ./...`, and `go build ./...`. PostgreSQL integration tests require `TEST_DATABASE_URL` pointed only at a dedicated disposable test database; otherwise they explicitly skip. Run frontend checks from `frontend/`: `npm ci`, then `npm run lint`, `npm run typecheck`, `npm run test`, and `npm run build` with the three HTTPS production settings. CI uses synthetic public settings for the build. `npm run validate --prefix tools/mermaid` validates and renders all Mermaid blocks. GitHub Actions is configured but a successful hosted CI run has not been observed. [Build environment](frontend/README.md#powershell-commands)

See [Phase 1 evidence](evidence/phase-1/README.md) for actual command results. The foundation migration and schema catalog were verified on the dedicated Supabase project. Two preconfirmed synthetic accounts passed real browser login, profile, session refresh and logout checks. The seven PostgreSQL integration cases deferred during Phase 1 ran successfully in the disposable PostgreSQL 18 environment during Phase 2 verification; historical Phase 1 records still show their original skipped status. Registration inbox delivery and production hardening remain deferred. The detailed Phase 1 status and local setup are in [docs/12-phase-1.md](docs/12-phase-1.md) and [docs/13-local-development.md](docs/13-local-development.md).

Phase 2 reuses the existing 16-table schema without a new migration. The two-party browser workflow, prior read-only Supabase persistence, isolated PostgreSQL integration tests, durable idempotency regression tests, live agreement/invitation replay and version comparison are recorded in the [Phase 2 acceptance follow-up](evidence/phase-2/acceptance-follow-up.md). Live approval/redemption replay, independent database side-effect counts, direct Client-approval HTTP status, persisted differing-content comparison, and live environment restoration remain deferred verification items under the authorized MVP decision.

## Revision history

| Revision | Date | Summary |
|---|---|---|
| Foundation 1.0 | 2026-11-29 | Initial proposed foundation. |
| Foundation 1.1 | 2026-11-29 | Added BYOK, Ollama, manual fallback and hosted target. |
| Foundation 1.2 | 2026-11-29 | Accepted membership, amendment, payment correction, privacy, integrity, consent and deployment refinements. |
| Phase 1 documentation update | 2026-11-30 | Recorded implementation status and verification against the same v1.2 baseline; see `docs/12-phase-1.md` and `evidence/phase-1/`. No competing baseline created. |
| Phase 2 MVP acceptance | 2026-12-01 | Developer-authorized completion with explicit verification limitations; see `evidence/phase-2/acceptance-follow-up.md` and `evidence/final-verification-backlog.md`. |
| Hackathon MVP infrastructure exception (ADR-18) | 2026-11-30 | Approved single Supabase project, Session Pooler and encrypted `sslmode=require`; retained stronger controls for production hardening. |
| Hackathon MVP authentication acceptance (ADR-19) | 2026-11-30 | Two preconfirmed synthetic accounts verified the Auth/profile lifecycle; inbox delivery and production hardening remain deferred. |
