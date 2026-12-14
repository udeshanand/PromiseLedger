# Phase 2 acceptance follow-up — 2026-11-30

**Current status (2026-12-01): COMPLETE FOR HACKATHON MVP — WITH EXPLICIT VERIFICATION LIMITATIONS.** This continues the initial evidence in `README.md`; no earlier result is replaced. Under the developer-authorized final acceptance decision, existing live workflow evidence, real-PostgreSQL integration tests and the focused version-comparison regression test are sufficient for this synthetic hackathon MVP. This does not claim that every original live criterion passed. Persisted differing-content comparison and the other named verification items remain deferred, not passed; see [`../final-verification-backlog.md`](../final-verification-backlog.md). This is not a production-readiness claim. Phase 3 implementation, commits, pushes, deployments and destructive database operations remain out of scope.

## Final developer acceptance decision — 2026-12-01

The developer authorizes Phase 2 status **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT VERIFICATION LIMITATIONS**. The accepted basis is the previously recorded live two-party lifecycle and authorization evidence, real PostgreSQL integration coverage (including durable idempotency behavior), and the latest focused comparison regression. No known unresolved critical or high-severity workflow defect was identified in the reported verification. This acceptance decision is an explicit MVP scope choice; it is not a claim that all original live acceptance checks passed and it is not production readiness.

The following remain deferred for a consolidated final end-to-end verification and are not marked passed: authenticated comparison of persisted versions with differing content; live approval and invitation redemption idempotency replay; independent live database side-effect counts; direct HTTP status capture for the Client approval; and live environment connectivity restoration and verification. Preserve prior evidence and production-hardening limitations listed in the [final verification backlog](../final-verification-backlog.md).

## Final closure attempt and revised gate — 2026-11-30

### Live verification attempt

- Inspected the existing ignored backend environment configuration by variable names only; no values or credentials were printed. `TEST_DATABASE_URL` was absent, `psql` was not installed, and a TCP probe to local PostgreSQL port 5432 failed.
- Started `scripts/dev.ps1 -Target backend -Action dev`, which imports the existing `backend/.env` without displaying its values. The API log reported **“database connectivity check failed”** and the server then failed to bind port 8080 because it was already in use. Subsequent loopback liveness/readiness HTTP probes were unavailable. No authenticated PromiseLedger browser session was available in the open browser; it was on ChatGPT. No live invite-redemption or approval replay/status capture and no new SQL query were possible in this session.
- Existing evidence remains: live agreement and invite creation each returned initial/replay HTTP 201 and changed-payload HTTP 409; live invitation redemption, both-party approval, activation and refresh persistence were observed. Isolated real-PostgreSQL tests covered agreement, invitation, redemption and approval replay, concurrent requests and server restart persistence; these results are not represented as live Supabase checks.

### Changed-version comparison

- Added `frontend/src/app/agreements/[id]/page.test.tsx`, a focused component regression test supplying synthetic adjacent-version payloads. It passed **1 test** and verified changed description, acceptance criteria, amount and review days, plus added, removed and unchanged terms. The comparison implementation needed no runtime code change.
- The prior live authenticated `GET /versions` returned HTTP 200 and demonstrated that adjacent versions were persisted; those versions had identical content and the UI correctly rendered “Unchanged.” The new differing-content UI case uses test fixtures; it does not claim a newly persisted or live Supabase version pair. Verifying changed content persisted end to end remains a limitation because the configured DB/API and authenticated app session were unavailable.

### Focused checks

| Command | Result |
|---|---|
| `npx vitest run 'src/app/agreements/[id]/page.test.tsx'` (`frontend/`) | 1 test passed |
| `npm run typecheck` (`frontend/`) | Exit 0 |
| `npm run lint` (`frontend/`) | Exit 0 |
| `npm run build` (`frontend/`) | Exit 0; 8 app routes generated |
| Existing repository results | 59 backend tests passed; seven formerly deferred PostgreSQL cases passed; nine frontend tests passed. Not rerun for this documentation/test-only closure. |

### Historical MVP acceptance assessment — 2026-11-30 (superseded)

The 2026-11-30 closure assessment applied the then-current revised gate. It accepted isolated real-PostgreSQL evidence where duplicate live replay was unavailable but retained the differing persisted-version comparison as a blocker because the live pair contained identical content and the UI regression used synthetic API fixtures. That assessment recorded Phase 2 as **PARTIALLY COMPLETE** at that time. The developer's subsequent 2026-12-01 decision explicitly accepts the recorded live workflow, PostgreSQL integration tests and focused comparison regression for hackathon MVP status; the differing-content live check remains deferred, not passed. The current status is recorded at the top of this file.

No known unresolved critical/high functional or security defect was found. Production-hardening limitations remain: registration email delivery/inbox verification, strict TLS server identity, restricted DB runtime credentials, production security audit, agreement-level Storage authorization, and backend membership/role checks as the effective authorization boundary while the runtime DB role bypasses RLS. Phase 3 has not started and remains unauthorized.

## Final closure checks — 2026-11-30

This earlier status snapshot records the stricter gate before the developer's final revised MVP acceptance decision below; it is retained as history and is not the current status.

### Authenticated live idempotency

Requests were sent from the authenticated creator's actual browser session to the running Go API at `localhost:8080`; the bearer token was read in memory and was never printed or recorded. No handler was mocked and no disposable PostgreSQL database was used for these HTTP results.

| Operation | Initial | Same key and payload | Changed payload, same key | Equivalence observed |
|---|---:|---:|---:|---|
| `POST /api/v1/agreements` | 201 | 201 | 409 | Agreement ID, title, state, revision and creator role matched. JSON field order differed, so response equivalence is semantic. |
| `POST /api/v1/agreements/{id}/invites` | 201 | 201 | 409 | Invitation ID and expiry matched; derived private token matched in memory and is not recorded. |

Both changed-payload responses used the documented `conflict` code. The workflow separately redeemed an email-bound invitation, but its exact live HTTP status and same-key replay were not captured. The final Client approval succeeded in the UI, but its raw HTTP status and deliberate same-key approval replay were not captured. This leaves live replay verification incomplete for redemption and approval operations.

### Version comparison and authorization

- The authorized Client opened existing synthetic agreement `a9f415fa-6307-4d37-ab4e-73d78a56de45`; prior read-only Supabase evidence recorded active version 2 and rejected version 1. The actual authenticated `GET /api/v1/agreements/{id}/versions` returned HTTP 200 with both versions persisted. Both stored API objects contain key `delivery`, description `Deliver the synthetic demo interface`, acceptance criterion `Dashboard opens`, and amount `50000` minor units; both report hash `524799d44135d697f28edbd2beb36dec353d1573b3f8b5e0670b1dc423cdf0a8`. The live page rendered **Changes from version 1 → `delivery: Unchanged`**, which matches the returned stored content exactly.
- The authorized Client could open the comparison. The earlier authenticated unrelated-fixture request to `GET /api/v1/agreements/{id}/versions` for this protected agreement returned HTTP 404. Unauthenticated agreement reads returned HTTP 401. The unrelated fixture was not a third Supabase Auth user.

### Fresh synthetic approval lifecycle

- Created `SYNTHETIC Phase 2 Closure 20261130`, agreement `359300a6-3f01-4c4f-916f-948120ef24bc`, as the authenticated Client. The UI saved initial draft version 1 with synthetic `scope` content; proposal was correctly blocked until both parties joined.
- The intended synthetic Provider redeemed the email-bound invitation during user handoff and proposed version 1. The Client page displayed exact hash `6888a0acb49f64d5baa7d96d8b1cb8603a6ef8923b9d8288f4da377a83baffbd` and **1 of 2 approvals recorded**.
- The Client selected **Approve exact version**. The UI displayed **Approval recorded**, **Active**, revision 5, and “Both parties approved the same version.” After refresh the agreement remained **Active**, revision 5. The UI did not expose the raw approval HTTP status.
- The earlier agreement `a9f...` PostgreSQL evidence for a different synthetic flow remains intact. It is not treated as a database verification of the newly created agreement `359...`.

### Database side-effect evidence and gate

Post-replay read-only counts for business records, approvals, obligations and audit events were not captured for the new live operations. An independent read-only `SELECT 1` using the current local backend database configuration failed with PostgreSQL `fe_sendauth: no password supplied`; no credentials were printed and no write was attempted. The approved Go API remained live and returned the authenticated statuses above, but its running database credentials were unavailable to an independent SQL client. Existing Supabase evidence for the earlier successful activation is preserved and does not substitute for new side-effect counts.

**Acceptance gate: PARTIALLY COMPLETE.** Live agreement/invitation create replay, comparison, both-party approval, activation, authorization denial and refresh persistence are observed. Approval/redemption replay/status and independent post-action database side-effect verification remain unverified. No known critical/high defect was found in the tested Phase 2 workflow. The owner DB role's RLS bypass remains an explicit MVP limitation.

The following original capture preserves its earlier point-in-time record. Where the final closure checks above add observations, they supersede the earlier “not observed yet” statements without rewriting the historical DB results.

## Live two-party workflow

- The intended second synthetic account redeemed the creator's email-bound invitation in Chrome. The agreement appeared as Provider at revision 2. A second attempt with the consumed invitation displayed “Invitation is no longer valid.”
- The Provider proposed the saved version 1 draft. Chrome showed the immutable SHA-256 hash `524799d44135d697f28edbd2beb36dec353d1573b3f8b5e0670b1dc423cdf0a8` and 0 of 2 approvals. After the Provider approved that exact version, the UI showed Negotiating, revision 4, and 1 of 2 approvals. Refresh preserved this state and removed the Provider approval control.
- A read-only PostgreSQL query for synthetic agreement `a9f415fa-6307-4d37-ab4e-73d78a56de45` returned `NEGOTIATING|4|2|1|0` for state, revision, membership count, approval count and obligation count. The same query showed the runtime login has `rolbypassrls=true`; Go membership checks are the effective boundary.
- During the user handoff, the agreement advanced to active version 2. The returned in-app browser showed Provider, Active, revision 8; refresh preserved it and showed no draft edit control. Read-only PostgreSQL returned `ACTIVE|8|2|2|1` for agreement state, revision, members, distinct approvers across versions and obligations. The active version alone has exactly one CLIENT and one PROVIDER approval, both matching its stored content hash. Version 1 is REJECTED; its earlier Provider approval does not count toward version 2.
- The Client's browser approval click was not observed by the agent because it occurred during handoff. Subsequently, the Provider session signed out and the protected agreement route redirected to `/login`. The first synthetic account signed in again; the dashboard identified its distinct profile and listed the synthetic agreement as `Active · Client`. Its detail page showed `Your role: client · Revision 8 Active`. Browser reload restored the signed-in Client session and the same active agreement. Earlier Provider reload preserved the active state. This verifies account-specific visibility and persistence after logout/login and refresh for both parties; it does not retroactively make the Client approval click an observed browser action.

## Direct HTTP and authorization

- Against the running local Go API with the approved Supabase MVP connection: `GET /health/live` and `/health/ready` returned HTTP 200. Without a bearer token, `GET /api/v1/agreements`, `GET /api/v1/agreements/{id}`, and `GET /api/v1/agreements/{id}/versions` returned HTTP 401.
- `go test ./internal/platform -run TestUnrelatedFixtureReadOnlyAgainstMVP -count=1 -v` used a fixture-only signed, unrelated UUID with the actual Go HTTP handler and a read-only live database path. Direct agreement detail and version list requests both returned HTTP 404. This is a controlled authenticated fixture, not a third Supabase Auth user. It made no database writes.
- The isolated real-handler HTTP regression test captured duplicate redemption HTTP 409, actor-supplied identity HTTP 422, unrelated approval HTTP 404, and approved-term edit HTTP 409. The Chrome duplicate attempt was observed through the UI; its live Supabase-backed HTTP status was not captured.

## Idempotency change

- All Phase 2 write routes now require `Idempotency-Key` and use the existing 24-hour PostgreSQL `idempotency_keys` infrastructure. Reservation, domain work, audit event, and sanitized response metadata commit atomically. Keys are scoped to verified actor and normalized operation/resource. Same-key, same-input replay returns the stored response; different input maps to HTTP 409. The frontend generates a key for each write and can supply a stable key for a deliberate retry.
- Invitation links use a 256-bit HMAC token derived from a server-only 32-byte secret and the actor/agreement/key. This permits replay of the original token without storing it; only its SHA-256 digest remains in `invitations`, and the idempotency row stores ID/expiry without token. The ignored local `backend/.env` was configured with a random secret. Deployments must configure the same stable secret across restarts.
- A direct `httptest` HTTP server using the production Go handlers and a disposable PostgreSQL database verified initial/replay HTTP 201, changed-input HTTP 409, actor and operation scoping, concurrent identical HTTP 201 responses with one agreement/audit event, and replay after constructing a new server instance. Invitation replay returned the same token while its database metadata contained no raw token. Redemption and approval replay also returned HTTP 200 without duplicate side effects. These are **automated integration results**, not a Supabase-backed live-browser replay result.

## Automated and environment results

| Check | Observed result |
|---|---|
| `go test ./... -count=1 -timeout 2m -json` with disposable local `TEST_DATABASE_URL` | 59 named backend tests passed; 1 skipped (the separate opt-in read-only MVP fixture), 0 failed. The seven existing PostgreSQL cases and new Phase 2 cases executed. |
| `go test ./internal/platform -run TestUnrelatedFixtureReadOnlyAgainstMVP -count=1 -v` with fixture env | 1 passed; two direct HTTP 404 responses. |
| `npm test` | 5 files, 9 tests passed, 0 failed. |
| `npm run lint`; `npm run typecheck`; `npm run build` | Each exited 0; build generated 8 routes. |
| Local PostgreSQL 18 | Created a disposable cluster under the Windows temp directory, bound to `127.0.0.1:55432`, and ran integration tests in its dedicated database. The installed shared local service password was unavailable, so it was not used. No destructive test targeted Supabase. |

The first isolated full-suite run exposed an audit hash mismatch: Go hashed nanosecond timestamps while PostgreSQL preserved microseconds. `audit.Append` now truncates to microseconds before hashing. The prior idempotency integration assertion also compared JSONB text byte-for-byte and left its transaction open on failure; it now compares parsed JSON and rolls back on mismatch. Focused reruns and the full suite passed after both fixes.

The remaining explicit production limitations are registration email delivery and inbox verification, strict TLS server identity verification, restricted database runtime credentials, production security audit, and agreement-level Storage authorization. Backend membership/role authorization remains the effective boundary while the runtime database role bypasses RLS. The seven isolated PostgreSQL cases executed and passed in the disposable local cluster; that does not verify restricted-role behavior against Supabase. The focused review found no confirmed new cross-account leak in tested paths. No secret, JWT, password, connection string, or invitation token is recorded here.
