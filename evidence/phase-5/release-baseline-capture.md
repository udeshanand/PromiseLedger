# Phase 5.1B release baseline and inclusion manifest

**2026-12-14. Git filters verified. Public release review is blocked on existing personal contact information.**

## Baseline and authorization

The local branch was `feature/phase-1-foundation` at `85380e65c770a6883212b2955b78aa98fa93d716`. Its local remote-tracking ref matched. Local `main` and its tracking ref pointed to `46bd94e52c3ad81b7d65e6e0bddf98ca86b29a6d`. Six commits were reachable from the local refs. Remote state was not queried. Before this phase the index held 87 files, the worktree had 43 modified tracked files and 178 non-ignored untracked files, and the index had no staged changes. These counts match the Phase 5.1A audit.

The only edits in this phase are `.gitattributes`, the ignore entry for `/.agents/skills/` and this record. The original work and six commits are preserved. This is a proposal for local commits. No staging, commit, push, deploy, migration, history rewrite, or hosted change was performed.

Used Codex with ponytail and security-audit in focused guidance mode. The exact model identifier and reasoning effort were unavailable to the audit.

## Integrity and verification

The migration runner hashes raw embedded SQL bytes. Git now applies `-text` to the five migrations and the two historical hosted bundles. Git reported no effective filter, EOL override or working-tree encoding on these paths. No SQL file, ledger entry or recorded hash changed. The historical Phase 3 bundle matched its prior recorded digest. The Phase 4B wrapper matched the Phase 5.1A working-tree digest and this phase's entry digest. The hosted report identifies the applied wrapper and the independently recorded inner `0003` checksum, without recording a separate wrapper digest.

| File | SHA-256 before and after |
|---|---|
| `0001_foundation.sql` | `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901` |
| `0002_phase3_closure_votes.sql` | `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11` |
| `0003_phase4b_private_ai.sql` | `92460d79d606aa90a73b3c9d079da881266ea45a98ba94de8fe3eaa90b159971` |
| `0004_phase4c_byok.sql` | `b2e9caf89c1d8c941dfa54afde79d7e6432559d1f64240f50a97f754d06b80d5` |
| `0005_restricted_runtime.sql` | `30cce773fc957fff869a504c7dfcb9b9d69416d608e949264a9ec22b8e0ea22a` |
| `phase3-hosted-bundle.sql` | `8badd2db1229bd9ff943002a5703be5972a7f754d1fff8fb2f8de3c9785d187a` |
| `phase4b-hosted-bundle.sql` | `53f675eb7a03f6403f8c1c2660a1bb4f31e0e285e8de546f04bd433aeb3e59f4` |

The Windows Git binary ran `git hash-object --path ... --stdin` against the working tree rules and `git cat-file --filters --path ...` against the same rules copied into a temporary local Git repository. The clean object IDs and smudged byte streams matched for all seven files under `core.autocrlf=true/core.eol=crlf`, `core.autocrlf=false/core.eol=lf` and `core.autocrlf=input/core.eol=lf`. Without attributes, Windows settings converted all seven to CRLF. A separate CRLF input probe verified that the clean filter respects byte identity. The repository's committed `0001` blob also filtered to the expected digest with the new working-tree attributes. No index or commit was created by the temporary filter check. Fresh Windows and Linux checkouts of the approved commit remain pending.

The repository secret check and supplemental scan covered current candidate files, commit messages and 112 historical path/blob pairs across all six reachable commits. The scan checked credential patterns, Auth and provider keys, database DSNs, signed links and invites. Apparent hits were fixture values, placeholders, connection documentation and the contact information below. Environment templates use placeholders or empty credential settings. Three evidence JSON files and one JSONL file parsed and had no URL or email strings. Four screenshots were reviewed visually and with offline OCR, and showed synthetic agreement text with no private URLs or visible credentials. No confirmed credential exposure was found. Ignored environment and recovery contents, unreachable objects and remote refs were outside scope.

Git ignore and attributes checks, whitespace checks, YAML and JSON parsing, PowerShell and JavaScript syntax, Python parser syntax and deployment-input coverage passed. Application suites, image builds and migration execution were outside this phase.

## Approved whitespace correction

The developer approved one whitespace-only edit to `frontend/src/components/ai-extraction-panel.tsx` after Git reported an extra blank line at EOF. Only the final blank line was removed. The path and commit group are unchanged.

| File fingerprint | SHA-256 |
|---|---|
| Audited bytes | `6af2ea4c84c9fcf7029df81fc1263bb27075247cfe7b65eda32a77d08d76ede2` |
| Approved bytes | `893918aae863bd5d0874c5dd6a5b3e7abcb3a026ff91be720f3a324feacd5351` |

## Public release hold

A direct developer email in the original author/committer metadata also appears in two tracked reports. It is personal contact information. Local baseline capture would leave those two files unchanged. Hold public submission of this Git history until the developer chooses a privacy disposition. Redacting the working-tree copies alone would leave both the historical report blobs and the commit metadata visible.

- [Phase 0 feasibility observation](../phase-0/foundation-findings.md#feasibility-checks-actual-observations)
- [Phase 1 command log](../phase-1/command-log.md)

## Explicit local commit proposal

The three groups describe retrospective capture of the existing working tree, with current commit dates. The runtime, production controls and tests are coupled, including the live Ollama test's benchmark, so they belong together. This list is an exact staging proposal after approval. Each path is listed once. The existing unmodified paths in the next section are already in Git and require no staging.

### `chore: preserve migration bytes and exclude local skill sources`

Release integrity rules and metadata-only skill provenance. 3 paths.

```text
.gitattributes
.gitignore
skills-lock.json
```

### `feat: capture PromiseLedger runtime, tests and deployment baseline`

Coupled agreement execution, AI, migrations, production packaging, operator scripts, CI and the exercised benchmark fixture. 96 paths.

```text
.github/workflows/ci.yml
backend/.dockerignore
backend/.env.example
backend/Dockerfile
backend/cmd/api/main.go
backend/cmd/api/main_test.go
backend/go.mod
backend/internal/ai/cloud.go
backend/internal/ai/cloud_test.go
backend/internal/ai/documents.go
backend/internal/ai/documents_test.go
backend/internal/ai/extraction.go
backend/internal/ai/extraction_test.go
backend/internal/ai/ollama.go
backend/internal/ai/ollama_selection.go
backend/internal/ai/pdf_text.py
backend/internal/ai/preview.go
backend/internal/audit/chain.go
backend/internal/auth/jwks.go
backend/internal/config/config.go
backend/internal/config/config_test.go
backend/internal/database/database.go
backend/internal/database/migrations/0002_phase3_closure_votes.sql
backend/internal/database/migrations/0003_phase4b_private_ai.sql
backend/internal/database/migrations/0004_phase4c_byok.sql
backend/internal/database/migrations/0005_restricted_runtime.sql
backend/internal/database/migrations_test.go
backend/internal/database/phase1_integration_test.go
backend/internal/database/phase3_migrations_test.go
backend/internal/database/runtime.go
backend/internal/database/testenv.go
backend/internal/database/testenv_test.go
backend/internal/platform/agreements.go
backend/internal/platform/agreements_idempotency_test.go
backend/internal/platform/agreements_test.go
backend/internal/platform/ai.go
backend/internal/platform/ai_artifacts.go
backend/internal/platform/ai_cloud.go
backend/internal/platform/ai_cloud_postgres_test.go
backend/internal/platform/ai_documents.go
backend/internal/platform/ai_live_postgres_test.go
backend/internal/platform/ai_postgres_test.go
backend/internal/platform/ai_private.go
backend/internal/platform/ai_private_postgres_test.go
backend/internal/platform/limits.go
backend/internal/platform/phase3.go
backend/internal/platform/phase3_amendment_closure_postgres_test.go
backend/internal/platform/phase3_history_report_postgres_test.go
backend/internal/platform/phase3_postgres_test.go
backend/internal/platform/phase3_test.go
backend/internal/platform/runtime_postgres_test.go
backend/internal/platform/server.go
backend/internal/platform/server_test.go
backend/internal/storage/storage.go
backend/internal/storage/storage_test.go
backend/production.env.example
backend/requirements-production.txt
compose.test.yaml
evidence/phase-4/phase-4a1-benchmark.json
frontend/next.config.ts
frontend/package-lock.json
frontend/production.env.example
frontend/src/app/agreements/[id]/page.test.tsx
frontend/src/app/agreements/[id]/page.tsx
frontend/src/app/auth/callback/page.test.tsx
frontend/src/app/auth/callback/page.tsx
frontend/src/app/auth/recover/page.tsx
frontend/src/app/dashboard/page.test.tsx
frontend/src/app/dashboard/page.tsx
frontend/src/app/globals.css
frontend/src/app/invites/page.tsx
frontend/src/app/login/page.tsx
frontend/src/components/ai-extraction-panel.module.css
frontend/src/components/ai-extraction-panel.test.tsx
frontend/src/components/ai-extraction-panel.tsx
frontend/src/components/ai-suggestion-review.tsx
frontend/src/components/execution-panel.test.tsx
frontend/src/components/execution-panel.tsx
frontend/src/components/navigation.test.tsx
frontend/src/components/navigation.tsx
frontend/src/components/private-ai-workspace.test.tsx
frontend/src/components/private-ai-workspace.tsx
frontend/src/lib/api.test.ts
frontend/src/lib/api.ts
frontend/src/lib/supabase.ts
frontend/vercel.json
render.yaml
scripts/dev.ps1
scripts/h2a-recovery.ps1
scripts/hosted-migration-checks.sql
scripts/phase3-hosted-bundle.sql
scripts/phase3-hosted-target-check.ps1
scripts/phase4b-hosted-bundle.sql
scripts/postgres-test-init.sql
scripts/postgres-test.ps1
scripts/production-runtime-role.sql
```

### `docs: capture product contracts and historical verification`

Current product and phase documentation, dated evidence and both sets of agent instructions. 59 paths.

```text
AGENTS.md
README.md
backend/README.md
docs/02-architecture.md
docs/04-data.md
docs/05-api.md
docs/06-ai.md
docs/08-delivery.md
docs/10-deployment.md
docs/12-phase-1.md
docs/13-local-development.md
docs/14-phase-4.md
docs/15-phase-4a.md
docs/16-phase-4b.md
docs/16-phase-4c-byok.md
docs/17-production-deployment.md
docs/phase-4/api-data.md
docs/phase-4/architecture.md
docs/phase-4/implementation.md
docs/phase-4/risks.md
docs/phase-4/security-tests.md
evidence/README.md
evidence/decision-log.md
evidence/final-verification-backlog.md
evidence/hosted-integration/hosted-supabase-migration-and-e2e.md
evidence/model-usage-log.md
evidence/phase-1/README.md
evidence/phase-1/acceptance-follow-up.md
evidence/phase-1/auth-acceptance.md
evidence/phase-1/db-connectivity-follow-up.md
evidence/phase-1/mvp-follow-up.md
evidence/phase-2/README.md
evidence/phase-2/acceptance-follow-up.md
evidence/phase-3/README.md
evidence/phase-3/docker-postgres-verification.md
evidence/phase-3/h2a-closure-verification.md
evidence/phase-3/hosted-migration-readiness.md
evidence/phase-3/operator-backup-recovery.md
evidence/phase-4/README.md
evidence/phase-4/baseline.md
evidence/phase-4/phase-4a1-browser-desktop.png
evidence/phase-4/phase-4a1-browser-narrow.png
evidence/phase-4/phase-4a1-browser-results.json
evidence/phase-4/phase-4a1-browser-verification.md
evidence/phase-4/phase-4a1-live-results.jsonl
evidence/phase-4/phase-4a1-live-verification.md
evidence/phase-4/phase-4b-browser-desktop.png
evidence/phase-4/phase-4b-browser-narrow.png
evidence/phase-4/phase-4b-browser-results.json
evidence/phase-4/phase-4b-security-remediation.md
evidence/phase-4/phase-4b-verification.md
evidence/phase-4c/hosted-acceptance.md
evidence/phase-4c/implementation-and-verification.md
evidence/phase-5/deployment-readiness.md
evidence/phase-5/release-baseline-capture.md
evidence/risk-register.md
evidence/traceability-matrix.md
frontend/AGENTS.md
frontend/README.md
```

## Existing tracked paths to retain without staging

44 unchanged paths. The two public-hold reports are identified above.

```text
backend/go.sum
backend/internal/audit/chain_test.go
backend/internal/auth/auth.go
backend/internal/auth/auth_test.go
backend/internal/authorization/authorization.go
backend/internal/authorization/authorization_test.go
backend/internal/canonical/agreement.go
backend/internal/canonical/agreement_test.go
backend/internal/database/migrations/0001_foundation.sql
backend/internal/idempotency/idempotency.go
backend/internal/idempotency/idempotency_test.go
docs/01-product.md
docs/03-workflows.md
docs/07-security-tests.md
docs/09-evidence.md
docs/11-phase-0.md
evidence/phase-0/feasibility.md
evidence/phase-1/browser-verification.md
evidence/phase-1/command-log.md
evidence/phase-1/database-verification.md
evidence/phase-1/implementation-summary.md
evidence/phase-1/known-blockers.md
evidence/phase-1/mermaid-validation.md
evidence/phase-1/repository-inventory.md
evidence/phase-1/security-verification.md
evidence/phase-1/test-results.md
frontend/.env.example
frontend/eslint.config.mjs
frontend/next-env.d.ts
frontend/package.json
frontend/src/app/layout.tsx
frontend/src/app/page.tsx
frontend/src/app/register/page.tsx
frontend/src/components/auth-form.test.tsx
frontend/src/components/auth-form.tsx
frontend/src/components/auth-provider.test.tsx
frontend/src/components/auth-provider.tsx
frontend/src/test/setup.ts
frontend/tsconfig.json
frontend/vitest.config.mts
scripts/check-secrets.mjs
tools/mermaid/package-lock.json
tools/mermaid/package.json
tools/mermaid/validate.mjs
```

## Explicit exclusions

| Paths or rules | Reason |
|---|---|
| `.agents/skills/` | 105 installed third-party files, including 40 previously ignored UI skill data files. Keep locally. The metadata-only `skills-lock.json` records three upstream repositories, upstream paths and content fingerprints. It has no pinned commit, so it is provenance rather than an exact reinstall lock. |
| `backend/.env`, `frontend/.env`, `frontend/.env.local`, `.test-postgres.env`, `.test-postgres17.env` | Local credentials. The same existing ignore rules cover other private `.env` variants and retain checked-in example templates. |
| `private/`, `backend/private/`, `.h2a-private-key/` | Operator harnesses, private data and recovery material, logs and other machine-local files. Retain the local originals under operator control. |
| `frontend/node_modules/`, `tools/mermaid/node_modules/`, `frontend/.next/`, `frontend/tsconfig.tsbuildinfo` | Installed dependencies and generated outputs. Lockfiles, framework configuration and the currently tracked Next.js type declaration are retained. |
| `backend/.phase4a1-browser/`, `frontend/src/app/invites/[token]/` | Empty local directories. No tracked files. |
| `.git/` and the existing log, data, upload, model, editor and build ignore patterns | Repository metadata and machine-local artifacts. Existing Git history stays in its original local repository. |

Local projection after the three approved commits is **202 tracked files**. That count includes the two existing reports with a public hold. A publication-ready history and its final contents depend on the developer's privacy decision.
