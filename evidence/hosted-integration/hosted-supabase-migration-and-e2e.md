# Hosted Supabase migration and application verification

**2026-12-12 · Synthetic development environment**

The existing Supabase project now supplies PostgreSQL, Auth and private Storage for local Go and Next.js development. The two hosted transactions applied `0002` and `0003` with their original checksums. All 17 Foundation table fingerprints matched the preflight after both migrations. The hosted application run exercised three synthetic accounts, agreement negotiation and execution, real private object handling and Phase 4B with loopback Ollama. After an API restart and browser refresh, eight scoped database reconciliation checks passed.

## Developer authorization and H2A closure

**H2A ACCEPTED FOR SYNTHETIC HACKATHON MVP — WITH EXPLICIT RECOVERY AND SSL LIMITATIONS**

The developer approved the `0002` migration, the `0003` migration after Phase 3 verification and security review, persistent local app settings, and synthetic Auth, Storage and application validation. The preserved encrypted application archive authenticated and passed 18 isolated restore assertions in the earlier original-profile exercise. Its SHA-256 matched and the DPAPI-protected key was present in this preflight. The accepted recovery point depends on the original Windows profile. Independent recovery was deferred and no second custodian was required. Managed backups and PITR are unavailable. The archive covers the application schema, rows and ledger, with Auth identities, Storage object bytes, managed settings and role passwords outside its scope.

Both migrations required official-CA `verify-full`. The developer accepted temporarily disabled server-side SSL enforcement, the observed upstream `pg_stat_ssl.ssl=false` and the owner runtime for synthetic data. Verify persistent TLS under the eventual public runtime and enable SSL enforcement before public deployment. [Developer decisions](../decision-log.md#hosted-development-cutover) · [Prior recovery evidence](../phase-3/h2a-closure-verification.md) · [ADR-22](../../docs/architecture.md#adr-22--synthetic-hosted-development-cutover-2026-12-12)

## Host and backup preflight

| Check | Observed result |
|---|---|
| Target and transport | The target checker matched the independently confirmed Session Pooler hostname, project-specific login, port 5432 and `postgres` database. The official CA matched its recorded SHA-256. An authenticated libpq connection negotiated TLS 1.3 using `verify-full`. PostgreSQL returned `ssl=false` for the backend leg. |
| Phase 2 baseline | One `0001` row matched the original checksum. `0002` and `0003` and their objects were absent. The checked catalog matched 17 tables, 17 policies, seven enabled triggers, nine functions, 49 valid/ready indexes and 148 validated constraints. The transaction was read-only and rolled back. |
| Roles, grants and concurrent activity | The owner runtime, browser roles, `promiseledger_app` and hosted default grants matched the earlier results. The point-in-time check showed no competing transaction or conflicting lock on the inspected application tables. |
| Backup suitability | Ciphertext size and SHA-256 matched and the protected key was present. Six restored-count checkpoints matched (3 agreements, 4 versions, 2 obligations, 0 evidence, 0 payments and 20 audit events). The latest recorded application write timestamps did not exceed the archive checkpoint. This scoped check showed no material change requiring a fresh dump. Seventeen table fingerprints were captured privately for preservation checks. |
| Original Phase 3 bundle | SHA-256 `8badd2db1229bd9ff943002a5703be5972a7f754d1fff8fb2f8de3c9785d187a` matched. The bundle includes only original `0002`, its hosted grants adjustment and the transactional ledger step. |

## Migration 0002 and hosted Phase 3 smoke

The original Phase 3 bundle acquired the shared migration advisory lock, validated the Foundation row and applied only `0002`. It revoked hosted closure-table privileges for `PUBLIC`, `anon`, `authenticated` and `service_role` before committing. The independent read-only postcheck verified exactly `0001` and `0002`, 18 tables and policies, 52 valid/ready indexes, 152 validated constraints, the enabled immutability trigger and forced closure RLS. The owner retained both SELECT and INSERT. All 17 existing table fingerprints matched, existing agreement/version and obligation links were valid, closure votes started empty, and all checked Phase 4B tables were absent. The later application exercise recorded two real closure votes and status `COMPLETED`. [Phase 3 bundle](../../scripts/phase3-hosted-bundle.sql)

## Migration 0003 and hosted access review

The original migration creates private execution runs and artifacts, membership-scoped shared projections, and personal mode preferences. Composite foreign keys bind run references to agreement and requester, artifacts to runs, and projections to the matching artifact and owner. The documents policy requires both ownership and current agreement membership. The hosted wrapper follows the Phase 3 model and removes Supabase's default `service_role` grants from the four new tables in the same transaction. The Go owner runtime kept its approved access. No original migration file changed.

The reviewed bundle passed eight checks on disposable PostgreSQL 17.12 with simulated Supabase defaults, then committed on hosted Supabase. The hosted postcheck verified 22 tables, 23 policies, 63 valid/ready indexes and 178 validated constraints. It checked forced RLS, owner/scoped policies, the intended effective table and column grants and empty initial private tables. Both prior ledger rows and all Foundation fingerprints matched. For each of the five private Data API relations, a publishable-key request returned 401 and an authenticated browser-key request returned 403. [Phase 4B bundle](../../scripts/phase4b-hosted-bundle.sql)

### Final hosted migration ledger

| Version | Applied UTC | SHA-256 |
|---|---|---|
| `0001_foundation` | 2026-11-30 07:31:14.099998 | `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901` |
| `0002_phase3_closure_votes` | 2026-12-12 10:12:29.478648 | `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11` |
| `0003_phase4b_private_ai` | 2026-12-12 10:15:50.032484 | `92460d79d606aa90a73b3c9d079da881266ea45a98ba94de8fe3eaa90b159971` |

## Hosted Auth

The backend and frontend already targeted the same hosted Auth project and local API/CORS origins. The stored Go runtime URL was upgraded to verified TLS and private AI was enabled for the explicit synthetic project. The existing modern Storage key remained server-side. The frontend public configuration already matched, so no frontend environment change was needed.

The Auth admin API returned HTTP 200 for each of three preconfirmed synthetic accounts. Real password sign-in returned 200 for each in Edge `158.0.4370.61`. Verified identities matched `/api/v1/me` at 200 and no bearer returned 401. The dashboard restored the browser session after reload. Hosted logout returned 204. Two unauthenticated dashboard visits redirected to login. Preconfirmed provisioning satisfied the controlled Auth gate. Inbox delivery, email confirmation links and recovery redirects were outside this run. [Supabase Auth provisioning](https://supabase.com/docs/reference/javascript/auth-admin-createuser)

## Hosted private Storage

- The provider uploaded synthetic evidence through Go at HTTP 201. The SHA-256 and downloaded bytes matched, and scoped service metadata showed the single expected hosted object. The client upload was denied at 403, unrelated upload and signing at 404, and unsigned application access at 401.
- Both agreement members received and used signed URLs at HTTP 200. Direct public URL and raw browser-key Storage requests, including both authenticated test cases, returned 400. The application issued a 60-second link. An uncached fetch 121 seconds after issuance returned 400.
- Same-key upload replay returned 201 and the original ID. A changed-content request with that key returned 409. Both paths write a staged object before the database decision. The scoped hosted listing still contained exactly the original object afterward, verifying compensation with the modern `apikey` header.
- Private TXT and PDF originals downloaded at 200 for their owner. Other member and outsider attempts to read text or sign originals returned 404. A separate disposable private import was removed through the owner route at 204. Its object disappeared from the hosted listing and its download route returned 404. Evidence referenced by submissions and originals retained with the AI fixture were preserved for record integrity. [Supabase modern key authentication](https://supabase.com/docs/guides/getting-started/api-keys)

## Hosted application E2E

| Phase | Verification |
|---|---|
| 1 | Three browser logins, authenticated API identities, signed-out 401, browser session restoration, hosted logout and protected-route redirects passed. |
| 2 | Browser agreement creation returned 201. An email-mismatched invite was refused with 403. Redemption and same-key replay returned 200. Both parties could edit versions and the browser showed the persisted description change and added term. Unrelated read and write returned 404 and wrong hash returned 409. The Client approval, replay and Provider approval returned 200. The agreement activated the exact version after two approvals and created two obligations. Scoped DB checks verified one redeemed invitation, two memberships and the expected approval/audit counts. |
| 3 | Two submission revisions were exercised, with evidence on the final delivery, revision request and acceptance at 200. Role rejection, separate confirmed/disputed reports, a two-party correction and its confirmation passed. The amendment left prior terms active until two approvals and preserved execution history. Early closure returned 409 and two valid votes completed closure. Activity and printable HTML opened in the browser and reconciled 35,000 minor units. Post-closure mutation returned 409 and unrelated report access returned 404. A provider's attempt to attach existing evidence to an obligation in a separate active agreement returned 422. The destination obligation, submissions, revision and activity remained unchanged. |
| 4B | Hosted TXT/PDF imports and originals, confirmed local input preview, exact citations, owner-only document and run history, local draft generation, field copying and narrow explicit sharing passed. The counterparty saw the selected description after confirmation and no source quotations. Both inference and sharing left the official draft unchanged. A manual save with AI disabled preceded proposal and same-hash bilateral approval of the assisted draft. |
| Persistence | Browser refresh and Go restart restored hosted readiness at 200. The completed agreement, three private run entries and an original document remained available. Eight read-only scoped DB assertions checked the ledger, side effects, memberships, approvals, evidence, payment reconciliation, private records and version binding. |

### Local Ollama

Loopback status reported cloud features disabled and the configured `qwen2.5:3b` model warmed successfully. TXT and PDF extraction returned 201 with matched source citations. Browser timing through result and follow-up access checks was 8,522 ms for TXT and 8,137 ms for PDF. The PDF citation referenced page 1. Private brief generation returned 201 with a cited suggestion in 6,863 ms through response parsing. The developer's earlier isolated run recorded an empty first draft and a passing unchanged retry. The hosted integration run passed its first brief.

## Regression and security checks

| Check | Result |
|---|---|
| `go mod verify` | Exit 0, all modules verified using Go 1.26.12. |
| `go vet ./...` and `go build ./...` | Both exit 0. |
| Fresh and Phase 2 upgrade migrations with isolated Go regression | `scripts/postgres-test.ps1 -Action Test -Port 55433` exited 0. Across the three invocations, 177 named pass events, 0 failures and 7 skips. Four skip events refer to fresh/upgrade cases executed in their dedicated invocation. The legacy hosted read-only fixture and the two opt-in isolated Ollama suites were excluded from automated regression. The real hosted application Ollama checks ran separately. |
| `govulncheck ./...` | Exit 0, no vulnerabilities found on Windows with Go 1.26.12. |
| Frontend typecheck, lint and Vitest | All exit 0. Vitest passed 16 tests across eight files. |
| Frontend production build | Exit 0 on the approved rerun. The first sandboxed build compiled, then prerender failed with `EPERM` writing `.next`. |
| `npm audit --json` | Exit 0, zero vulnerabilities. |
| Repository secret scan and diff check | `node scripts/check-secrets.mjs` and `git -c core.safecrlf=false diff --check` exited 0. A separate check found no configured private values in repository files or 19 built browser files. Changed documentation links and whitespace passed. |

The Go destructive tests enforce a dedicated test role, loopback host, approved database name and URL options. The Docker harness removes runtime and migration URL variables before invoking tests. An aggregate-only check classified all 1,023 records in the isolated test database as synthetic fixtures by title. It identified no records for a separate developer-data migration. The test container was stopped with its volume preserved. The cutover transferred no local fixtures or Auth identities.

## Commands and execution notes

The ignored local harnesses loaded existing settings in memory. Secrets, tokens, signed links, user addresses and database URLs are omitted below. `PGHOST=<verified-pooler-host>`, `PGPORT=5432`, `PGDATABASE=postgres`, `PGUSER=<verified-pooler-login>`, `PGSSLMODE=verify-full`, `PGSSLROOTCERT=<official-CA-path>`, `PGSSLCERTMODE=disable` and `PGGSSENCMODE=disable` were process-scoped for libpq. The password came from the approved ignored environment file.

| Invocation | Purpose and outcome |
|---|---|
| `git status --short --branch`, `git log -30 --oneline`, `Get-FileHash -Algorithm SHA256 <migration-files-and-bundles>` | Preserved the dirty baseline at HEAD `85380e6`. Recorded original checksums. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/hosted-cutover.ps1 -Stage Preflight` | Called the existing target checker and `psql -X -w -qAt -v ON_ERROR_STOP=1` with `\conninfo`, the existing read-only SQL and supplemental catalog, backup and fingerprint checks. The sandboxed connection failed DNS before the approved retry passed. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/hosted-cutover.ps1 -Stage Phase3` | Ran `psql -X -w -qAt -v ON_ERROR_STOP=1 -v expected_database=postgres -v expected_user=postgres -f scripts/phase3-hosted-bundle.sql`. The bundle owns its transaction. A separate read-only connection verified the commit. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/hosted-cutover-rehearse.ps1` | Rehearsed the original migrations and hosted grant wrappers on PostgreSQL 17.12 in a network-disabled, disposable Docker container. Eight postchecks passed. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/hosted-cutover.ps1 -Stage Phase4B` | The initial wrapper expected eight Phase 3 check rows instead of nine and stopped before sending migration SQL. The read-only diagnostic showed only `0001` and `0002`. With the harness corrected, all nine checks passed. `psql -X -w -qAt -v ON_ERROR_STOP=1 -v expected_database=postgres -v expected_user=postgres -f scripts/phase4b-hosted-bundle.sql` committed. Both prior ledger rows and fingerprints matched afterward. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/hosted-configure.ps1` | Validated the matching frontend configuration and updated ignored backend settings for the verified CA, project opt-in, loopback AI flags and isolated PDF interpreter. |
| `go -C backend test ./internal/config`, `go -C backend build -o ../private/hosted-api.exe ./cmd/api` | Ran with the installed Go 1.26.12 toolchain. An initial sandboxed attempt could not write its external build cache. The approved rerun passed. |
| `node --check private/hosted-browser.cjs`, `node private/hosted-browser.cjs` | Ran the actual Go executable and local Next.js dev server with hosted services, Edge and loopback Ollama. The script emitted status/count-only results and stopped its application processes after the checks. |
| `node private/hosted-browser.cjs --cross-agreement` | Reused the controlled provider through a hosted one-time session without sending email. The first harness assertion expected 400, while the API correctly returned 422. The corrected run checked the refusal and reconciled the unchanged destination state and the eight scoped database assertions. The harness signed out the session. |
| `go -C backend mod verify`, `go -C backend vet ./...`, `go -C backend build ./...` | Passed. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/postgres-test.ps1 -Action Test -Port 55433` | Passed with process-local `GOFLAGS=-json` and `PROMISELEDGER_TEST_PDF_PYTHON=<isolated-pypdf-interpreter>`. |
| `govulncheck ./...` in `backend/`, `npm.cmd audit --json` in `frontend/` | Both passed on approved reruns after the sandbox blocked the Go cache and npm registry DNS. |
| `npm.cmd run typecheck`, `npm.cmd run lint`, `npm.cmd run test`, `npm.cmd run build` in `frontend/` | All passed, with the Next.js build retried outside the sandbox after the `.next` write error. |
| `node scripts/check-secrets.mjs`, `node private/hosted-check-secrets.cjs`, `git -c core.safecrlf=false diff --check` | All passed. |

## Changed files

- Backend configuration and regression coverage in `backend/internal/config/config.go` and `config_test.go`. Safe configuration template in `backend/.env.example` and setup in `backend/README.md`.
- `scripts/phase4b-hosted-bundle.sql` adds the hosted wrapper and grants check. The original migrations and reviewed Phase 3 bundle retain their measured hashes.
- Current development, delivery and architecture guidance in `AGENTS.md`, `README.md`, `docs/02-architecture.md`, `docs/08-delivery.md`, `docs/10-deployment.md`, `docs/13-local-development.md` and `docs/16-phase-4b.md`.
- Historical cross-references and current records in `evidence/phase-3/README.md`, `evidence/phase-3/hosted-migration-readiness.md`, `evidence/phase-3/h2a-closure-verification.md`, `evidence/phase-3/operator-backup-recovery.md`, `evidence/phase-4/phase-4b-verification.md`, `evidence/final-verification-backlog.md`, `evidence/risk-register.md`, `evidence/decision-log.md`, `evidence/model-usage-log.md` and this report.
- Ignored settings and operator evidence include `backend/.env`, the existing official CA, and local validation helpers/results under `private/`. The frontend settings already matched. The archive and DPAPI blob were preserved. The worktree already contained Phase 2–4B edits at the start. No commit, push or deployment occurred.

## Development startup and remaining limitations

From the root, use one PowerShell terminal per command. Start local Ollama only if its loopback service is down and keep its cloud features disabled.

```powershell
$env:OLLAMA_NO_CLOUD = '1'
ollama serve

.\scripts\dev.ps1 -Target backend -Action dev
.\scripts\dev.ps1 -Target frontend -Action dev
```

Open `http://localhost:3000` and verify the Go API at `http://localhost:8080/health/ready`. Keep the official CA readable by the Go process. At the time of this cutover, the development ledger reached `0003`. See [the later Phase 4C ledger](../phase-4c/hosted-acceptance.md#final-hosted-migration-ledger). Use the Docker harness for fresh, upgrade and destructive test cases. [Development setup](../../docs/development.md)

Remaining MVP limits are original-profile recovery, unavailable managed backups and PITR, temporarily disabled upstream SSL enforcement, the owner database runtime, and deferred Auth inbox/recovery testing. Production privacy, retention, recovery and least-privilege review remain open. The local model can return empty drafts or time out, so manual editing remains available. Phase 4C requires separate authorization.
