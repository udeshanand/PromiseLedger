# Phase 6B.3-R8 amendment lifecycle read-contract remediation

**21 December 2026 · R8 IMPLEMENTED — LOCAL REMEDIATION VERIFIED — COMMIT AUTHORIZATION PENDING**

The developer authorized targeted local remediation of [RSK-33 and the failed hosted Checkpoint C](two-party-workflow-checkpoint-c-d-terminal.md). The starting checkout was `feature/phase-1-foundation`, HEAD `78b14df669fb93dd18e0cb85071ea3f6df9acd7d`, with existing uncommitted Phase 6 files. The local `origin/main` and approved production SHA were `6a3198bb9176e8e1a6bd27d5816e9987b664389a`, tree `57ed82f730a486fc19b51ba7f6446fb1419e6cbe`. No Git ref was changed. Comparing affected source files against the approved release isolates the R8 hunks; prior dirty-worktree changes and historical evidence were retained.

No hosted request was made. The last observed A-PRIMARY state remains ACTIVE revision 10, V1 INITIAL ACTIVE, V2 AMENDMENT PROPOSED, one proposal event, DELIVERABLE-1 accepted with 800000 paise confirmed, DELIVERABLE-2 pending with 1200000 paise outstanding, effective deadline `2027-01-15T12:00:00Z`, proposed deadline `2027-01-22T12:00:00Z`, and zero closure votes.

## Root cause and affected consumers

`readVersions` in `backend/internal/platform/agreement_lifecycle.go` selected rows by agreement and `change_type='INITIAL'`. Its sole caller is `listVersions`, the membership-authorized `GET /agreements/{id}/versions` handler. No negotiation mutation invokes this helper. The independent report query reads both version types, explaining why the hosted report contained V2 but the detail page did not.

The Next.js agreement page and `ExecutionPanel` both use this member endpoint. The panel resolves the active version by `active_version_id` and state, an open amendment by version state, and enables proposal when no open amendment is resolved. Before remediation, active V1 and invisible V2 produced a second-proposal button, no approval control, and no comparison. The existing proposed-term list also provided only summary change labels. The initial-negotiation create, edit, propose and approval handlers independently filter `INITIAL` and enforce state/revision/active-version predicates. Amendment creation, approval and withdrawal maintain their existing transaction and authorization boundaries, and `reconcileAmendment` preserves historical obligations and updates only eligible pending ones.

## Before remediation — observed failure

The new `TestPhase3PostgresAmendmentMemberReadLifecycle` uses an isolated PostgreSQL fixture with actual Go HTTP handlers. It creates the initial agreement through HTTP, seeds only the second synthetic membership/negotiating state, then edits, proposes and bilaterally approves two exact UTC terms through HTTP. It stages synthetic evidence metadata in the local test database, submits, accepts and reports/confirms 800000 paise through the production handlers. The provider proposes a seven-day extension to the pending 1200000-paise obligation.

- The first attempt failed at test setup because the fixture's draft-edit idempotency key was under eight characters. The fixture key prefix was corrected without production source changes.
- The second pre-fix run established the intended failure: successful amendment HTTP 201, both printable reports HTTP 200 with V2 PROPOSED and its independently recomputed SHA-256, both member versions GETs HTTP 200 containing exactly one version instead of two. The regression failed at the member-read assertion before any approval attempt. This reproduced the accepted hosted defect in the actual HTTP path.
- Two focused frontend pre-fix cases failed for CLIENT and PROVIDER because even a supplied proposed version displayed `Deadline changed` without exact existing or proposed deadlines or the full review terms. The prior hosted UI had also displayed a redundant proposal control when the backend omitted V2. The focused frontend regression establishes the required exact review behavior; the Go test establishes the missing real response.

## Source changes and authorization impact

| File | R8 change |
|---|---|
| `backend/internal/platform/agreement_lifecycle.go` | Include both version types in the existing member read, ordered by `version_no`; add `change_type` to the existing version-view JSON alongside identity, parent, state, author, exact terms, immutable hash, schema version and approving member IDs. |
| `backend/internal/platform/agreement_execution.go` | Check for an open amendment after acquiring the existing agreement lock and checking revision. Return explicit HTTP 409 for a fresh duplicate proposal. The existing partial unique index remains the database invariant. |
| `frontend/src/lib/promiseledger-api.ts` | Add the typed `INITIAL`/`AMENDMENT` discriminator to the wire representation. |
| `frontend/src/components/agreement-execution-panel.tsx` | Resolve open amendment from its explicit type and open state, keep exact-version/hash approval and proposer-only withdrawal, show current/proposed persisted terms including description, acceptance criteria, exact UTC deadline, amount and review/payment day values, and make historical/active version terms and hashes available in version history. Propagate refreshed agreement state and revision to the parent. |
| `frontend/src/app/agreements/[id]/page.tsx` | Confine initial negotiation selectors to `INITIAL`; keep amendment review in execution, and synchronize the parent header from refreshed execution data. |
| `backend/internal/platform/agreement_amendment_read_postgres_test.go` | Actual HTTP regression with independent persisted-state snapshot, exact identities, actors, original and extension terms, approval/hash validation, historical terms and settled execution, duplicate and unauthorized denials, multiple successive amendment histories. |
| `frontend/src/components/agreement-execution-panel.test.tsx` | Both roles' persisted proposal comparison, exact approval request, withdrawal eligibility, single approval, activated version, withdrawn and superseded amendment eligibility and refresh/remount assertions. |
| `frontend/src/app/agreements/[id]/page.test.tsx`, `frontend/src/components/ai-extraction-panel.test.tsx` | Update synthetic version fixtures for the discriminator and scope comparison assertions to their labeled region while retaining all original value assertions. |
| `docs/api-reference.md` | Document the expanded member read contract. |

The member check and actor-scoped transaction remain unchanged. No other agreement is queried or disclosed. Existing initial-route `INITIAL` predicates, exact-version approval, immutable approval FK and canonical hashes, audit transaction, idempotency scope, row locks, reconciliation rules and closure constraints remain in force. The duplicate check is inside the existing agreement lock; invalid requests roll back without persisting idempotency keys. The change type is additive for existing API consumers, and the production backend can precede the frontend during a separately approved release. No migration, dependency, schema, SQL grants, provider modes or deployment configuration change is required.

## Local acceptance results

| Assertion | Result |
|---|---|
| Initial-only agreement remains functional | PASS: actual HTTP initial draft, proposal and both approvals; full frontend including AI/manual initial editing. |
| Both members read V1/V2 including exact persisted terms, parent, type, state, immutable hash, author and applicable approval IDs | PASS: both GET 200, responses deeply equal, V2 hash recomputed from original requested terms and exact UTC instants. |
| Unrelated member denies access | PASS: version GET 404; unrelated approval 404. |
| Duplicate proposal and wrong/stale approvals | PASS: duplicate 409, stale revision 409, wrong hash 409, initial version through amendment endpoint 404, initial reapproval 409. Independent before/after JSON snapshots match for agreement, versions, terms, approvals, obligations, submissions, evidence, payments, audit events and idempotency reservations. |
| Unilateral and bilateral approval | PASS: exact first approval HTTP 200 leaves V1 active and V2 PROPOSED with client's vote. Second HTTP 200 activates V2, V1 SUPERSEDED, both distinct approval IDs. Fresh duplicate approval 409 with unchanged snapshot. |
| Preservation of first accepted obligation and payment; eligible pending term updated | PASS: first obligation retains original V1 term, evidence/submission link and 800000-paise confirmed record; second retains its identity and 1200000 paise and receives exact new UTC deadline, with exactly two obligations and one proposal/two approval events at V2 activation. Original V1 hash, terms and approval IDs retained. |
| Historical amendment versions and open eligibility | PASS: V3 withdrawal by proposer 200, counterparty 403; later V4 proposal and approval succeed. Both member reads agree in order on V1/V2 SUPERSEDED, V3 WITHDRAWN and V4 ACTIVE with parent V2 and the prior immutable V2 hash/terms. Frontend recognizes superseded and withdrawn amendments as historical and permits the next valid proposal. |
| Concurrent approval and competing execution transitions | PASS: existing concurrent same-revision amendment approval, stale parent, amendment/closure, correction/closure, payment and review concurrency tests in owner/restricted suites. |
| Frontend exact proposed review and execution controls | PASS: both role-specific cases render exact dates, unchanged criteria and specific hash/ID approval, hide duplicate proposal and previously approved actor action, restrict withdrawal to proposer, use amended active terms after reload, and retain historical versions. Prior R5 role and terminal-state cases pass. |

## Verification commands and outcomes

The existing dedicated Docker PostgreSQL 17.12 test environment (`127.0.0.1:55433`, `promiseledger_test`) was restored. The initial Docker engine/start was unavailable in the sandbox; authorized Docker startup and test-container startup succeeded. The Go module selects Go 1.26.12, frontend Next.js 16.4.6, Node 22.18.0. Test connection variables were limited to the existing loopback harness and optional live checks stayed disabled.

| Command / scope | Pass | Fail | Skip | Result |
|---|---:|---:|---:|---|
| `go test -count=1 -timeout 3m -v ./internal/platform -run '^TestPhase3PostgresAmendmentMemberReadLifecycle$'` pre-fix | 0 | 1 | 0 | Intended failure after successful proposal and reports. Earlier fixture-key failure separately noted. |
| `npm.cmd run test -- --reporter=dot src/components/agreement-execution-panel.test.tsx -t 'shows exact persisted amendment terms'` pre-fix | 0 | 2 | 36 | Intended exact-date review failures for both roles; focused selector skipped unrelated cases. |
| Same actual-handler focused R8 run post-fix, including final expanded history assertions | 1 | 0 | 0 | PASS, owner PostgreSQL. |
| Focused `TestPhase3Postgres(AmendmentMemberReadLifecycle\|AmendmentActivationAndHistoryGuard\|StaleAmendmentParentRejected\|AmendmentPreservesEvidenceAndPaymentHistory\|ConcurrentAmendmentAndClosureAreAtomic\|SubmissionRoleAndEvidenceTransaction\|ClosureRestrictionsAndConcurrentVotes\|ConcurrentFinalClosureAndCorrectionCreation\|TerminalExecutionRejectsLegacyUnsettledRecords)` | 16 | 0 | 0 | Nine top-level and seven nested test events passed. |
| Existing `scripts/postgres-test.ps1 -Action Test -Port 55433` | — | — | — | Exit 0; migration and full-harness count extraction returned no named events, so counts below come from independent Go run. |
| `go test -json -count=1 -timeout 5m ./...` | 222 | 0 | 7 | Full owner-backed suite passed twice; includes lifecycle, authorization, all R5 and amendment tests. Subsequent added historical assertions passed in owner-focused and full restricted runs. |
| `go test -json -count=1 -timeout 5m ./internal/platform -run '^(TestAgreementIdempotencyThroughHTTPOnIsolatedPostgres\|TestAgreementMembershipOnIsolatedPostgres\|TestRestrictedRuntimeAdministrativeOperationsDenied\|TestPhase3Postgres.*\|TestPhase4APostgres.*\|TestPhase4BPrivateWorkspacePostgres\|TestPhase4CCloudAuthorizationPostgres\|TestDeadlineInputAndCanonicalHashCompatibility)$'` | 43 | 0 | 0 | Restricted runtime, independently repeated after final history assertions. Local existing role's temporary random login password was restored to the original verifier and compared exactly in memory, with grants preserved. |
| `npm.cmd run test -- --reporter=dot` | 59 | 0 | 0 | Ten frontend files passed after correction of synthetic fixtures and region-scoped assertions. |
| `npm.cmd run typecheck`, `npm.cmd run lint` | — | — | — | Exit 0 each. |
| `npm.cmd run build` with CI's synthetic non-routable HTTPS API/Auth origins and `sb_publishable_ci_fixture` | — | — | — | Exit 0, nine static generation tasks completed and agreement detail dynamic. Initial attempt used an invalid synthetic key prefix and failed config validation. |
| `gofmt`, `git diff --check` | — | — | — | Formatting applied to R8 Go files, whitespace check successful with existing CRLF conversion warnings. |

The owner Go counts include named parent/subtest events and overlap across repeated runs. Seven skips were `TestFreshDatabaseMigrationSequence`, `TestPhase2DataSurvivesPhase3Upgrade` (dedicated harness selectors), `TestPrivatePDFParsing` (optional pinned interpreter), `TestUnrelatedFixtureReadOnlyAgainstMVP` (hosted outside scope), `TestPhase4ALiveOllamaCheckpoint`, `TestPhase4BPrivateWorkspaceLiveOllama`, and `TestRestrictedRuntimeAdministrativeOperationsDenied` (passed separately). Earlier frontend full run failed four AI-panel tests because their synthetic API fixture lacked the new `change_type`; adding the field restored the existing assertions. An intermittent initial comparison test then matched duplicate historical-term labels after the version history loaded; assertions were scoped to the comparison region without dropping any value checks. No production browser or Storage observations were made in R8. No model inference was invoked.

`scripts/postgres-test.ps1 -Action Stop -Port 55433` exited 0 and preserved the dedicated local named volume after restricted runtime verification.

## Release grouping, remaining risk and continuation

The R8 source and regression hunks should be considered relative to the approved release tree, not the older dirty HEAD. Proposed separate commits are (1) the member versions read and duplicate-proposal guard, Go actual-handler regression, frontend types and lifecycle UI plus relevant fixtures and API contract, kept together as the regression-tested compatibility change, and (2) this remediation report, evidence index, backlog, risk register, model usage log, acceptance plan and README. Do not bundle the historical R3/R5 source copies, Dockerfile, unrelated docs, scripts or evidence already present in the working tree. No commit or branch was created.

The scoped `git diff --stat 6a3198bb -- <affected tracked source, test and API reference paths>` reports nine tracked files, 109 insertions and 31 deletions. The new untracked actual-handler regression is 208 lines and is additional to those counts. Evidence and README status edits are listed separately above because their historical changes predate R8.

RSK-33 remains open for independent hosted verification. The local evidence uses signed synthetic principals and PostgreSQL, with synthetic Storage metadata, and component rendering tests. Actual hosted Storage, deployed frontend/report behavior and existing V2 identity must be verified after separately authorized deployment. Existing recovery, private workspace, live provider and terminal-state hosted gaps remain tracked. No architecture or durable operating-contract changes were needed.

After separate release/deployment authorization, verify the corrected exact commit/tree and both service release identities. Deploy backend before frontend. Perform approved public preflight and restore only the existing member profiles. Read A-PRIMARY revision 10 without writes and reconcile both member version responses, V1 effective terms, V2's exact persisted terms and canonical hash, parent/state and history. If any mismatch is found, stop. Resume C from the existing V2 review and exact approval, checking the one-of-two and two-of-two activation, permitted/negative requests and preserved reports. Never create another hosted amendment proposal. Complete separately authorized matrix 13 while the fixture is active, then obtain the required authorization for closure and terminal-state tests. Do not close A-PRIMARY prematurely.

Model family GPT-6, exact variant and reasoning effort unavailable. Git, PowerShell, Go, Docker PostgreSQL, TypeScript, Vitest and Next.js were used with focused security-audit guidance for authorization review. No source commit, push, merge, deployment, configuration change, admin access or hosted mutation occurred.
