# Phase 1 acceptance follow-up — 2026-11-30

**Baseline:** Foundation v1.2. **Result:** PARTIALLY COMPLETE. This pass did not start Phase 2, apply a migration, create an account, write to Supabase, commit, push, or deploy.

## Inventory, assumptions, and safety boundary

Read the root operating contract, README, Foundation docs 01–11, Phase 1 docs 12–13, Phase 1 evidence, current source, tests, CI, and recent Git history. The starting branch was `feature/phase-1-foundation` at `85380e6`, with pre-existing untracked `.agents/` and `skills-lock.json`. Those files were left untouched. The user confirmed that the configured Supabase project is dedicated and non-production and that a separate disposable PostgreSQL database exists. No disposable URL was present in the environment. No developer-controlled synthetic test identity or verification inbox was available.

`backend/.env` and `frontend/.env` exist and are Git ignored. The frontend file has the three expected public variables; no obvious server-only variable name or secret-key prefix was observed in its public key. The backend file has a Supabase project URL, JWT audience/algorithm settings, runtime database URL, CORS origins, and Storage key/bucket entries. Presence does not establish credential validity. `MIGRATION_DATABASE_URL` and `TEST_DATABASE_URL` are absent. The configured remote `DATABASE_URL` lacks `sslmode=verify-full`, which the app requires. `frontend/.env.local` is absent; Next.js can read `frontend/.env`, while `scripts/dev.ps1 -Target frontend` currently expects `.env.local`. No environment values were printed, copied, or changed.

## Completed work

The frontend sign-out action previously redirected home in a `finally` block even when Supabase sign-out failed. It now redirects only on success, disables repeat clicks during the request, and shows a retryable error on failure. A regression test covers the failure. No product workflow was added.

Modified files in this pass: `frontend/src/components/navigation.tsx`, `frontend/src/components/navigation.test.tsx`, this report, `evidence/phase-1/README.md`, and `docs/12-phase-1.md`. The last two link and summarize this follow-up. The pre-existing untracked skill files were not modified. No commit was made.

## Acceptance results

| Criterion | Observed result | Status |
|---|---|---|
| Configuration and key separation | Required public and most server variable names present; frontend public names contain no obvious privileged key; backend remote DB URL fails required TLS mode; migration/test URLs absent. | PARTIAL |
| Dedicated project and disposable DB | User confirmed both exist. Connection details for the disposable DB were unavailable; read-only metadata inspection of the configured project failed. Existing schemas, ledger, ownership and unrelated-data absence could not be independently checked. | BLOCKED |
| Migration and 16 domain tables | No migration applied. Table count, constraints, indexes, ledger, permissions and transaction behavior not observed on PostgreSQL. | BLOCKED |
| RLS, membership, payment, audit, idempotency, rollback | Seven PostgreSQL integration tests all explicitly skipped without `TEST_DATABASE_URL`. Unit tests passed but do not establish database behavior. | BLOCKED |
| Real Supabase auth | No controlled synthetic identity or email inbox. Registration, verification, login, PKCE callback, restoration, protected profile retrieval, refresh, logout, invalid/expired token handling against live Auth were not exercised. Unit token rejection tests exist. | BLOCKED |
| Private Storage | Key/bucket names present but no confirmed private-bucket setting or authorized synthetic identity/agreement. Upload, policy rejection, metadata/hash, cross-agreement checks and real signed URL expiry were not exercised. In-memory adapter tests passed. | BLOCKED |
| Local backend HTTP | `go run ./cmd/api` logged startup on port 18080 without a database. Loopback HTTP probes failed to connect in the sandbox. Handler unit tests passed; live `/health/live`, `/health/ready` and `/api/v1/me` remain unverified. | BLOCKED |
| Local frontend/browser E2E | Next dev logged ready on localhost:3000. Browser navigation and sandboxed/escalated loopback requests timed out or failed. No browser screenshot or E2E pass is claimed. | BLOCKED |
| Hosted CI | Workflow inspected, not run on GitHub. | NOT RUN |

The read-only PostgreSQL probe added `sslmode=verify-full` only in process memory, without editing or displaying the URL. Sandbox DNS resolution failed; an approved unsandboxed retry also failed to establish a connection. No metadata was returned and no write occurred. The temporary probe file was removed.

## Commands and verification

| Command | Exit/result |
|---|---|
| `go fmt ./...` (`backend/`) | 0 |
| `go test ./...` (`backend/`) | 0; non-database packages passed; seven database integration cases skipped |
| `go test -v ./internal/database` (`backend/`) | 0; seven integration cases skipped |
| `go vet ./...` (`backend/`) | 0 |
| `go build ./...` (`backend/`) | 0 |
| `npm run lint` (`frontend/`) | 0 |
| `npm run typecheck` (`frontend/`) | 0 |
| `npm run test` (`frontend/`) | 0; three files, five tests passed |
| `npm run build` (`frontend/`) | First post-edit attempt failed with transient `EPERM` creating a `.next` artifact; retry exited 0 and generated seven static pages. |
| `npm audit --offline --audit-level=high --omit=dev` (`frontend/`) | 0; cached advisory check reported zero vulnerabilities |
| `npm audit --audit-level=high` (`frontend/`) | Sandbox DNS failure (exit 1); approved online retry exited 0 and reported zero vulnerabilities at query time |
| `node scripts/check-secrets.mjs` | 0; repository secret scan passed |
| `git diff --check` | 0 at final check; no whitespace errors |

No PostgreSQL integration case or browser E2E case passed. Go test output did not provide a reliable total unit-test count, so none is inferred. The online npm audit covers the frontend dependency tree at query time; no Go advisory scanner was available in this pass.

## Security review and skills

The `security-audit` skill was read from `.agents/skills/security-audit/SKILL.md` and used in focused guidance mode for JWT, CORS, database roles/RLS, SQL, Storage, key separation, errors, audit and dependency boundaries. Source review found no confirmed exploitable defect in implemented Phase 1 routes. Live RLS, role, Auth, bucket and signed URL behavior need validation. That skill's strict execution sandbox was unavailable, so its reviewer performed source-only checks; the user-requested local commands above were run separately by the integration and implementation agents.

The installed `ponytail` skill was read from the Codex plugin cache and applied to the small sign-out fix and regression test; no new dependency or abstraction was added. `frontend-design` and `ui-ux-pro-max` were read from `.agents/skills/` for the sign-out failure state. The UI/UX `search.py` tool was invoked in read-only search mode, without persistence, for accessible authentication, authentication error feedback and Next.js guidance; its documented purpose and effects were reviewed first. The result supported a visible, actionable error and preservation of password paste/autocomplete. No visual redesign was needed.

Subagents: backend/database inspected migration and configuration, ran Go checks, attempted read-only metadata inspection, and made no source edits; frontend/auth ran UI checks, attempted browser E2E, and fixed/tested sign-out; security performed source-only focused review. The integration lead coordinated boundaries, ran secret/dependency/Git checks, and updated evidence. Actual model and effort metadata were not exposed by the runtime; they remain **UNKNOWN** rather than inferred.

## Final Phase 1 checklist and next action

- [x] Foundation source and evidence inspected; local Go and frontend checks passed.
- [x] Frontend sign-out failure handling fixed and regression tested.
- [x] Repository secret scan and final whitespace check passed.
- [ ] Connect with a valid TLS runtime URL and inspect project metadata, ownership and permissions.
- [ ] Configure a separate migration URL and disposable `TEST_DATABASE_URL`; apply the reviewed migration only after confirming the target is empty/dedicated, then run all seven integration cases and verify the 16-table schema/RLS.
- [ ] Supply a controlled synthetic identity with email access and verify real Auth and browser lifecycle.
- [ ] Verify private bucket policies and signed URL behavior using disposable synthetic objects.
- [ ] Obtain actual local HTTP/browser evidence and, when authorized for remote publication, hosted CI evidence.

Phase 1 remains **PARTIALLY COMPLETE** because mandatory integration acceptance is unresolved. Next action: configure the two separate DB connections and a controlled test identity, then repeat the safe live checks. Stop at this phase boundary; Phase 2 remains unauthorized.
