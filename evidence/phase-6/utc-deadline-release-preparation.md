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
