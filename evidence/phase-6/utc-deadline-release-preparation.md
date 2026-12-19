# Phase 6B.3-A-R2 UTC remediation release preparation

**17 December 2026 · operator-approved release preparation · production deployment gated**

The operator accepted the [R1 local remediation](utc-deadline-remediation.md) and authorized the reviewed source and evidence release branch, local commits and pull request against `main`. The [checkpoint A hosted failure](two-party-workflow-checkpoint-a.md) remains open. Merge, production deployment, database administration, fixture modification and checkpoint B require separate authorization.

## Baseline and selection

- Original checkout `feature/phase-1-foundation`, HEAD `78b14df669fb93dd18e0cb85071ea3f6df9acd7d`, equal to its live remote branch. Local `main` at `46bd94e` was 14 commits behind its tracking branch. Existing `codex/render-secret-file-access` at `fea715f` matched its local tracking reference in its own linked worktree. The current remote `main` was independently confirmed by `git ls-remote` as `acb297e5ad158173dd5035941aac3d8f18895b7a`, the previously approved hosted revision. The new release branch name was absent from the remote.
- Original index was empty. The working tree had the following modified, unstaged files. None of the existing edits were reset, stashed or discarded.

| Modified file | Release disposition |
|---|---|
| `README.md` | Existing operator documentation retained locally. |
| `backend/Dockerfile` | Original working copy matches the hosted `main` Dockerfile. The release inherits the main-branch CA mount fix. |
| `backend/internal/platform/agreement_lifecycle.go` | Reviewed source correction. |
| `backend/internal/platform/agreement_execution.go` | Reviewed deadline-read normalization. |
| `backend/internal/platform/agreement_lifecycle_test.go` | Reviewed input and hash regression. |
| `backend/internal/platform/agreement_idempotency_test.go` | Reviewed lifecycle and PostgreSQL regression. |
| `docs/api-reference.md` | Reviewed deadline API contract. |
| `docs/database-design.md` | Reviewed deadline persistence and canonicalization contract. |
| `docs/deployment.md` | Pre-existing operator changes retained locally. |
| `evidence/README.md` | Release uses a focused Phase 6B.3 index addition against main. The original changes are retained locally. |
| `evidence/decision-log.md` | Existing operator changes retained locally. |
| `evidence/final-verification-backlog.md` | Existing operator changes retained locally. |
| `evidence/model-usage-log.md` | Existing operator changes retained locally. |
| `evidence/planning/delivery-plan.md` | Existing operator changes retained locally. |
| `evidence/risk-register.md` | Existing operator changes retained locally. |

| Untracked path at entry | Release disposition |
|---|---|
| `evidence/phase-6/controlled-database-cutover.md` | Existing operator evidence retained locally. |
| `evidence/phase-6/hosted-integration-acceptance.md` | Existing operator evidence retained locally. |
| `evidence/phase-6/live-authentication-acceptance.md` | Existing operator evidence retained locally. |
| `evidence/phase-6/production-safety-preparation.md` | Existing operator evidence retained locally. |
| `evidence/phase-6/render-live-backend-acceptance.md` | Existing operator evidence retained locally. |
| `evidence/phase-6/render-secret-file-compatibility.md` | Already tracked by the approved main baseline. Original local copy retained. |
| `evidence/phase-6/two-party-workflow-acceptance-plan.md` | Included in the release evidence. References to excluded local predecessor records are named in prose. |
| `evidence/phase-6/two-party-workflow-checkpoint-a.md` | Included in the release evidence with the two synthetic actor aliases. |
| `evidence/phase-6/utc-deadline-remediation.md` | Included in the release evidence. |
| `scripts/phase6-runtime-checks.sql` | Existing operator script retained locally. |

The release uses the isolated linked worktree `codex/utc-deadline-remediation` based on the exact approved main revision. All four Go source/test files were copied byte-for-byte from the locally verified working tree into this worktree and the staged file list was reviewed. The first commit, `6d576c7eba2c491b55e1e2aff173266bc886e5e4`, contains exactly those four files. The second commit adds the two deadline-contract documents, hosted matrix and failed checkpoint, R1 remediation evidence, this R2 report and a focused evidence-index entry. Historical operator work remains in the original checkout. The full release head SHA and actual GitHub checks are recorded after publication in the operator's release results because a commit cannot include its own SHA.

## Source review and compatibility

The Go diff was reviewed in full. `agreement_lifecycle.go` validates the numeric zero UTC offset and normalizes accepted submitted deadlines and persisted term scans using `Time.UTC()`. Existing optional/null and invalid-input behavior is preserved except for correctly accepting equivalent numeric zero offsets. This retains the original deadline instant and the existing PostgreSQL microsecond precision. `agreement_execution.go` applies the same nil-safe UTC conversion immediately after scanning obligation and printable report deadlines. A server process using a local location can otherwise return an offset timestamp or display the wrong UTC calendar day. These two lines affect read representation and the existing risk calculation receives the same instant. They perform no data mutation.

The two existing test files add the external input and schema-1 golden hash compatibility cases, then extend the actual PostgreSQL HTTP lifecycle with two non-null UTC terms, multiple database session timezones, legitimate invalid-proposal rollback, the canonical hash, bilateral approval, duplicate replay, pending obligation count and the preserved amounts and deadlines. Authorization and state-transition code, the hash algorithm and canonical schema version are unchanged. Stored historical versions and hashes are untouched. No migration, frontend source, workflow, deployment configuration or unrelated source change is part of the release.

All seven protected SQL SHA-256 checksums matched the values declared in the existing CI workflow, including migrations `0001`–`0005` and both hosted migration bundles. The original remediation source and staged release tree matched. `gofmt -l` on the four reviewed files produced no output, and `git diff --check` passed.

## Verification reconciliation

The operator accepted the following R1 results. Counts are named test/subtest events and overlapping runs are reported separately.

| Verification | Pass | Fail | Skip |
|---|---:|---:|---:|
| Pre-fix isolated regression | 0 | 1 (expected HTTP 422) | 0 |
| Corrected focused regression | 13 | 0 | 0 |
| Go no-database suite | 185 | 0 | 37 |
| Full PostgreSQL harness (fresh, upgrade and isolated full suite) | 217 | 0 | 9 |
| Restricted-runtime regression | 35 | 0 | 0 |

R1 `go vet ./...`, `go build ./...` and `git diff --check` passed. The 37 no-database skips included database-dependent lifecycle, migrations, authorization and idempotency tests; the DB-enabled harness exercised those applicable cases. Four of the nine full-harness skips were opposing fresh/upgrade scenario selector events; the corresponding tests passed in their dedicated runs. The remaining five were optional PDF parser (pinned interpreter unavailable), hosted read-only fixture (outside authorization), two opt-in live Ollama tests (outside scope), and the restricted-runtime administrative check, subsequently executed in the separate 35-pass run. Required UTC, canonicalization, activation, deadline precision, rollback, replay and restricted-runtime tests all ran and passed in the appropriate R1 suites. No duplicate aggregation is used.

Additional R2 verification in the clean release checkout ran `go test -count=1 -v ./internal/platform -run '^Test(DeadlineInputAndCanonicalHashCompatibility\|Phase2InputValidationAndCanonicalHash)$'` and `go test -count=1 -v ./internal/canonical`. The initial sandboxed invocation encountered an access-denied Go build cache. The approved retry passed 13 named platform tests/subtests and 3 canonical tests, with no failure or skip. Exact tested R1 source was transferred; there is no requirement to repeat hosted activity to prepare this pull request. The CI workflow will independently run the PostgreSQL, protected SQL, Go, frontend, diagram and repository secret checks on the resulting pull request.

## Automatic deployment boundary

The reviewed `render.yaml` declares `promiseledger-api`, Docker runtime, Free plan, `backend` root and `./Dockerfile`, with `autoDeployTrigger: "off"` and `/health/ready`. Operator-local Render acceptance records report the deployed service tracking `main`, auto-deploy off, Singapore, port 10000, and the approved `acb297e5ad158173dd5035941aac3d8f18895b7a` source. Vercel's operator-confirmed production branch was `main`, with root `frontend`, Next.js and Node 22.x. The committed frontend configuration declares only framework and build/install commands. The GitHub workflow triggers CI on pull requests and pushes to `main` and contains no production deployment action.

Publication uses the dedicated non-production branch and a draft PR against `main`. Based on the repository configuration and recorded operator-confirmed branch settings, this branch publication does not target either production service. A provider integration may run preview or review checks on the branch. Current hosting dashboard settings were not accessed under this authorization. Merge is a production-risk boundary because Vercel tracks `main` and may automatically build a production deployment. Explicit operator approval and confirmation of the current production integration settings are required before merge. No manual hosting deployment is part of R2.

## Deployment and rollback procedure for the later authorized window

1. Review the final PR head SHA and all CI checks, confirm `main` has not changed unexpectedly, and confirm the operator's intended Vercel production-branch behavior before authorizing merge. The reviewed correction commit is `6d576c7eba2c491b55e1e2aff173266bc886e5e4`. The final PR head, recorded in the separate publication result, identifies the complete review candidate. After an authorized merge, record the exact new `main` SHA and compare its tree with the reviewed PR head. The ultimate deployment SHA depends on the merge method and cannot be known before merge. Use that verified `main` commit as the Render release target. Confirm repository-side and live deployment settings still match the approved boundary before triggering a deployment.
2. In the existing Render service `promiseledger-api`, confirm branch `main`, Free Docker service, Singapore, `backend` root, repository Dockerfile, port 10000, auto-deploy off and `/health/ready` health check. Preserve the existing restricted database login, TLS CA mount, exact CORS origin, invitation secret, Auth and Storage configuration and manual-first provider capability. The release requires no database migration or environment-variable change. The frontend application is unchanged and the UTC response contract is compatible with the existing Vercel UI at the approved release.
3. Record the current rollback source and live deploy ID. Prior approved rollback SHA is `acb297e5ad158173dd5035941aac3d8f18895b7a`. After separate deployment authorization, use Render's manual deploy of the verified merged commit. Verify the recorded deployed source SHA, successful startup, HTTP 200 `/health/live` and HTTP 200 `/health/ready`. Confirm public HTTPS origins and the demo notice within the authorized acceptance window. A readiness failure (503), startup/role/TLS error, incorrect source or production origin, unexpected state, unauthorized disclosure or persistent proposal failure triggers a stop and operator rollback decision.
4. After separate hosted retest authorization, use the same two synthetic profiles and preserved A-PRIMARY fixture. Verify the expected `NEGOTIATING` revision 2, V1 `DRAFT`, original two UTC deadlines and agreed amounts. Propose the existing persisted version through the normal UI, verify both views have the same immutable content hash, approve once with CLIENT, confirm no activation or obligations, then approve the same version/hash with PROVIDER. Verify exactly two `PENDING` obligations at 800000 and 1200000 paise and the original deadlines, both parties' views and safe replay outcomes. Stop immediately on any mismatch or authorization failure. The [checkpoint A report](two-party-workflow-checkpoint-a.md) remains failed until the hosted retest is complete and separately accepted.
5. If rollback is required, pause writes. Restore the prior compatible Render source SHA `acb297e5ad158173dd5035941aac3d8f18895b7a` using the existing retained deploy or approved manual deployment of that commit. Keep the same `0005` schema and runtime configuration. Recheck source identity and both health endpoints. Any immutable proposal, approval, obligation or activation already written by a corrected release must retain its exact content, hashes and audit history. Record fixture state before resuming. The old release retains the dated-draft defect, so a rollback can restore service while the agreement workflow remains gated. No destructive reset, historical rewrite or hosted SQL is part of this rollback procedure.

The release preparation uses Git, PowerShell, Go and authenticated GitHub repository operations. Model family GPT-6, exact variant and reasoning effort unavailable. The hosting administration sessions, hosted agreement and production configuration were outside this window. The operator must separately approve merge and production deployment, then decide whether to accept the hosted checkpoint A retest before authorizing B.

## Operator-local publication and check results

**UTC RELEASE BLOCKED — SPECIFIC RELEASE ISSUE (failed Vercel provider status)**

On 17 December 2026, the two reviewed commits were published as `codex/utc-deadline-remediation`, and [draft pull request #4](https://github.com/udeshanand/PromiseLedger/pull/4) was created against `main`. The first PR creation wrapper treated an empty listing as an unexpected response. A separate read confirmed zero open matching requests, and the corrected request created exactly one draft PR. The verified source and base revisions are:

| Revision | SHA |
|---|---|
| Approved main and recorded rollback source | `acb297e5ad158173dd5035941aac3d8f18895b7a` |
| Source and regression commit | `6d576c7eba2c491b55e1e2aff173266bc886e5e4` |
| Documentation commit and complete published release candidate head | `e3124f7bc417c7394841757f4796402df2e04479` |

GitHub reported the PR open, draft and mergeable, with `mergeable_state=unstable` and the approved base SHA. The release worktree is clean and tracks the exact published branch. The original checkout remains on its initial branch with all pre-existing uncommitted paths preserved; the four corrected Go files have the same content hashes as the published worktree copies. The post-commit diff and secret scan passed. No historical migration, frontend source, Dockerfile, Render blueprint, CI workflow or environment configuration change entered the PR. The public-repository evidence scan found zero matching invitation tokens, signed links, credential URLs, emails or profile UUIDs in the four reviewed Phase 6 evidence documents. The release copies use only the synthetic participant aliases.

| GitHub check on this PR head | Final observed result |
|---|---|
| [CI / foundation](https://github.com/udeshanand/PromiseLedger/actions/runs/50003091041) | **SUCCESS**, started 07:42:23 UTC and completed 07:44:14 UTC. PostgreSQL migration/RLS tests, protected SQL checksums, Go formatting/tests/vet/build, frontend lint/typecheck/tests/build, Mermaid render and repository secret scan each reported success. Setup and cleanup steps also succeeded. |
| Vercel Preview Comments | **SUCCESS**. |
| Vercel commit status | **FAILURE**. GitHub reported that the integrated deployment failed. The provider's private logs and deployment dashboard were outside the authorization, so the failure cause and actual deployment environment remain unverified. |

GitHub reported `main` as unprotected and returned an empty list of active branch rules. No enforced required-check rule was observed. All repository Foundation CI checks completed successfully; the separate Vercel failure remains an unresolved release issue and the PR remains draft. GitHub returned no deployment records for the release head, so no deployment environment or successful production activation can be inferred. The branch targets the non-production review context documented above. No Vercel or Render deployment was directly initiated or retried, no private logs were inspected, and no hosted data was accessed. The operator must decide whether to authorize Vercel investigation or explicitly accept its failed status before a new merge decision. The approved main reference remained `acb297e5ad158173dd5035941aac3d8f18895b7a` after publication. Merge and production deployment remain gated, and checkpoint A is still failed pending hosted verification.

This publication-result section is recorded in the original working checkout after CI completion. The published branch retains the reviewed two-commit history used for the completed CI run.

## Final release authorization and pre-merge verification

The operator reported correcting the missing Preview scope for `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` in Vercel and redeploying the failed Preview. The operator authorized merging PR #4 only after successful checks and confirmation of the production auto-deployment boundary. Hosting administration and production deployment remain outside the current authorization.

Read-only GitHub verification on 17 December confirmed the following:

| Release check | Observed result |
|---|---|
| PR base and candidate | Draft [PR #4](https://github.com/udeshanand/PromiseLedger/pull/4) targets `main`, base and live main remain `acb297e5ad158173dd5035941aac3d8f18895b7a`; head remains `e3124f7bc417c7394841757f4796402df2e04479`. |
| Commits and mergeability | Exactly the previously reviewed two commits and 11 file paths. GitHub reports mergeable `true` and `mergeable_state=clean`. |
| Foundation CI | [Run 50003091041](https://github.com/udeshanand/PromiseLedger/actions/runs/50003091041) remains completed successfully on the reviewed head. |
| Vercel | `Vercel` commit status changed to `success` / `Deployment has completed` at `08:21:22 UTC` on the same head. `Vercel Preview Comments` also succeeded. This verifies the GitHub-visible provider status. The remediation cause is operator-reported; Vercel hosting administration and deployment logs were not accessed. |
| File scope | Four reviewed Go files and seven documentation files only. No migration, frontend source, deployment configuration or CI workflow changes. Isolated release worktree remains clean. |
| Automatic production deployment | Render's repository blueprint declares `autoDeployTrigger: "off"`. Previous operator-confirmed Vercel production branch is `main`; its Git integration automatically deploys changes merged to the production branch under default behavior, documented in [Vercel's Git deployment documentation](https://vercel.com/docs/git#production-branch). The repository has no Vercel Git auto-deployment override. Current live hosting settings are unverified because hosting dashboard access is prohibited. |

The prior Vercel status failure is resolved. The conditional merge authorization is paused at the production auto-deployment boundary. The operator must confirm that production auto-deployment for `main` is disabled and Render auto-deploy stays off, or explicitly authorize the Vercel production deployment that would follow merging. No PR ready-for-review transition, merge, production deployment or hosted workflow action was performed pending that decision. Post-merge CI and a merged SHA cannot be recorded until a merge is authorized and completed.

## Subsequent operator merge, deployment and hosted verification

The operator reported manually merging [PR #4](https://github.com/udeshanand/PromiseLedger/pull/4) and deploying Render. GitHub independently confirmed the PR merged at 08:27:16 UTC, with live `main` at `38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b`. Its tree `eabb3c73c377a62e50127f92bf379b1d2b7196a0` exactly equals the reviewed release candidate tree. The expected 11 file paths were the entire diff from rollback `acb297e5ad158173dd5035941aac3d8f18895b7a`. [Post-merge Foundation CI run 50010206844](https://github.com/udeshanand/PromiseLedger/actions/runs/50010206844) passed all reported steps and the merged Vercel status was successful. The operator confirmed both Render Live / Deploy succeeded and Vercel Production Ready / Current at the exact merged SHA. The R3 public integration smoke passed. No additional merge or deployment was initiated by the agent.

Under the separate R3 authorization, the preserved hosted agreement successfully proposed the saved UTC terms and activated bilaterally at revision 5. Both members displayed two pending obligations with the expected UTC deadlines. Checkpoint A remains failed due to a remaining CLIENT UI role-control defect: Provider submission forms appeared in the CLIENT view. Preserve the active fixture and obtain separate authorization for focused correction and hosted verification before checkpoint B. [R3 hosted results](two-party-workflow-checkpoint-a.md#phase-6b3-a-r3-hosted-retest--release-and-public-smoke)
