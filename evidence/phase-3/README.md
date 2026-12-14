# Phase 3 implementation and acceptance status — 2026-12-03

**2026-12-12 hosted follow-up.** Migration `0002`, hosted agreement-level Storage and the authenticated synthetic two-party lifecycle passed their targeted cutover checks. The section below preserves the earlier status. [Current hosted verification](../hosted-integration/hosted-supabase-migration-and-e2e.md)

## Status

Phase 3 was explicitly authorized on 2026-12-03. Work packages 3A–3F are implemented in the Go API and Next.js agreement execution panel. Phase 3 is **IMPLEMENTED; NOT YET ACCEPTED FOR HACKATHON MVP**. Hosted PostgreSQL 17.12 was reported from an independent read-only query, and the local Docker/CI baseline is aligned to official `postgres:17.12-bookworm`; the local server returned `17.12 (Debian 17.12-1.pgdg12+1)`. **Mandatory local verification passed**: fresh and Phase 2 upgrade migrations, and 105 passed Go named test events, 0 failed, 3 skipped (two migration cases passed separately; the hosted read-only fixture remains intentionally disabled). New PG17 tests verify evidence/payment-history amendment preservation and rollback, and database-reconciled report privacy with synthetic private-field sentinels. The migration CLI now requires an explicit, exactly matched target. Agreement-level Supabase Storage isolation, hosted preflight/migration approval and the authenticated two-party browser lifecycle remain open mandatory MVP gates. No hosted migration, business mutation, Storage operation or deployment was performed. Phase 4 remains unauthorized. Earlier PG17 and PG18.7 results remain historical in the Docker verification report.

The detailed local results and hosted preparation are in [`docker-postgres-verification.md`](docker-postgres-verification.md) and [`hosted-migration-readiness.md`](hosted-migration-readiness.md).

The live API was started on a separate local port (18081) because another `api.exe` already owned port 8080. Read-only `/health/live` and `/health/ready` both returned HTTP 200 with configured DB connectivity. This proves only process and readiness checks; it does not prove migration 0002, Phase 3 transactions, or live Storage behavior. The existing port 8080 process was not stopped.

## Work packages

| Package | Implementation |
|---|---|
| 3A Obligations and risk | Membership-scoped obligations include terms/version, responsible party, submission/payment history and deterministic UTC overdue derivation. No AI or implicit business mutation. |
| 3B Submission/evidence/review | Provider submissions and revision history, client accept/revision decisions, role/state checks, transactional audit/idempotency, private staged uploads with fixed server-generated paths, MIME/size/content checks and 60-second membership-checked download signing. Storage isolation is not live verified. |
| 3C Payments | Client reports positive integer INR minor units against accepted obligations; provider confirms/disputes; disputed records remain immutable; exact linked corrections require both parties' hash-bound approvals; locked aggregate and DB invariants enforce currency/confirmed cap. No transfer/escrow. |
| 3D Amendments | Active baseline remains in place while proposed version awaits both hash-bound approvals. Activation is atomic and only reconciles pending obligations with no submissions/evidence/payments; removed work is superseded. Historical rows and records with activity are retained. |
| 3E Closure | New immutable member/version-bound closure votes; final transaction rechecks unmet obligations, unsettled/disputed/correction payments and open amendments before bilateral completion. |
| 3F Activity/reports | Bounded member-scoped activity with cursor paging; printable escaped HTML report with version/hash history, participants, obligations, submissions/reviews, payment/correction state, amendment/closure history and recent events. Internal audit metadata and storage object paths are omitted. |

## Reused components and routes

Reused authentication, membership/role checks, canonical hashing, audit chain, durable idempotency, database transactions and locking, existing Supabase Storage abstraction, existing agreement/version APIs, and existing frontend auth/API/layout tokens. New migration adds `closure_votes` and an optional evidence-to-obligation association. See the [API reference](../../docs/api-reference.md#execution-evidence-and-reports); see the current [execution handlers](../../backend/internal/platform/agreement_execution.go) and [execution panel](../../frontend/src/components/agreement-execution-panel.tsx).

New routes are:

- `GET /agreements/{id}/obligations`
- `POST /obligations/{id}/submissions`; `POST /submissions/{id}/review`
- `POST /obligations/{id}/evidence`; `GET /evidence/{id}/download`
- `POST /obligations/{id}/payments`; `POST /payments/{id}/confirm`
- `POST /payments/{id}/corrections`; `POST /payments/{replacement_id}/correction-approvals`
- `POST /agreements/{id}/amendments`; `POST /amendments/{id}/approve`; `POST /amendments/{id}/withdraw`
- `POST /agreements/{id}/close`
- `GET /agreements/{id}/activity`; `GET /agreements/{id}/report`

## Verification performed

- `scripts/postgres-test.ps1 -Action Test -Port 55433`: fresh install and Phase 2 upgrade migration scenarios passed on isolated official PostgreSQL 17.12; actual server version was queried. Full Go suite with explicit `TEST_DATABASE_URL`: 105 passed named test events, 0 failed, 3 skipped (two migration scenarios separately passed; the hosted read-only fixture was intentionally disabled). Earlier PG17 checkpoint and PG18.7 results are preserved as historical evidence.
- DB-backed migration checksum/replay/schema checks, synthetic Phase 2 row-preservation, submission/review, correction, synchronized payment, membership, amendment, closure and activity checks passed. Four persisted-state evidence/payment amendment variants and a representative report reconciliation/privacy case completed the remaining mandatory local matrix; see the verification report for exact assertions.
- `go test -race`: not run because Go reported `-race requires cgo`; the host has `CGO_ENABLED=0` and no C compiler.
- `cd backend; go vet ./...`: passed.
- `cd backend; go build ./...`: passed.
- `cd frontend; npm run lint`: passed.
- `cd frontend; npm run typecheck`: passed.
- `cd frontend; npm run test`: 7 test files, 12 tests passed.
- `cd frontend; npm run build`: passed on retry; Next.js generated the agreement route and static pages. The preceding attempt failed once with `EPERM` while creating `.next/server/app/register.segments/register`; no source change was made before the successful retry.
- `node scripts/check-secrets.mjs`: passed.
- `git diff --check`: passed (Git printed line-ending conversion warnings for existing Windows working-copy files; no whitespace error).
- Live read-only API readiness: HTTP 200 for liveness and readiness. No user, shared record or object mutation.
- Browser: not run. Computer-use inventory showed no connected browser tabs. Port 3000 was occupied by an unknown process, so the local Next.js server selected port 3001; an in-app browser attempt to reach `localhost:3001` timed out. Windows Chrome selection was stopped by the computer-use safety check because it could not identify the current URL confidently. The unrelated Chrome window was not navigated.
- PostgreSQL: migrations 0001 and 0002 ran only against isolated local test databases; hosted version is user-reported as 17.12. Amendment concurrent approvals/activation, proposer withdrawal, stale-parent rejection, historical submission/evidence/payment preservation and rollback, overdue risk read/non-mutation, cross-agreement evidence FK, closure restrictions/votes, correction replay, >100 event pagination, transaction rollback, submission/review and cross-operation races passed locally. Representative report reconciliation/privacy passed. Hosted Storage and authenticated browser lifecycle remain unverified.
- Supabase Storage: no Phase 3 object upload, cross-agreement authorization, or URL-expiry validation performed. A private bucket and mock/unit tests alone would not establish object isolation.
- Hosted CI, deployment, and full synthetic two-party Phase 3 lifecycle: not run.

## Security review and remaining blockers

Focused review covered membership/role checks, object-to-agreement association, server-only Storage key, fixed object path, safe report template escaping, activity metadata omission, payment locking/idempotency, amendment exact-hash approvals, closure transaction checks, and secret boundaries. No confirmed critical defect was found in source review. This review and unauthenticated-route tests do not replace direct authorization tests against real DB-backed data.

**Mandatory local verification:** passed on isolated PG17.12; the read-only hosted fixture remains disabled by design. **Mandatory hosted MVP verification:** complete the identity/ledger/role/default-grant and recoverable-backup preflight, obtain separate migration approval, then verify agreement-scoped Supabase Storage upload/download and cross-account denial plus the synthetic authenticated two-party lifecycle and browser report. **Deferred production hardening:** restricted non-owner runtime/RLS, its missing `closure_votes` grant, stronger TLS identity checks, Go race detector on a supported toolchain and full managed-platform recovery. See [`docker-postgres-verification.md`](docker-postgres-verification.md), [`hosted-migration-readiness.md`](hosted-migration-readiness.md), [`../final-verification-backlog.md`](../final-verification-backlog.md) and [`../risk-register.md`](../risk-register.md). Do not enable evidence access for an MVP release before the Storage gate passes.

## Skills and subagents

Skills used: Ponytail, security-audit (focused, not full audit), frontend-design, UI/UX Pro Max and computer-use (browser availability check only). No subagents were used. Runtime model and effort metadata were unavailable and are recorded as UNKNOWN in `../model-usage-log.md`.
