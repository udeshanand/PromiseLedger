# Phase 2 execution evidence — 2026-11-30

This file preserves the initial implementation pass. Its original test snapshots and “next action” notes below are historical and describe the state before the final closure follow-up. The later [acceptance follow-up](acceptance-follow-up.md) is authoritative for current status, current verification and limitations.

**Status: COMPLETE FOR HACKATHON MVP — WITH EXPLICIT VERIFICATION LIMITATIONS.** On 2026-12-01 the developer explicitly accepted the existing live workflow evidence, real-PostgreSQL integration tests, and focused version-comparison regression test for hackathon MVP acceptance. This is an acceptance scope decision, not a claim that every original live criterion passed. Authenticated comparison of persisted versions with differing content remains deferred, not passed. The deferred items and production-hardening work are consolidated in [`../final-verification-backlog.md`](../final-verification-backlog.md). This is not production readiness. No Phase 3 work, commit, push, deployment, database reset, or new migration was performed. All intended demo data is synthetic.

## Scope and inventory

The authoritative Phase 2 row in the [historical delivery plan](../planning/delivery-plan.md) is “draft, version, diff, dual approval; concurrency tests.” The related product, workflow, data and API contracts require two authenticated parties to connect through a verified-email, expiring, single-use invitation; immutable proposed terms; hash-bound approvals; and transactional activation. Phase 3 owns submission/evidence, review, payment, risk, amendment and report. The existing 16 domain tables, constraints, audit chain, canonical hash and JWT verifier were reused. No schema change was needed.

Before editing, the working tree had uncommitted Phase 1 follow-up changes in README, config, Storage, deployment/local docs, navigation and evidence, plus untracked `.agents/`, `skills-lock.json`, `frontend/AGENTS.md`, and Phase 1 evidence/tests. Those changes were preserved. No baseline conflict required an ADR. ADR-18's owner PostgreSQL runtime bypasses RLS, so Go membership/role queries are the effective Phase 2 access boundary. The current implementation is not evidence of runtime RLS enforcement.

## Implemented

- Agreement creation with authenticated creator-selected CLIENT or PROVIDER role; one initial draft and creator membership are inserted transactionally. Membership-scoped list and detail use PostgreSQL data.
- Creator-only invite create/reissue/list/revoke. Tokens are 256-bit random; only SHA-256 digests persist. A new invite revokes the previous pending one. Redemption checks the current Supabase Auth user's `email_confirmed_at`, ID and email against the verified JWT and intended address; it locks the agreement, rejects self/duplicate/wrong-role/expired/revoked/reused attempts, and inserts the second membership atomically.
- Draft term editing with validated terms and agreement revision checks; replacement initial drafts after a proposed version; field comparison UI; proposal freezes canonical JSON/hash. Approval input binds agreement, version, schema, hash and revision. The second distinct approval creates obligations and activates the version/agreement in one transaction. Every domain mutation appends an audit event in that transaction.
- Dashboard, agreement and invitation screens use real authenticated API requests with loading, empty, error, success, responsive and labelled form states. Invitation tokens use URL fragments so Next.js HTTP paths and default request logs do not receive them.

## API and schema

Reused: `GET /health/live`, `GET /health/ready`, `GET /api/v1/me`. Added: `GET, POST /api/v1/agreements`; `GET /api/v1/agreements/{id}`; `GET, POST /api/v1/agreements/{id}/invites`; `DELETE /api/v1/agreements/{id}/invites/{invite_id}`; `POST /api/v1/invites/redeem`; `GET, POST /api/v1/agreements/{id}/versions`; `PUT /api/v1/agreements/{id}/versions/{v}`; `POST /api/v1/agreements/{id}/versions/{v}/propose`; `POST /api/v1/agreements/{id}/versions/{v}/approve`. See the [API reference](../../docs/api-reference.md#agreements-invitations-and-versions).

No migration was created or applied in this pass. The applied Phase 1 `0001_foundation.sql` already contains agreements, memberships, invitations, versions, terms, approvals, obligations, composite keys, triggers and relevant indexes. Phase 2 migration compatibility is therefore structural reuse, not a newly executed migration result. Isolated constraint/concurrency behavior is still unverified without `TEST_DATABASE_URL`.

## Commands and observed results

| Check | Actual result |
|---|---|
| `go test -count=1 -json ./...` in `backend/` | Exit 0; 47 named tests passed, 8 PostgreSQL integration cases skipped (seven existing Phase 1 cases and one new Phase 2 membership fixture), 0 failed. `TEST_DATABASE_URL` absent. |
| `go vet ./...`; `go build ./...` in `backend/` | Exit 0 each. |
| `npm run lint`; `npm run typecheck` in `frontend/` | Exit 0 after current route generation. An intermediate typecheck saw stale generated `.next` references after moving the invite route; a successful build regenerated them. |
| `npm run test` in `frontend/` | Exit 0; 5 files, 8 tests passed, 0 failed. A first draft of the dashboard mock failed because it reused a consumed Response and then returned list data for POST; the fixture was fixed and the suite rerun. |
| `npm run build` in `frontend/` | Final exit 0; 8 routes generated. An intermediate attempt while `next dev` was also writing `.next` failed with `EPERM` on a generated dashboard artifact; stopping dev and rerunning succeeded. |
| `node scripts/check-secrets.mjs`; `git diff --check` | Exit 0; secret scan passed and no whitespace errors. Git printed line-ending conversion warnings only. |
| Actual local API `GET /health/live`, `GET /health/ready`, unauthenticated `GET /api/v1/agreements` | Direct status codes 200, 200, 401 against the configured development API after starting outside the socket-restricted sandbox. |

No live authenticated Phase 2 HTTP status, PostgreSQL domain write, two-party browser action, refresh persistence, third-party denial, invitation expiry/reuse, concurrent approval, or Phase 1 signed-in regression is claimed. The signed-in browser workflow requires manual access to the two developer-controlled synthetic accounts. A disposable PostgreSQL test URL is absent. The local API readiness result proves connectivity at the time of the probe, not domain transaction behavior. No Phase 2 Storage route exists; agreement-level Storage authorization remains deferred to the relevant later phase.

## Focused security review and remaining acceptance

Reviewed object-level access, actor derivation, creator role, invite email binding and token handling, direct identifier substitution, SQL parameterization, term validation, immutable proposal, hash-bound approval, aggregate locking, audit transaction and public errors. The review found and fixed the token-in-request-path exposure by moving tokens to URL fragments. No confirmed critical/high exploit was found in the reviewed source. Live negative requests and database concurrency are still needed before that can be an acceptance claim.

At this initial implementation snapshot, write handlers had not yet been wired to replay identical `Idempotency-Key` responses. That gap was subsequently addressed and is covered by isolated real-PostgreSQL replay, concurrency and restart tests plus the live agreement/invitation creation replay recorded in the [acceptance follow-up](acceptance-follow-up.md). The seven Phase 1 PostgreSQL behavior tests also subsequently passed against disposable PostgreSQL 18. The current gate and remaining limitations are recorded in the follow-up and risk register.

## Skills and execution metadata

Used Ponytail for reuse/minimal scope; security-audit in focused guidance mode; frontend-design and UI/UX Pro Max for the existing visual language, form states and accessibility. Browser computer-use tooling inspected the local login page; no account password was entered. No subagents were used. Model/effort metadata were not exposed by this runtime and are **UNKNOWN**; no model logs are inferred.

**Historical next action:** wire idempotent response replay and complete the live workflow checks. Later evidence records the implementation, completed lifecycle checks, and verification limitations accepted under the revised MVP gate. Phase 3 remains unauthorized.
