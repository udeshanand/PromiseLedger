# Phase 5.1C repository cleanup and verification

**2026-12-14 · Developer review pending**

## Baseline and scope

The approved branch was `feature/phase-1-foundation` at `d186f8cf3edf52ae6f78647b6faea83bffe2d534`. Git reported 202 tracked files, a clean index and a clean worktree before edits. The [Phase 5.1B inclusion manifest](release-baseline-capture.md) and the developer’s Phase 5.1A mapping identified the cleanup candidates. The standalone 5.1A report was unavailable in tracked files. Caller searches confirmed that `canonical.Hex` and `resetSupabaseBrowserClientForTests` were unreferenced. The two identified local directories were empty and removed. The index still contains the approved baseline. This is an unstaged, uncommitted proposal.

The consolidation moves product contracts into nine active guides and relocates ten historical plans and reports into evidence. The component READMEs were absorbed into the development guide. The Phase 5 runbook supplies the deployment operator sequence. Two overlapping BYOK sequence diagrams were consolidated into the detailed consent sequence. The deferred credential design remains labelled P1. All 23 original Mermaid blocks were in files under the validator’s existing scope, and all 21 remaining blocks are still within that scope. CI and the validator needed no changes.

| Repository inventory | Baseline | Proposed |
|---|---:|---:|
| Files including proposed additions and removals | 202 | 197 |
| Markdown files | 67 | 62 |
| Active guides in `docs/` | 23 | 9 |
| Markdown files in `evidence/` | 39 | 50 |
| Mermaid blocks | 23 | 21 |

## Focused checks

| Check | Observed result |
|---|---|
| `gofmt -w internal/canonical/agreement.go` and `gofmt -l internal/canonical/agreement.go` | Formatted source and no remaining formatting differences. |
| `go test -count=1 -p 2 ./internal/canonical ./internal/audit` | Both packages passed. The first run could not access its configured build cache. The retry used a writable temporary `GOCACHE`. |
| `go test -count=1 -p 2 -run '^(TestInvitationTokenDeterministicAndScoped\|TestInviteChecksCurrentConfirmedAuthEmail\|TestUnauthenticatedAgreementRoutesRejected\|TestHealthEndpointsAndMinimalResponses)$' -v ./internal/platform` | Four passing cases. A static source check followed token creation through the URL fragment, login return and JSON redemption, and confirmed the path-token page is absent. |
| `go test -count=1 -p 2 ./internal/config` | Passed. |
| `npm.cmd run test -- src/components/auth-form.test.tsx src/components/auth-provider.test.tsx src/app/auth/callback/page.test.tsx` | 7 tests passed across 3 files. |
| `npm.cmd run typecheck` and `npm.cmd run lint` | Both passed from `frontend/`. |
| `npm.cmd run validate` from `tools/mermaid/` | 21 of 21 diagrams rendered. The default sandbox prevented Chromium launch. An approved run revealed three sequence syntax failures in revised message text. After fixing those lines, the approved rerun passed. |
| Local Markdown links and heading anchors | 408 local links and 112 heading anchors passed across 62 Markdown files. Historical revision-qualified citations still point at their original revisions and paths. |
| `node scripts/check-secrets.mjs` and `git diff --check` | Passed. Whitespace checking also covered newly added Markdown paths. |
| SHA-256 checks before and after cleanup | All five original migrations and both historical hosted bundles matched the approved manifest in the worktree and committed blobs. Git `text` remains unset for all seven SQL paths. |
| Static configuration and documentation checks | 3 YAML, 7 JSON and 4 env template files parsed. Syntax checks covered four PowerShell scripts, both repository Node validators and the Python PDF parser. The deployment guide covers the 20 backend and 3 frontend production template keys. Render readiness, Docker port, Vercel inputs, explicit CA path, migration target settings, 47 registered route contracts and 23 migration-defined application tables matched repository sources. |

## Preservation and remaining gates

The original commits, migration blobs and bundles, benchmark fixture, browser and run artifacts, operator recovery runbook, recovery tooling and installed skill files were preserved. The historical reports containing developer contact information remain under the existing publication hold. The public-facing active documents contain no direct developer contact information. The approved synthetic recovery limits and unverified public SMTP, restricted runtime and TLS gates remain recorded.

No hosted connection, migration, deployment, role change, live provider request, commit, push or merge was performed. Full application regression, restricted-role integration, clean Linux checkout and production image rehearsal remain Phase 5.1D activities. Phase 6 stays separately authorized.

Codex identifies the GPT-6 family. Exact model variant and reasoning effort were unavailable. Ponytail guided the minimal code and tooling changes. Focused security-audit guidance was applied to permission, credential, deployment and recovery contracts. The patch was kept to the two approved source-level removals plus documentation and references.

## Phase 5.1C.1 domain-specific filenames

**2026-12-14 · Ready for final regression**

The developer authorized a naming-only pass on the unstaged Phase 5.1C proposal at `d186f8cf3edf52ae6f78647b6faea83bffe2d534` on `feature/phase-1-foundation`. The proposal had 197 project files at entry and still has 197 after 36 backend and seven frontend file renames. The index has 202 entries from the approved commit and remains clean. Git history and the original Phase 5.1C changes were preserved.

### Source filename mapping

| Directory | Previous filename | Current filename |
|---|---|---|
| `backend/internal/platform/` | `phase3.go` | `agreement_execution.go` |
| `backend/internal/platform/` | `phase3_test.go` | `agreement_execution_test.go` |
| `backend/internal/platform/` | `phase3_postgres_test.go` | `agreement_execution_postgres_test.go` |
| `backend/internal/platform/` | `phase3_amendment_closure_postgres_test.go` | `agreement_execution_invariants_postgres_test.go` |
| `backend/internal/platform/` | `phase3_history_report_postgres_test.go` | `agreement_history_report_postgres_test.go` |
| `backend/internal/platform/` | `agreements.go` | `agreement_lifecycle.go` |
| `backend/internal/platform/` | `agreements_test.go` | `agreement_lifecycle_test.go` |
| `backend/internal/platform/` | `agreements_idempotency_test.go` | `agreement_idempotency_test.go` |
| `backend/internal/platform/` | `ai.go` | `ai_routes.go` |
| `backend/internal/platform/` | `ai_cloud.go` | `ai_byok.go` |
| `backend/internal/platform/` | `ai_cloud_postgres_test.go` | `ai_byok_postgres_test.go` |
| `backend/internal/platform/` | `ai_live_postgres_test.go` | `ai_ollama_live_postgres_test.go` |
| `backend/internal/platform/` | `ai_postgres_test.go` | `ai_extraction_postgres_test.go` |
| `backend/internal/platform/` | `ai_private.go` | `ai_private_workspace.go` |
| `backend/internal/platform/` | `ai_private_postgres_test.go` | `ai_private_workspace_postgres_test.go` |
| `backend/internal/platform/` | `runtime_postgres_test.go` | `restricted_runtime_postgres_test.go` |
| `backend/internal/platform/` | `limits.go` | `request_limits.go` |
| `backend/internal/database/` | `database.go` | `connection_and_migrations.go` |
| `backend/internal/database/` | `phase1_integration_test.go` | `foundation_schema_integration_test.go` |
| `backend/internal/database/` | `phase3_migrations_test.go` | `agreement_execution_migrations_test.go` |
| `backend/internal/database/` | `runtime.go` | `runtime_role.go` |
| `backend/internal/database/` | `testenv.go` | `test_environment.go` |
| `backend/internal/database/` | `testenv_test.go` | `test_environment_test.go` |
| `backend/internal/ai/` | `cloud.go` | `cloud_providers.go` |
| `backend/internal/ai/` | `cloud_test.go` | `cloud_providers_test.go` |
| `backend/internal/ai/` | `documents.go` | `document_extraction.go` |
| `backend/internal/ai/` | `documents_test.go` | `document_extraction_test.go` |
| `backend/internal/ai/` | `extraction.go` | `agreement_extraction.go` |
| `backend/internal/ai/` | `extraction_test.go` | `agreement_extraction_test.go` |
| `backend/internal/ai/` | `preview.go` | `extraction_preview.go` |
| `backend/internal/ai/` | `ollama.go` | `ollama_provider.go` |
| `backend/internal/ai/` | `pdf_text.py` | `pdf_text_extractor.py` |
| `backend/internal/auth/` | `auth.go` | `jwt.go` |
| `backend/internal/auth/` | `auth_test.go` | `jwt_test.go` |
| `backend/internal/storage/` | `storage.go` | `supabase.go` |
| `backend/internal/storage/` | `storage_test.go` | `supabase_test.go` |
| `frontend/src/components/` | `execution-panel.tsx` | `agreement-execution-panel.tsx` |
| `frontend/src/components/` | `execution-panel.test.tsx` | `agreement-execution-panel.test.tsx` |
| `frontend/src/components/` | `navigation.tsx` | `app-navigation.tsx` |
| `frontend/src/components/` | `navigation.test.tsx` | `app-navigation.test.tsx` |
| `frontend/src/lib/` | `api.ts` | `promiseledger-api.ts` |
| `frontend/src/lib/` | `api.test.ts` | `promiseledger-api.test.ts` |
| `frontend/src/lib/` | `supabase.ts` | `supabase-browser-client.ts` |

The execution invariants suite covers amendments and closure as well as authorization, risk, pagination, concurrent transitions and rollback. Its name reflects the full suite. The JWT verifier and Supabase adapter use the concise `jwt.go` and `supabase.go` names within their packages, with matching test names. `audit/chain.go`, `canonical/agreement.go` and `auth/jwks.go` already describe their roles in context. Their companions, where present, kept their names.

### Reference and integrity checks

- Updated 25 TypeScript import or mock specifiers across 21 files and the PDF `go:embed` directive. The Python parser bytes remained identical. Updated current source pointers in five evidence files. Preserved historical path inventories, revision-qualified citations and original command evidence.
- Compared all 197 project files with their raw entry hashes under the new filenames. Thirty-eight renamed files were byte-identical. The other five differed only in the verified module or embed specifiers. Reversing those specifier replacements reproduced the exact entry bytes for all 22 source and test files with text edits. The remaining text edits were limited to source navigation in evidence and this report.
- No old filename references were found in current application code, build inputs, scripts or active guides. Case-aware local path validation passed. Both `AGENTS.md` files, CI, Dockerfile, deployment inputs, scripts, manifests, lockfiles, Next.js special filenames, historical evidence filenames and fixtures retained their entry hashes except for the approved source navigation in evidence.
- All five migrations and both hosted bundles matched their approved raw SHA-256 values in the working tree and HEAD before and after the pass. Git reported `text: unset` for all seven paths. Docker still copies the backend source tree including the renamed embedded parser. Render and Vercel inputs, all 23 production template variables, the verified TLS CA path and migration target settings passed static checks.

### Focused verification

| Check | Observed result |
|---|---|
| `gofmt -l .` and `go build -p 2 ./...` from `backend/` | No formatting differences. Go compilation passed. The first attempt stopped before compilation because disabling the checksum database also disabled toolchain verification. Restoring checksum verification with `GOPROXY=off` let the cached toolchain run. |
| `go test -count=1 -p 2 ./internal/ai ./internal/audit ./internal/auth ./internal/canonical ./internal/storage` | 101 named passing events including subtests, zero skips. |
| Selected `go test -count=1 -p 2 -run` in `./internal/database ./internal/platform` | 27 named passing events including subtests, zero skips. Covered test database URL safety, agreement and invitation validation, obligation risk, Auth, health, CORS and request budgeting/log redaction. |
| PDF parser embed and execution | Python AST parsed. `go list` reported `pdf_text_extractor.py` as the embedded file. The existing `TestPrivatePDFParsing` invoked the embedded script with isolated Python and `pypdf 7.3.1`. Valid, malformed, scanned or empty, active-content and output-limit fixtures passed. |
| `npm.cmd run typecheck` and `npm.cmd run lint` from `frontend/` | Both passed. |
| `npm.cmd run test -- src/app/agreements/[id]/page.test.tsx src/app/auth/callback/page.test.tsx src/app/dashboard/page.test.tsx src/components/ai-extraction-panel.test.tsx src/components/auth-provider.test.tsx src/components/agreement-execution-panel.test.tsx src/components/app-navigation.test.tsx src/components/private-ai-workspace.test.tsx src/lib/promiseledger-api.test.ts` from `frontend/` | 20 passed across nine files. |
| Repository link and anchor check, old filename search, `node scripts/check-secrets.mjs` and `git diff --check` | Local links and anchors passed. Old application filename references were absent from active inputs. Secret scanning and whitespace checks for tracked and unstaged new files passed. |

The source comparison verifies a naming-only change. Runtime logic, API contracts, package boundaries, migration versions, security policy and business rules are unchanged. Full Phase 5.1D regression, Linux and production-image checks remain pending. Hosted systems, providers and migrations were outside the verification scope.

Codex identified the GPT-6 family. Exact variant and reasoning effort were unavailable. Ponytail guided the narrow changes, and focused security-audit guidance was applied to parser embedding and deployment or security references.
