# Phase 6B.3-A-R6 release preparation

**19 December 2026 · local release candidate verified · repository CI and deployment authorization gated**

The operator accepted the [R5 local security remediation](targeted-security-execution-remediation.md) and authorized isolated release preparation, reviewed commits, the dedicated branch push, a pull request against main and repository check monitoring. Merge, production deployment and hosted retest remain separate authorizations.

## Authoritative baseline and release selection

| Item | Verified value |
|---|---|
| Original checkout | feature/phase-1-foundation at 78b14df669fb93dd18e0cb85071ea3f6df9acd7d with empty index and prior dirty/untracked work preserved |
| Previously deployed revision | 38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b |
| Expected and fetched tree | eabb3c73c377a62e50127f92bf379b1d2b7196a0 |
| Fetched origin/main | 38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b (no advancement beyond the recorded deployment) |
| Dedicated release branch | codex/r5-security-execution-remediation |
| Implementation commit | 24f6319acd0ebae17006a74cbff961af6b7cbb95 |

The six reviewed R5 source/test files match the original R5 working copies byte-for-byte before staging and were committed together:

- backend/internal/platform/agreement_execution.go and agreement_execution_invariants_postgres_test.go
- frontend/src/components/agreement-execution-panel.tsx and agreement-execution-panel.test.tsx
- frontend/src/app/agreements/[id]/page.tsx and page.test.tsx

The documentation commit incorporates only the API contract, R5 and R4 reports, R3 continuation evidence for UTC/activation and selected README, evidence index, backlog, risk, decision and model-usage updates. The original R3 checkpoint text stays intact, with later hosted observations appended. The release R4 report identifies the two existing synthetic participants as A and B. Detailed predecessor operational reports remain in the operator's original checkout. The retained R5 UTC fixes, mounted-CA Dockerfile, restricted role configuration, auth settings, manual-first AI configuration, historical migrations, deployment files, CI and dependency locks are identical to the fetched main baseline. Unrelated operator edits, private fixture data, temporary artifacts and credentials are excluded.

## Candidate verification

All source/test checks apply to the assembled release worktree. Frontend dependencies came from the locked npm cache via npm ci --offline --no-audit --no-fund. npm emitted pre-existing peer-dependency/deprecation warnings without changing the lock. Go used the module-pinned toolchain and the isolated existing PostgreSQL test fixture at 127.0.0.1:55433. The restricted login used a temporary in-memory test credential and its original verifier was restored and matched afterward. Grants stayed unchanged. No hosted database or provider calls were made.

| Command or case | Passed | Failed | Skipped | Result |
|---|---:|---:|---:|---|
| npm.cmd run test -- --reporter=dot src/components/agreement-execution-panel.test.tsx src/app/agreements | 38 | 0 | 0 | Two focused files |
| npm.cmd run test -- --reporter=dot | 57 | 0 | 0 | Ten test files |
| npm.cmd run typecheck and npm.cmd run lint | — | — | — | Exit 0 each |
| npm.cmd run build | — | — | — | Exit 0, Next.js 16.4.6; CI's non-routable HTTPS fixture values and synthetic publishable key, nine generated pages |
| go test -json -count=1 -timeout 5m ./internal/platform with four R5 focused test names | 7 | 0 | 0 | Role denial, persisted state, correction/closure concurrency, legacy guards |
| go test -json -count=1 -timeout 5m ./internal/database -run TestFreshDatabaseMigrationSequence or TestPhase2DataSurvivesPhase3Upgrade (dedicated fresh and upgrade scenario databases) | 2 | 0 | 2 | Both schema scenarios passed; opposing selectors skipped |
| go test -json -count=1 -timeout 5m ./... (isolated owner) | 221 | 0 | 7 | Full backend suite |
| go test -json -count=1 -timeout 5m ./internal/platform (restricted runtime; same selection as R5) | 42 | 0 | 0 | Execution, authentication, UTC/hash, private workspace authorization and administrative denial fixtures |
| go vet ./... and go build ./... | — | — | — | Exit 0 each |
| CI protected SQL checksum verification | 7 | 0 | 0 | All five historical migrations and both hosted bundles match |
| node scripts/check-secrets.mjs and git diff --check | — | — | — | Repository scan and working-tree whitespace passed |

Go counts include named parent and subtest events, and runs overlap. All seven skips in the full owner suite were two dedicated migration selectors exercised separately, optional PDF fixture, hosted read-only fixture, both opt-in live Ollama cases and the restricted administrative test passed separately. The first migration wrapper inadvertently interpolated a PowerShell variable incorrectly, causing the test database URL guard to reject it before a connection. Correcting the wrapper yielded successful dedicated migration checks without source changes.

Both roles' fresh post-closure corrections returned HTTP 409 and the nonmember received 404. Independent terminal-history snapshots remained unchanged, exact historical replay metadata returned, and valid Provider submission and Client revision/acceptance persisted correctly. Both legal final closure/correction race serializations were observed on the assembled candidate: closure-first rejects correction, correction-first rejects closure until bilateral correction settlement. The corrected API always completed with no outstanding correction after both votes.

The model family was GPT-6. Exact variant and reasoning effort remain unavailable. Tools were Git, PowerShell, npm, Vitest, Go, Docker PostgreSQL and authenticated GitHub repository metadata. Final publication and check outcomes can be recorded against the completed PR head after publication, without modifying the reviewed candidate to include a self-referential commit SHA.

## Production procedure after separate operator authorization

1. **Authorize merge.** Review the final draft PR head, tree, completed repository CI and all available checks. Confirm origin/main is still the verified baseline, the PR contains only the selected changes, and the operator explicitly controls production auto-deployment before marking the PR ready and merging. Render's repository blueprint declares auto-deploy off. Confirm that Vercel production auto-deployment is paused for main so the frontend cannot activate first. Do not merge while production deployment ordering is unconfirmed.
2. **Verify merged main.** Record the new merged commit SHA and its tree. Require that tree to match the reviewed release tree. Monitor the required post-merge Foundation CI and available checks for that exact SHA. Confirm no unexpected production auto-deployment started and no migration or configuration change is required.
3. **Backend first.** With production authorization, manually deploy the verified merged SHA to the existing Render Docker API. Preserve backend root, mounted CA, restricted runtime login, schema 0005, exact CORS origin, server-side Auth/Storage settings and manual-first provider capability. Confirm Render's live source matches that SHA. Request the configured HTTPS API /health/live and /health/ready, both expected HTTP 200, and verify exact-origin CORS using the production frontend origin. A signed-out GET /api/v1/me must return 401; the operator-authorized signed-in synthetic member profiles must each receive 200 from /me with their distinct expected identities. Stop on unexpected readiness, TLS, CORS, authentication or deployment identity results.
4. **Frontend second.** Only after backend verification, deploy the same verified merged SHA to the existing Vercel production project. Confirm production alias, approved HTTPS API origin and public Supabase configuration. Verify the homepage and existing authentication entry, then record both production service revision identities. A PR preview status is independent of production activation.
5. **Checkpoint A read-only.** Under explicit hosted retest authorization, use existing isolated A CLIENT and B PROVIDER sessions. Both views must agree on the preserved active synthetic agreement at revision 5 and original active hash. Read the actual obligation endpoint and verify DELIVERABLE-1 is 800000 paise, 2026-12-31T12:00:00Z, PENDING, and DELIVERABLE-2 is 1200000 paise, 2027-01-15T12:00:00Z, PENDING. Require total 2000000 paise, zero new submissions, evidence linkages and payments, and zero confirmed minor units. Client displays no Provider forms. Provider displays both eligible forms. Neither displays review controls for pending obligations. Preserve the existing agreement without amendment, repeat approvals, submission, payment, closure or wrong-role mutation tests. Record exact observable read statuses and limitations per the [R4 reconciliation procedure](execution-control-authorization-remediation.md#prepared-read-only-hosted-obligation-reconciliation).
6. **Checkpoint B.** Only after operator accepts checkpoint A and separately authorizes B, execute the agreed synthetic scope in the [existing matrix](two-party-workflow-acceptance-plan.md). Preserve the untouched second obligation until its planned amendment. Any live terminal-correction negative testing needs separately designated synthetic scope and authorization.

## Rollback boundary

Record the pre-release source/deploy IDs and approved current configuration before activation. A frontend rollback may temporarily restore the known misleading controls while the corrected backend remains authoritative. In that case keep the workflow acceptance gate closed. Do not automatically roll the backend back to 38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b because it contains the confirmed terminal-state authorization defect. Stop and obtain the operator's incident-resolution authorization for a corrected forward release or explicitly approved mitigation. No destructive fixture resets, database changes or rewriting immutable history belong to this release. The [deployment runbook](../../docs/deployment.md#phase-6-checklist-and-rollback) supplies the established operational checks.

Checkpoint A remains failed pending hosted re-verification, and B remains gated.
