# PromiseLedger

PromiseLedger helps two parties establish shared agreements, track commitments, and maintain an auditable record of their obligations.

## Project status

Foundation v1.2 is the approved engineering baseline. Phase 1 is in progress on `feature/phase-1-foundation`. This repository currently contains the application foundation: a Go API, Next.js shell, Supabase Auth/JWKS integration, foundational PostgreSQL migration, scoped authorization and reusable security utilities. Agreement creation, invitations, approvals, obligations, payment workflows, evidence routes, AI and deployment are not implemented.

The hosted experience is intended as a synthetic-data demonstration. Do not use real confidential agreements. PromiseLedger does not transfer money, provide escrow, or replace professional legal advice. No regulatory compliance or production-readiness claim is made.

## Technology

- Next.js and TypeScript frontend.
- Go modular-monolith REST API.
- PostgreSQL with Supabase Auth and private Storage as the hosted target.
- Optional local Ollama; user-owned BYOK only in the designated later AI phase. There is no platform-funded inference.
- Vercel frontend and Render API remain planned deployment targets; nothing is deployed by this repository state.

## Repository guide

| Path | Purpose |
|---|---|
| `AGENTS.md` | Project and agent operating contract |
| `docs/01`–`docs/10` | Foundation v1.2 product, architecture, workflows, data, API, AI, security, delivery, evidence and deployment baseline |
| `docs/11-phase-0.md` | Historical Phase 0 findings and unresolved feasibility checks |
| `docs/12-phase-1.md` | Phase 1 scope, implementation status, local verification and blockers |
| `backend/` | Go API, tests, environment template and PostgreSQL migration |
| `frontend/` | Next.js shell, authentication UI and frontend tests |
| `tools/mermaid/` | Pinned diagram renderer and validation script |
| `evidence/` | Phase evidence and risk register |
| `scripts/` | Windows PowerShell development and repository secret checks |

Read `AGENTS.md`, the docs in order, and Phase 0/1 evidence before continuing work. Phase 1 is authorized; Phase 2 requires a separate explicit instruction.

## Local development

Requirements and exact Windows PowerShell commands are in [docs/12-phase-1.md](docs/12-phase-1.md), [backend/README.md](backend/README.md), and [frontend/README.md](frontend/README.md). In short:

1. Install Go 1.25+, Node.js 22.18+ and npm.
2. Copy `backend/.env.example` to `backend/.env` and `frontend/.env.example` to `frontend/.env.local`; set only the required values.
3. Install pinned dependencies with `go mod download` and `npm ci`.
4. Start the API and frontend in separate PowerShell terminals using `scripts/dev.ps1`.
5. Configure a dedicated development Supabase project for Auth, PostgreSQL and private Storage. Local development is not fully offline.

The Go API can start without a database for liveness; readiness returns HTTP 503 until PostgreSQL is reachable. The dashboard requires Supabase Auth and the Go profile endpoint. Never put a database password, service-role/secret key or backend credential in frontend variables.

## Verification

Run backend checks from `backend/`: `go test ./...`, `go vet ./...`, and `go build ./...`. PostgreSQL integration tests require `TEST_DATABASE_URL` pointed only at a dedicated disposable test database; otherwise they explicitly skip. Run frontend checks from `frontend/`: `npm ci`, then `npm run lint`, `npm run typecheck`, `npm run test`, and `npm run build`. `npm run validate --prefix tools/mermaid` validates and renders all Mermaid blocks. GitHub Actions is configured but a successful hosted CI run has not been observed.

See [Phase 1 evidence](evidence/phase-1/README.md) for actual command results. Live Supabase database, real-account browser flow, private Storage settings, local Ollama inference and exact hackathon rules must be distinguished from mocks or documentation-only checks. The detailed Phase 1 status and local setup are in [docs/12-phase-1.md](docs/12-phase-1.md) and [docs/13-local-development.md](docs/13-local-development.md).

## Revision history

| Revision | Date | Summary |
|---|---|---|
| Foundation 1.0 | 2026-11-29 | Initial proposed foundation. |
| Foundation 1.1 | 2026-11-29 | Added BYOK, Ollama, manual fallback and hosted target. |
| Foundation 1.2 | 2026-11-29 | Accepted membership, amendment, payment correction, privacy, integrity, consent and deployment refinements. |
| Phase 1 documentation update | 2026-11-30 | Recorded implementation status and verification against the same v1.2 baseline; see `docs/12-phase-1.md` and `evidence/phase-1/`. No competing baseline created. |
