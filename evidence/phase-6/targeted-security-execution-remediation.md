# Phase 6B.3-A-R5 targeted security and execution-control remediation

**19 December 2026 · R5 LOCAL SECURITY REMEDIATION VERIFIED — RELEASE AUTHORIZATION PENDING**

The operator authorized the narrowly scoped local backend and frontend correction following the [R4 investigation](execution-control-authorization-remediation.md). R4's original failing tests, hosted UTC regression and bilateral activation evidence are preserved. The local remediation passes the required owner-backed and restricted-runtime checks. Checkpoint A remains failed pending hosted re-verification and checkpoint B remains gated.

## Repository baseline and scope

The original checkout remains `feature/phase-1-foundation`, HEAD `78b14df669fb93dd18e0cb85071ea3f6df9acd7d`, equal to its local tracking ref. The index was empty. The operator-designated deployed SHA `38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b` is unavailable in this local Git object store. Prior [release verification](utc-deadline-release-preparation.md#subsequent-operator-merge-deployment-and-hosted-verification) establishes the deployed tree `eabb3c73c377a62e50127f92bf379b1d2b7196a0`, identical to the locally accessible release candidate `e3124f7bc417c7394841757f4796402df2e04479`. The relevant production execution and authentication source and migrations at entry matched that candidate. This is a local and prior-evidence comparison. Current hosting metadata was outside authorization.

Unstaged paths at entry were `README.md`, `backend/Dockerfile`, `backend/internal/platform/{agreement_execution.go,agreement_execution_invariants_postgres_test.go,agreement_idempotency_test.go,agreement_lifecycle.go,agreement_lifecycle_test.go}`, `docs/{api-reference,database-design,deployment}.md`, `evidence/{README,decision-log,final-verification-backlog,model-usage-log,risk-register}.md`, `evidence/planning/delivery-plan.md`, and `frontend/src/components/agreement-execution-panel.test.tsx`. The untracked `evidence/phase-6/` and `scripts/phase6-runtime-checks.sql` predated R5. These include the accepted UTC source and test changes, previous operator documents and the two R4 diagnostic regressions. The R5 diff preserves them and introduces no migrations, grant changes, architecture changes or new product capabilities. No index, branch or remote mutations occurred.

Review used Foundation v1.2, the repository operating contract, existing architecture decisions, the risk register, the R4 execution-control audit, the actual Go routes and PostgreSQL constraints, and the installed Next.js client-component guidance. The repository security-audit skill informed focused trust-boundary and transaction review. This was the specifically authorized remediation, without a comprehensive codebase audit. The model family was GPT-6. Exact variant and reasoning effort are unavailable. No runtime AI inference or hosted operation was invoked.

## Backend root cause and correction

`createCorrection` previously locked the original disputed payment, resolved the authenticated member and inserted a replacement and audit event transactionally without checking agreement state. A completed agreement retaining a historical disputed original with a confirmed replacement still satisfied the DISPUTED predicate. R4 demonstrated HTTP 201 and one new `PENDING_CORRECTION_APPROVAL` row after legitimate bilateral completion.

The corrected handler uses the existing `locked` agreement lookup inside `transactWrite` after locking the original payment. It requires `ACTIVE` before selecting the obligation currency, generating a new replacement or appending an audit event. The agreement lock is held through transaction commit. `voteClose` holds the same agreement row lock while checking unsettled records and tallying both votes. Under PostgreSQL's existing read-committed transactions, correction-first commits its new unsettled record before closure's settlement query. Closure-first commits COMPLETED before the subsequent correction eligibility check can proceed. A conflict rolls back the idempotency reservation and all transaction work. No new database privileges, schema changes or reopening transition are required.

The equivalent terminal-state checks documented in R4 have been applied to `approveCorrection` and `confirmPayment` (both CONFIRM and DISPUTE). Confirmation locks its payment and obligation before the agreement, consistent with obligation writes, then checks ACTIVE before changing the record. Existing role, currency, cap, hash, immutable-history and bilateral approval rules are retained. Amendment withdrawal now locks the agreement and requires ACTIVE for the proposer’s open amendment, matching the terminal-state boundary and the companion amendment approval route.

The three payment mutation handlers now send the JSON response returned by `transactWrite`. This preserves the original stored response on identical-key historical replays, which previously returned a nil response body when the callback was skipped. Exact replay is a retrieval of previously committed metadata scoped to authenticated actor, route/resource and fingerprint. A fresh or expired key re-enters the mutation callback and the state check. Changed input on a live key returns 409. The existing transaction rollback and metadata rules remain in force. Tests verify correction creation, both approvals and confirmation replays after completion without duplicate domain rows or changes to the audit chain. Other pre-existing execution routes use the same idempotency reservation and rollback boundary. Their response serialization was outside this targeted correction.

### Execution mutation and alternate-entry audit

| Route or action | Terminal and actor control after R5 |
|---|---|
| Work submission | Existing authenticated membership and PROVIDER role, ACTIVE and PENDING/REVISION_REQUESTED under obligation/agreement locks. Staged evidence must match the actor and same obligation. |
| Review | Existing CLIENT/different author, ACTIVE and SUBMITTED/undecided under locks. |
| Evidence upload | Existing member/PROVIDER and ACTIVE checks before private storage and again before metadata commit under agreement lock. Failed write attempts cleanup. Upload eligibility remains tied to the existing integrated submission UI. |
| Report payment | Existing CLIENT, ACTIVE, ACCEPTED and currency/remaining-cap validation under locks. |
| Confirm or dispute | Existing PROVIDER, REPORTED and cap checks plus R5 agreement lock and ACTIVE. |
| Propose correction | Existing either member and DISPUTED original/currency, now ACTIVE under the closure lock before insertion. |
| Approve correction | Existing either member, pending correction, exact hash and duplicate prevention, now ACTIVE under the same lock. |
| Create or approve amendment | Existing membership, ACTIVE and current version/revision. Approval binds exact hash and reconciles eligible terms only. |
| Withdraw amendment | Existing member/proposer and PROPOSED predicates, now ACTIVE under the agreement lock. |
| Closure | Existing member, ACTIVE, active version/revision, settlement and two unique votes. Disputed original counts as settled when a linked replacement is confirmed. |
| Alternate routes and idempotency | The registered execution POST routes delegate to these authenticated handlers. Initial version routes are restricted to initial negotiation/version state and cannot activate an amendment. No alternate execution handler bypass was identified in the scoped source review. Actor-scoped idempotency serves exact prior metadata and does not execute a second mutation. New/expired requests enter the same transactional state checks. |

The private AI workspace has its existing independent authorization contract. It does not execute agreement-domain mutations on behalf of a model. No additional material backend authorization defect outside the approved R5 scope was confirmed.

## Frontend correction and before/after behavior

| Control | R4 behavior | R5 behavior |
|---|---|---|
| Submit work/evidence | Any role or agreement state when obligation PENDING/REVISION_REQUESTED. | Resolved identity and bearer session, known PROVIDER and ACTIVE, eligible obligation state. |
| Accept/revision | CLIENT and ACTIVE, any undecided submission. | CLIENT and ACTIVE, SUBMITTED, undecided, known different author. Revision still requires a nonblank reason. |
| Payment report | CLIENT and ACCEPTED, including completed agreements and zero remaining balance. | CLIENT, ACTIVE and ACCEPTED with positive remaining amount. |
| Payment confirm/dispute | Any party value other than CLIENT and REPORTED. | Explicit PROVIDER, ACTIVE, REPORTED and amount within the existing approved-cap rule. |
| Payment correction | Role-neutral form even in completed agreements and with pending replacement. | Either known member on ACTIVE, DISPUTED original and no existing pending replacement. Pending exact-hash approval requires an active member and hash. Hash and record history remain visible. |
| Amendments | ACTIVE alone could open a proposal. Stale editor and invalid role actions could remain. Proposed active amendment also appeared as an initial-negotiation proposal. | Known active member, resolved active version and no open amendment to propose. Editor is bound to the displayed agreement revision. Approval requires current active parent, exact hash and unapproved member. Withdrawal requires the proposer and ACTIVE. The parent page reserves initial controls for the initial-negotiation state and displays amendment controls through the execution panel. |
| Closure | Required every payment to be CONFIRMED, incorrectly blocking a historical disputed record resolved by a confirmed replacement. | Eligible for both known active members with resolved active version, settled obligations, no open amendment and no unsettled payment. A linked confirmed replacement settles the disputed original. Other record states keep the vote disabled. |
| Unknown or terminal role/state | Mutation controls used a mixture of role-negative and missing state predicates. | Missing, unsupported or unresolved role/identity, unresolved loading and non-ACTIVE agreement fail closed for execution mutations. Historical obligations, reviews, evidence downloads, payments, activity, report and version information remain visible through member-authorized reads. |

Backend authority remains unchanged by frontend rendering. Per-member correction approvals and closure votes are adjudicated by the backend because the existing detail API does not expose individual correction/closure approval lists. No new API surface was needed. The UI retains the approved agreement-scoped role and parent workspace identity key.

## Actual local regression evidence

The actual HTTP-handler tests use synthetic JWT principals and the local PostgreSQL owner to independently inspect domain records. R4's negative submission and closure test cases were extended in place. A new race test exercises the final vote against a new correction from each authorized role. A separate synthetic fixture deliberately models previously inconsistent COMPLETED records to demonstrate that later approvals, CONFIRM/DISPUTE and amendment withdrawal cannot progress legacy unsettled data. This fixture is created only inside the isolated test database.

| Scenario | Actual HTTP outcome and persisted check |
|---|---|
| Shared reads and CLIENT submission | Both member detail/obligation GETs 200. CLIENT submission 403, outsider 404. PENDING, zero submissions/links/audit events/idempotency reservations, unchanged revision. |
| Legitimate submission and review | PROVIDER 201 with correct evidence link. Provider review 403. Client revision 200, Provider resubmission 201 (revision 2), Client acceptance 200. Persisted ACCEPTED with two submissions. |
| Valid correction settlement | CLIENT and PROVIDER correction proposals 201 in separate fixtures. Exact approvals 200 each then confirmation 200. Historical disputed original retained. Closure after settlement succeeds. |
| Terminal correction | Following two authentic closure votes, CLIENT and PROVIDER new correction each 409, outsider 404. Before/after JSON snapshot matched for agreement, obligations, submissions, evidence, payments, correction approvals, votes, audit events and idempotency keys. |
| Historical idempotency | Identical prior correction key 201 with the exact original metadata, both prior approvals and confirmation 200 with exact original metadata. Changed-input reuse 409. Persisted snapshot unchanged. |
| Final closure/correction race | Both legal serializations observed in owner and restricted-runtime runs. When the CLIENT correction lost, final closure returned 200 and correction returned 409. Persisted COMPLETED, two votes, no pending correction. When the PROVIDER correction won, final closure returned 409 and correction returned 201. Persisted ACTIVE, one vote and one pending correction. After exact bilateral approval and confirmation, retried final close 200 and persisted COMPLETED with no outstanding record. |
| Legacy unsettled terminal data | Both correction approvals, provider confirm/dispute and proposer withdrawal returned 409. Outsider approval/confirm returned 404. Original payment/correction/amendment states, zero new approval and idempotency rows and audit count remained unchanged. |
| Frontend | The original R4 CLIENT/PENDING failing assertion now passes. Provider eligible form, CLIENT review and reason, unavailable states, missing/unsupported role, payment eligibility, bilateral corrections, resolved-dispute closure, amendment proposal/approval/withdrawal and completed read-only controls tested. |

The wider existing PostgreSQL tests exercise outsider activity, obligations and report denials, cap concurrency, audit rollback, amendment/closure races, revision races, historical evidence association, report privacy and UTC/hash/activation. No hosted backend ACL, Storage integration or authenticated dashboard was touched for this local remediation.

## Verification commands and results

Go module-pinned version 1.26.12, frontend Next.js 16.4.6 and the existing Docker PostgreSQL 17.12 test environment were used. `SHOW server_version` returned `17.12 (Debian 17.12-1.pgdg12+1)`. The isolated service binds `127.0.0.1:55433`, and test connection validation rejects a non-loopback/non-test database. The `promiseledger_test` fixture owner and separately verified `promiseledger_runtime` test login use the same isolated database. The latter's administrative privileges and no-actor row visibility were checked by its existing test. A temporary random in-process credential was set only for the pre-existing isolated runtime login and subsequently restored to the original verifier, which was compared exactly in memory. No credential or verifier is recorded and grants were unchanged. Live-provider, hosted read-only and live Ollama inputs were cleared. The existing `scripts/postgres-test.ps1 -Action Stop -Port 55433` returned exit 0 and preserved the dedicated test volume.

| Verification | Pass | Fail | Skip | Result |
|---|---:|---:|---:|---|
| `npm.cmd run test -- --reporter=dot src/components/agreement-execution-panel.test.tsx src/app/agreements` | 38 | 0 | 0 | Two focused files passed. |
| `npm.cmd run test -- --reporter=dot` | 57 | 0 | 0 | Ten frontend test files passed. |
| `npm.cmd run typecheck`, `npm.cmd run lint` | — | — | — | Both exit 0. |
| `npm.cmd run build` | — | — | — | Exit 0. Nine static page-generation tasks completed, agreement detail remains dynamic. CI's non-routable `NEXT_PUBLIC_API_URL=https://api.example.invalid`, `NEXT_PUBLIC_SUPABASE_URL=https://auth.example.invalid`, and synthetic publishable-key value were supplied. |
| Focused actual-handler PostgreSQL tests (owner) | 7 | 0 | 0 | `go test -count=1 -timeout 3m -v ./internal/platform -run '^TestPhase3Postgres(SubmissionRoleAndEvidenceTransaction\|ClosureRestrictionsAndConcurrentVotes\|ConcurrentFinalClosureAndCorrectionCreation\|TerminalExecutionRejectsLegacyUnsettledRecords)$'`. |
| `GOFLAGS=-json`, `pwsh -NoProfile -File scripts/postgres-test.ps1 -Action Test -Port 55433` | 223 | 0 | 9 | Fresh and populated-upgrade migration scenarios and the full owner-backed `go test -count=1 -timeout 5m ./...` passed. |
| Final owner `go test -json -count=1 -timeout 5m ./...` | 221 | 0 | 7 | Independent repeat of the full suite. Two migration selector skips were exercised in the dedicated harness runs, and the same five optional/separately exercised cases were skipped. The immediately preceding focused repeat using `-json` and the four R5 test names passed all seven named events. |
| Restricted-runtime `go test -json -count=1 -timeout 5m ./internal/platform -run '^(TestAgreementIdempotencyThroughHTTPOnIsolatedPostgres\|TestAgreementMembershipOnIsolatedPostgres\|TestRestrictedRuntimeAdministrativeOperationsDenied\|TestPhase3Postgres.*\|TestPhase4APostgres.*\|TestPhase4BPrivateWorkspacePostgres\|TestPhase4CCloudAuthorizationPostgres\|TestDeadlineInputAndCanonicalHashCompatibility)$'` | 42 | 0 | 0 | Verified restricted-role execution, security, prior UTC/hash, private workspace and cloud authorization fixtures. |
| `go vet ./...`, `go build ./...` | — | — | — | Exit 0 each after approved retry using the installed Go build cache. |
| CI protected SQL SHA-256 check | 7 | 0 | 0 | All five historical migrations and both hosted bundles matched recorded hashes. |
| `git diff --check` and `gofmt` | — | — | — | Exit 0, expected existing CRLF conversion warnings from Git. |

Go counts include named top-level and subtest events. Runs overlap. Four of the nine full-harness skips were opposing migration scenario selectors exercised in their dedicated runs. Other skips were `TestPrivatePDFParsing` (optional pinned interpreter fixture), `TestUnrelatedFixtureReadOnlyAgainstMVP` (hosted query outside scope), the two opt-in live Ollama checks, and `TestRestrictedRuntimeAdministrativeOperationsDenied` (passed in the separate restricted run). The first R5 focused PostgreSQL run had one underlying test-instrumentation failure, counted in parent and subtest, because the independent snapshot queried `sequence` instead of the actual `sequence_no`. The query was corrected and subsequent owner and restricted tests passed. The early frontend run passed with duplicate mocked payment-key warnings, which were corrected before the subsequent focused and full runs. The first sandboxed Go vet attempt was denied access to the configured build cache. An approved local retry passed vet and build. No CI or live hosted result is inferred from local tests.

## Changed files

| File | Purpose |
|---|---|
| `backend/internal/platform/agreement_execution.go` | Transactional terminal-state guards, serialized with closure. Scoped payment replay response preservation. Existing UTC normalization retained. |
| `backend/internal/platform/agreement_execution_invariants_postgres_test.go` | Extend original R4 regressions, prove zero side effects and stored replay equivalence, both race serializations, legacy fixture denials and legitimate workflows. Make the concurrent request harness use function-local marshal state. |
| `frontend/src/components/agreement-execution-panel.tsx` | Explicit identity, role and execution-state predicates. Corrected payment settlement/amendment eligibility and historical read presentation. |
| `frontend/src/components/agreement-execution-panel.test.tsx` | Expand original R4 reproduction to role, state, historical reads, review, payment, amendment and closure regression coverage. |
| `frontend/src/app/agreements/[id]/page.tsx` and `page.test.tsx` | Split initial proposal controls from amendments according to existing lifecycle eligibility. Prevent unresolved role mutations and test the active-amendment entry path. |
| `docs/api-reference.md` | Clarify active payment commands, transaction and idempotency semantics and amendment withdrawal. |
| `README.md`, `evidence/{README,decision-log,final-verification-backlog,risk-register,model-usage-log}.md` and this report | Record authorization, local verification and unresolved release and hosted acceptance gates while preserving the R3/R4 evidence. |

## Release preparation, rollback and remaining limitations

The approved hosted fixture is still A-PRIMARY, `Business Website Development — Hosted Acceptance Test`, revision 5, ACTIVE, with the previously observed exact version/hash and bilateral approval. No hosted request or mutation occurred in R5. The [R4 read-only reconciliation plan](execution-control-authorization-remediation.md#prepared-read-only-hosted-obligation-reconciliation) remains available separately when the operator authorizes retesting.

| Stable key | Expected materialized amount (paise) | Original approved UTC deadline | Expected obligation state |
|---|---:|---|---|
| DELIVERABLE-1 | 800000 | `2026-12-31T12:00:00Z` | PENDING |
| DELIVERABLE-2 | 1200000 | `2027-01-15T12:00:00Z` | PENDING |
| Total | 2000000 | — | — |

1. Obtain separate operator authorization to prepare a release. Verify the exact deployed main revision/tree, select the six reviewed source/test files and relevant R5 evidence without bundling unrelated dirty-worktree edits, and retain the accepted UTC normalization and mounted-CA Dockerfile baseline. Require repository CI and deployment-boundary review. No migration or runtime permission change is required for this code-only fix. Both Render API and Vercel frontend need the corrected revision.
2. In a separately authorized operator window, record the currently verified API and frontend revisions, configuration and rollback points. Deploy the reviewed backend first so the authoritative state guard precedes the corrected UI. Confirm documented liveness/readiness, public HTTPS and exact CORS origin, then activate the reviewed frontend. Keep the existing restricted runtime, schema `0005` and manual-first provider configuration. If frontend verification fails, roll back the frontend while retaining the security-corrected API. Backend rollback to the previous deployed revision would restore the known terminal-state defect and requires an explicit operator decision. The [deployment runbook](../../docs/deployment.md#phase-6-checklist-and-rollback) governs operator activation and rollback.
3. With explicit hosted verification authorization, use the existing isolated CLIENT and PROVIDER browser profiles and only GETs on A-PRIMARY. Verify both members see the same ACTIVE revision 5 and approved hash, exactly the two original PENDING obligations, amounts and UTC dates above, zero submissions/payments and zero confirmed minor units. CLIENT shows no submit/evidence controls. PROVIDER shows both eligible submission forms. Neither has review controls for PENDING. Preserve the active fixture. If separate hosted terminal-mutation verification is required, the operator must authorize a designated isolated synthetic fixture and exact test scope. Do not exercise mutation tests against A-PRIMARY.
4. Stop on unexpected state, inaccessible member reads, inconsistent amounts/deadlines, role affordance discrepancy or failed security/service verification. A remains failed pending operator acceptance of hosted re-verification. B requires its own authorization. Hosted Storage, private-workspace and optional live provider checks remain governed by their existing gates.

The current result is local. The hosted amount reconciliation, frontend role gates on the deployed revision and hosted server-side terminal-state enforcement are still **NOT RUN**. No commits, pushes, merges, deployments, live dashboard access, private service-log inspection or hosted data modifications occurred.
