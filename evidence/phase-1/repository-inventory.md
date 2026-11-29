# Repository inventory

## Before Phase 1

The working tree was clean on `main`. It contained the Foundation v1.2 documentation baseline and Phase 0 evidence, with three existing local documentation commits. There was no application code, dependency manifest, executable migration, CI workflow, Phase 1 evidence folder or remote repository configured for this task. Phase 0 commits were preserved.

Root files: `AGENTS.md`, `README.md`, `.gitignore`; docs: `docs/01-product.md` through `docs/11-phase-0.md`; evidence: root index/logs/traceability/risk and `evidence/phase-0/feasibility.md`.

## After Phase 1 work

Added/updated: `.github/workflows/ci.yml`; `backend/` Go module, API bootstrap, config/auth/authorization/database/audit/canonical/idempotency/platform/storage packages, one embedded foundation migration and unit/integration tests; `frontend/` Next.js/TypeScript app, lockfile, tests and env example; `scripts/dev.ps1`, `scripts/check-secrets.mjs`; pinned `tools/mermaid/` validator; `docs/12-phase-1.md`, `docs/13-local-development.md`; and this evidence directory. Existing Foundation docs and evidence were refined to match the implementation boundary and actual results.

Ignored local `backend/.env` and `frontend/.env` files were present. `git check-ignore` confirmed both are ignored; `git ls-files --error-unmatch` confirmed neither is tracked. Their values were not copied to this inventory or evidence. Dependency directories and generated build outputs are ignored. No remote repository, deployment or Phase 2 code was created.

The local Git identity was configured and left unchanged; branch is `feature/phase-1-foundation`. Local commits: `0ccf932 docs: record Phase 1 foundation and verification`; `a94a32e feat: establish PromiseLedger Phase 1 foundation`. Both Phase 0 commits remain ancestors and were not rewritten.
