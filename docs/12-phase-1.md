# Phase 1 implementation and verification report

**Baseline:** Foundation v1.2. **Status:** PHASE 1 PARTIALLY COMPLETE. **As of:** 2026-11-30.

Phase 1 establishes a runnable Go API and Next.js shell, reusable security and persistence foundations, a proposed executable schema, local tests, CI configuration, and reproducible developer instructions. It does not implement agreement, invitation, approval, amendment, obligation, payment, evidence-route, or AI product workflows. Phase 2 has not started.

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
| Auth and authorization | Supabase JWT signature/issuer/audience/time/subject checks, bounded asymmetric JWKS cache and key refresh, agreement membership resolver and role helpers | JWT and authorization unit tests passed. Real sign-in and profile retrieval are not verified. |
| PostgreSQL foundation | Versioned migration runner with advisory lock/checksum ledger and an initial schema covering profiles, agreements, memberships, invites, versions, terms, approvals, obligations, submissions, evidence, payments/corrections, documents, disputes, audit, and idempotency; scoped constraints, triggers, RLS and restricted application role | Migration SQL and integration tests exist. No migration was executed against PostgreSQL; tests skip without `TEST_DATABASE_URL`. |
| Canonical content | Schema-versioned RFC 8785 JCS serialization, NFC normalization/collision detection, SHA-256 and exact-safe-integer rejection | Golden/unit fixtures pass. Domain approval workflow is deferred. |
| Audit | Transaction-aware append helper, agreement-row lock serialization, canonical hash and chain verifier | Hash/unit tests pass; database append/concurrency test is blocked without PostgreSQL. No external trusted checkpoint signer is implemented. |
| Idempotency | Actor+operation+key scope, fingerprint, 24-hour record window, replay/conflict semantics, lazy expired-key replacement, and bounded cleanup helper using `SKIP LOCKED` | Fingerprint/unit tests pass; replay/conflict/concurrency/cleanup database tests are blocked. Cleanup is callable in a maintenance transaction; no scheduler or worker exists. |
| Storage | Private Supabase object adapter, server-generated agreement object keys, membership-aware upload/download helpers, 10 MiB size/type/content checks, SHA-256 metadata and at-most-60-second signing | Unit tests with an in-memory HTTP transport pass. No live bucket/key check. A signed URL remains usable until it expires. No evidence HTTP workflow is implemented. |
| Frontend | Landing page with synthetic-data notice, registration/login, PKCE callback, session restoration/provider, protected dashboard/profile fetch, logout, responsive empty/error/unavailable states | Lint, typecheck, two Vitest files/four tests, and production build pass. No authorized real-account browser test was possible. |
| CI and tools | GitHub Actions workflow; pinned Mermaid CLI; repository secret scan | Workflow file was not run on GitHub. Mermaid source validation and rendering passed locally for all 22 diagrams. Secret scanner was corrected to inspect Git-tracked and non-ignored untracked files, then locally rerun (result recorded in evidence). |

## Database and transaction constraints

The migration declares the Foundation v1.2 logical schema, including composite agreement-scoped relationships, unique member per agreement/user and per agreement/role, unique version number, unique member approval, one active version, one open amendment, stable obligation key/instance strategy, immutable approved content and historical payment/correction rows, role/state/currency/amount checks, scoped idempotency uniqueness, and append-only audit/approval privileges. Agreement creator membership is a deferred composite foreign key so draft creation plus initial membership must commit in one transaction.

Version activation and amendment activation remain service-level transaction algorithms, not Phase 1 endpoints. The database pointer constraints are deferred until transaction commit; the eventual service must lock the agreement row, compare expected revision, bind both approvals to the same exact content hash, update the active version pointer/revision and append audit atomically. Payment guards use an obligation-scoped advisory transaction lock before checking confirmed totals. Normal payment reports are CLIENT-only; a linked correction may be requested by either member, then requires hash-bound approval from both members before re-entering `REPORTED`. Database behavior is not verified until the integration suite runs on PostgreSQL.

The backend database login must be a dedicated non-owner, non-superuser, `NOBYPASSRLS` role with inherited membership in `promiseledger_app`. It must not be the migration/owner login. Supabase browser roles receive no direct domain-table privileges. The Go application still resolves current membership and role from trusted rows; untrusted JWT/client role data is not authorization. Remote PostgreSQL URLs require `sslmode=verify-full`. Migration and runtime URLs are separate; the migration URL must preserve a session for advisory locks.

## API currently implemented

| Method | Route | Access | Result |
|---|---|---|---|
| GET | `/health/live` | Public | Minimal process liveness |
| GET | `/health/ready` | Public | Minimal DB/application readiness, 503 if DB unavailable |
| GET | `/api/v1/me` | Valid Supabase bearer token | Idempotently creates/returns only the verified subject's profile |

No agreement or payment write endpoint is implemented. Standard API errors contain code, safe message, request ID and optional field errors. CORS uses only exact configured origins and bearer authorization; it does not enable credentialed browser cookies.

## Environment and secret boundary

Templates are in `backend/.env.example` and `frontend/.env.example`; variable descriptions and setup are in `docs/13-local-development.md`. A local ignored `.env` existed in each application folder during verification. Git confirmed they are ignored and untracked; their values were not read into evidence or included in changes. The backend template separates `DATABASE_URL` (runtime), `MIGRATION_DATABASE_URL` (owner/migration-only), `SUPABASE_URL`, JWT settings, exact CORS origins, private Storage key/bucket, local Ollama configuration, and logging. Frontend public configuration is limited to Supabase URL, publishable key, and API URL. No browser BYOK or persistent credential code exists.

## Phase 0 feasibility follow-up

### Ollama

Observed on the supplied Windows 11 machine (Ryzen 5 8000 series, 16 GB RAM, NVIDIA RTX 3050 with 6 GB VRAM): Ollama CLI 0.40.19 is installed, `ollama serve` was started, and the local tags API returned an empty model list. **No inference was run.** The test is BLOCKED because no model is installed. The candidate `qwen2.5:3b` tag is listed by Ollama at 1.9 GB/Q4_K_M and should fit the stated memory as a first trial, but runtime latency, schema adherence, malformed-input handling, extraction quality and license suitability were not tested. Do not download it without approval. Setup command if approved: `ollama pull qwen2.5:3b`; verify with `ollama list` and run the synthetic extraction contract from the Phase 0 feasibility plan. Local inference does not make the Supabase-backed app offline.

Source accessed 2026-11-30: [Ollama qwen2.5:3b model page](https://ollama.com/library/qwen2.5:3b). It identifies the 3B model as Q4_K_M, 1.9 GB and under the Qwen license; review the license before distribution or commercial use.

### Supabase

The user authorized read-only development checks. On 2026-11-30, HTTPS GETs to the configured project's Auth JWKS and settings endpoints succeeded using the configured public/publishable key. The JWKS advertised ES256; Auth settings reported the email provider available. No key, URL value, account, or response secret is reproduced here. This verifies only those public Auth endpoints. No sign-in, email delivery, redirect allowlist, PostgreSQL, migration, RLS under the runtime role, pooler/TLS database connection, or private Storage call was made. The backend runtime/migration/Storage credentials and test account are not configured in the documented environment; those checks remain BLOCKED.

### Hosting and free-tier feasibility

Official provider materials checked 2026-11-30:

- [Vercel Hobby plan](https://vercel.com/docs/plans/hobby) and [Vercel Terms](https://vercel.com/legal/terms): Hobby is restricted to personal, non-commercial use. Whether this hackathon demo qualifies is not established; do not assume it does.
- [Render free services](https://render.com/docs/free): free web services spin down after 15 minutes without inbound traffic, take about a minute to wake, use ephemeral filesystems, and have monthly usage limits. Do not store persistent application data there or promise continuous availability.
- [Supabase pricing](https://supabase.com/pricing): the page currently lists Free at $0 with 500 MB database, 1 GB file storage and pause after one week inactivity (among other quotas). Limits can change and do not constitute a production suitability finding.

The Vercel/Render/Supabase topology remains a proposed deployment target. It was not deployed or end-to-end validated. Hosted app should expose synthetic demo data only and use manual AI mode until separately implemented BYOK/local mode. Render cold start and Supabase project pause affect demo availability.

### Hackathon rules

The exact one-month “Build with Codex” submission described by the project has not been identified from authoritative event materials. Search found [OpenAI Build Week 2026 official Devpost rules](https://openai.devpost.com/rules), with a July 13–21, 2026 submission period, plus other Codex events; these are not evidence that this is the same event. As of this report, the exact event's eight lifecycle stage names, judging criteria, evidence pack, public-repository/runnable-release requirements, solo eligibility, submission cutoff and eligibility remain UNVERIFIED. The earlier provisional lifecycle names/rubric remain provisional and must not be presented as official. Ask for the exact official event link before submission planning.

## Verification and blockers

Local Go unit tests, `go vet`, build, frontend lint/typecheck/tests/build, and Mermaid validation/rendering were performed. See `evidence/phase-1/command-log.md` and the corresponding verification files for exact commands/results. The Go PostgreSQL integration suite reports seven explicit skips because `TEST_DATABASE_URL` is unset. The live API process logged that it started, but loopback health HTTP requests timed out in this execution environment; handler-level health tests passed. No real browser flow was run. No Supabase database/Storage write, migration, model inference, hosted CI run, deployment or Phase 2 work occurred.

Before Phase 1 can be considered complete, run the integration suite on a disposable dedicated PostgreSQL instance, verify the migration and runtime role/RLS behavior, configure an authorized synthetic Supabase test account and redirects, perform the real browser auth/profile/session/logout flow, and verify the private bucket/signing policy with a synthetic object. Run CI on GitHub after remote publication is separately authorized. Ollama inference and exact event verification are independent outstanding Phase 0 checks.

Phase 1 therefore remains **PARTIALLY COMPLETE**, not COMPLETE. Work may continue only within Phase 1 until a separate authorization starts Phase 2.

Local branch: `feature/phase-1-foundation`. Documentation/evidence commit: `0ccf932`. Application foundation commit: `a94a32e`. Phase 0 commits were preserved; no remote push was made.
