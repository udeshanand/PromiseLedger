# Phase 1 implementation and verification report

**Historical record.** Status, commands and decisions reflect the original phase. Current contracts are linked from the [evidence index](../README.md).

**Baseline:** Foundation v1.2. **Status:** PHASE 1 COMPLETE FOR HACKATHON MVP — WITH EXPLICIT LIMITATIONS. **As of:** 2026-11-30.

The 2026-11-30 [acceptance follow-up](acceptance-follow-up.md) reran local checks, fixed sign-out failure handling, and confirmed that live PostgreSQL, real Auth, Storage and browser acceptance remain blocked. At that check, the backend URL lacked `sslmode=verify-full`; separate migration/test URLs and a controlled synthetic identity were also missing. No migration or live data write occurred.

A later [read-only connection diagnostic](db-connectivity-follow-up.md) observed `sslmode=verify-full` in the current URL and successful pooler DNS/TCP, but pgx stopped at an untrusted certificate authority before login. The URL still uses the Supabase owner identity as runtime, and migration/test URLs remain absent. Modern Supabase API keys worked on read-only Auth health and private-bucket lookup; a Storage request-header compatibility defect was fixed and unit tested. No database or Storage write occurred.

The user then approved ADR-18's simplified hackathon MVP configuration. The [MVP verification follow-up](mvp-follow-up.md) supersedes earlier connection and migration status: `sslmode=require` connected through the Session Pooler, the explicit foundation migration ran, and a read-only catalog check found all 16 domain tables and matching migration checksum. The seven write/rollback integration cases were deferred at Phase 1 close and later ran successfully in the disposable PostgreSQL 18 environment; see the Phase 2 [acceptance follow-up](../phase-2/acceptance-follow-up.md). ADR-19 and the subsequent [authenticated acceptance follow-up](auth-acceptance.md) supersede that report's remaining Auth blocker: two developer-controlled preconfirmed synthetic accounts completed the live login, profile, refresh and logout journey. Registration inbox delivery remains deferred.

At the Phase 1 boundary, Phase 2 had not started. Phase 1 establishes a runnable Go API and Next.js shell, reusable security and persistence foundations, a proposed executable schema, local tests, CI configuration, and reproducible developer instructions. It does not implement agreement, invitation, approval, amendment, obligation, payment, evidence-route, or AI product workflows; later Phase 2 authorization and acceptance are tracked separately in `evidence/phase-2/`.

## Status vocabulary

- **Implemented** means code or a workflow file exists.
- **Unit verified** means a local automated test exercised the component, usually with an in-memory dependency.
- **Live verified** means a real external service/database/account was exercised. Do not infer this from a mock, build, or configuration check.
- **Blocked** means the required safe test dependency or credential was unavailable.
- **Deferred** means the work belongs to a later authorized phase.

## Implemented foundation

| Area | Implemented | Verification boundary |
|---|---|---|
| Go API | Config validation, graceful shutdown, structured logs, request IDs, timeouts/body limits, panic recovery, exact CORS allowlist, safe errors, live/ready routes, authenticated profile bootstrap/retrieval | `go test`, `go vet`, and `go build` passed; HTTP handlers tested with `httptest`. A separate loopback smoke request timed out in this execution environment. |
| Auth and authorization | Supabase JWT signature/issuer/audience/time/subject checks, bounded asymmetric JWKS cache and key refresh, agreement membership resolver and role helpers | JWT and authorization unit tests passed. Two real synthetic-account sign-ins reached the authenticated dashboard and distinct API-backed profiles. The profile route uses the verified JWT subject; direct token-payload comparison was not performed. |
| PostgreSQL foundation | Versioned migration runner with advisory lock/checksum ledger and an initial schema covering profiles, agreements, memberships, invites, versions, terms, approvals, obligations, submissions, evidence, payments/corrections, documents, disputes, audit, and idempotency; scoped constraints, triggers, RLS and restricted application role | Explicit migration applied to the inspected dedicated project. Catalog checks found 16 domain tables, ledger checksum match, RLS policies, constraints, indexes and triggers. Seven Phase 1 behavioral integration tests were later executed successfully against disposable PostgreSQL 18 during Phase 2 verification. |
| Canonical content | Schema-versioned RFC 8785 JCS serialization, NFC normalization/collision detection, SHA-256 and exact-safe-integer rejection | Golden/unit fixtures pass. Domain approval workflow is deferred. |
| Audit | Transaction-aware append helper, agreement-row lock serialization, canonical hash and chain verifier | Hash/unit tests pass; database append/concurrency test is blocked without a disposable test database. No external trusted checkpoint signer is implemented. |
| Idempotency | Actor+operation+key scope, fingerprint, 24-hour record window, replay/conflict semantics, lazy expired-key replacement, and bounded cleanup helper using `SKIP LOCKED` | Fingerprint/unit tests pass; replay/conflict/concurrency/cleanup database tests are blocked. Cleanup is callable in a maintenance transaction; no scheduler or worker exists. |
| Storage | Private Supabase object adapter, server-generated agreement object keys, membership-aware upload/download helpers, 10 MiB size/type/content checks, SHA-256 metadata and at-most-60-second signing | Unit tests and live private-bucket, synthetic upload, signed URL expiry and cleanup checks passed. Agreement-level authorization remains unverified until workflows exist. |
| Frontend | Landing page with synthetic-data notice, registration/login, PKCE callback, session restoration/provider, protected dashboard/profile fetch, logout, responsive empty/error/unavailable states | Prior lint, typecheck, tests and production build passed. Two real synthetic-account browser journeys reached the protected dashboard, restored on refresh and signed out. Focused sign-out/provider regression: 3 tests passed. |
| CI and tools | GitHub Actions workflow; pinned Mermaid CLI; repository secret scan | Workflow file was not run on GitHub. Mermaid source validation and rendering passed locally for all 22 diagrams. Secret scanner was corrected to inspect Git-tracked and non-ignored untracked files, then locally rerun (result recorded in evidence). |

## Database and transaction constraints

The migration declares the Foundation v1.2 logical schema, including composite agreement-scoped relationships, unique member per agreement/user and per agreement/role, unique version number, unique member approval, one active version, one open amendment, stable obligation key/instance strategy, immutable approved content and historical payment/correction rows, role/state/currency/amount checks, scoped idempotency uniqueness, and append-only audit/approval privileges. Agreement creator membership is a deferred composite foreign key so draft creation plus initial membership must commit in one transaction.

Version activation and amendment activation remain service-level transaction algorithms, not Phase 1 endpoints. The database pointer constraints are deferred until transaction commit; the eventual service must lock the agreement row, compare expected revision, bind both approvals to the same exact content hash, update the active version pointer/revision and append audit atomically. Payment guards use an obligation-scoped advisory transaction lock before checking confirmed totals. Normal payment reports are CLIENT-only; a linked correction may be requested by either member, then requires hash-bound approval from both members before re-entering `REPORTED`. Database behavior is not verified until the integration suite runs on PostgreSQL.

ADR-18 permits the hackathon MVP to use the existing Supabase owner login for both explicit migration and API runtime over `sslmode=require`. That login bypasses table RLS and owner privilege restrictions; the existing RLS policies and `promiseledger_app` grants remain for future restricted-role use. The current `/api/v1/me` scopes its query to the verified JWT subject, and every future domain route must explicitly enforce membership and party role in Go. Supabase browser roles have no direct domain-table SELECT grants. `verify-full`, a non-owner `NOBYPASSRLS` runtime login, separate migration credentials and an isolated integration database remain production hardening. The migration connection must preserve a session for advisory locks.

## API currently implemented

| Method | Route | Access | Result |
|---|---|---|---|
| GET | `/health/live` | Public | Minimal process liveness |
| GET | `/health/ready` | Public | Minimal DB/application readiness, 503 if DB unavailable |
| GET | `/api/v1/me` | Valid Supabase bearer token | Idempotently creates/returns only the verified subject's profile |

No agreement or payment write endpoint is implemented. Standard API errors contain code, safe message, request ID and optional field errors. CORS uses only exact configured origins and bearer authorization; it does not enable credentialed browser cookies.

## Environment and secret boundary

Templates are in `backend/.env.example` and `frontend/.env.example`; current variable descriptions and setup are in the [development guide](../../docs/development.md). Ignored `.env` files exist locally and were not copied into evidence or Git. The backend template uses `DATABASE_URL` for normal runtime and explicit migration fallback, with optional `MIGRATION_DATABASE_URL` and disposable `TEST_DATABASE_URL`; it also separates Supabase JWT, CORS, private Storage and logging settings. Frontend public configuration is limited to Supabase URL, publishable key and API URL. No browser BYOK or persistent credential code exists.

## Phase 0 feasibility follow-up

### Ollama

Observed on the supplied Windows 11 machine (Ryzen 5 8000 series, 16 GB RAM, NVIDIA RTX 3050 with 6 GB VRAM): Ollama CLI 0.40.19 is installed, `ollama serve` was started, and the local tags API returned an empty model list. **No inference was run.** The test is BLOCKED because no model is installed. The candidate `qwen2.5:3b` tag is listed by Ollama at 1.9 GB/Q4_K_M and should fit the stated memory as a first trial, but runtime latency, schema adherence, malformed-input handling, extraction quality and license suitability were not tested. Do not download it without approval. Setup command if approved: `ollama pull qwen2.5:3b`; verify with `ollama list` and run the synthetic extraction contract from the Phase 0 feasibility plan. Local inference does not make the Supabase-backed app offline.

Source accessed 2026-11-30: [Ollama qwen2.5:3b model page](https://ollama.com/library/qwen2.5:3b). It identifies the 3B model as Q4_K_M, 1.9 GB and under the Qwen license; review the license before distribution or commercial use.

### Supabase

The earlier read-only Auth check on 2026-11-30 observed JWKS advertising ES256 and an available email provider. No key, URL value, account or response secret is reproduced here. Subsequent SQL, migration, bucket and synthetic object checks are recorded in the MVP follow-up. Two preconfirmed accounts later completed real sign-in and profile checks; no controlled inbox was available for registration email delivery or verification testing.

### Hosting and free-tier feasibility

Official provider materials checked 2026-11-30:

- [Vercel Hobby plan](https://vercel.com/docs/plans/hobby) and [Vercel Terms](https://vercel.com/legal/terms): Hobby is restricted to personal, non-commercial use. Whether this hackathon demo qualifies is not established; do not assume it does.
- [Render free services](https://render.com/docs/free): free web services spin down after 15 minutes without inbound traffic, take about a minute to wake, use ephemeral filesystems, and have monthly usage limits. Do not store persistent application data there or promise continuous availability.
- [Supabase pricing](https://supabase.com/pricing): the page currently lists Free at $0 with 500 MB database, 1 GB file storage and pause after one week inactivity (among other quotas). Limits can change and do not constitute a production suitability finding.

The Vercel/Render/Supabase topology remains a proposed deployment target. It was not deployed or end-to-end validated. Hosted app should expose synthetic demo data only and use manual AI mode until separately implemented BYOK/local mode. Render cold start and Supabase project pause affect demo availability.

### Hackathon rules

The exact one-month “Build with Codex” submission described by the project has not been identified from authoritative event materials. Search found [OpenAI Build Week 2026 official Devpost rules](https://openai.devpost.com/rules), with a July 13–21, 2026 submission period, plus other Codex events; these are not evidence that this is the same event. As of this report, the exact event's eight lifecycle stage names, judging criteria, evidence pack, public-repository/runnable-release requirements, solo eligibility, submission cutoff and eligibility remain UNVERIFIED. The earlier provisional lifecycle names/rubric remain provisional and must not be presented as official. Ask for the exact official event link before submission planning.

## Verification and blockers

Local Go unit tests, `go vet`, build, frontend lint/typecheck/tests/build, and Mermaid validation/rendering were performed. See `evidence/phase-1/command-log.md` for the initial checks, `evidence/phase-1/mvp-follow-up.md` for infrastructure results, and `evidence/phase-1/auth-acceptance.md` for the latest browser Auth results. At the Phase 1 boundary, seven PostgreSQL integration tests skipped because `TEST_DATABASE_URL` was unset; all seven later ran successfully in the disposable PostgreSQL 18 environment during Phase 2 verification (see `evidence/phase-2/acceptance-follow-up.md`). Live API smoke returned liveness/readiness 200 and unauthenticated `/api/v1/me` 401. Two real synthetic-account sign-ins reached separate authenticated profiles; refresh, logout, invalid password and invalid token behavior were observed. Hosted CI, deployment and model inference were not performed.

Under ADR-18, the migration, catalog, API health, private bucket and synthetic signed URL checks have been observed. Under ADR-19, the mandatory functional Auth/profile/session/logout and basic two-account isolation gate has been observed. The seven write/rollback database tests were deferred at Phase 1 close and later passed against disposable PostgreSQL 18; this does not verify the restricted runtime role against Supabase. Registration email delivery/inbox verification, runtime RLS under a restricted login, `verify-full`, production security audit and agreement-level Storage authorization remain explicitly deferred. Ollama inference and exact event verification are independent outstanding Phase 0 checks.

Phase 1 is **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT LIMITATIONS**, not production-ready. Phase 1 implementation stopped at its boundary; Phase 2 was separately authorized on 2026-11-30 and is tracked in `evidence/phase-2/`.

Local branch: `feature/phase-1-foundation`. Documentation/evidence commit: `0ccf932`. Application foundation commit: `a94a32e`. Phase 0 commits were preserved; no remote push was made.
