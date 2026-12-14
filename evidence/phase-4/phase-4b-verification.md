# Phase 4B private input verification

**2026-12-12 hosted follow-up.** Hosted migration `0003` committed after Phase 3 verification. Effective table and column privileges were checked on all hosted private AI tables. See the separate hosted record for actual application, Auth, Storage and local Ollama results. This file preserves the prior isolated verification. [Hosted integration evidence](../hosted-integration/hosted-supabase-migration-and-e2e.md)

**2026-12-10 · PHASE 4B IMPLEMENTED — VERIFICATION PENDING**

The developer authorized the original 4B milestone. The checked-out baseline was HEAD `85380e6` with the existing Phase 2–4A working tree. The implementation added private TXT and static text PDF import, confirmed local Ollama extraction and grounded draft generation, requester-only history, and explicit sharing. Phase 4C and later remain separately gated. [ADR-21](../../docs/architecture.md#adr-21--phase-4b-private-source-and-sharing-boundaries-2026-12-10) · [Plan and API contracts](../../docs/ai-governance.md#private-source-import)

## Local PostgreSQL and Go

Ran `./scripts/postgres-test.ps1 -Action Test` with process-local `GOFLAGS=-json` and the pinned isolated PDF interpreter selected through `PROMISELEDGER_TEST_PDF_PYTHON`. The script ran the fresh and upgrade scenarios and the full Go suite on PostgreSQL 17.12, recording **164 named passes, 0 failures and 7 skips** across the three Go invocations. Four skips represent complementary migrations that ran separately. The hosted read-only check and opt-in Phase 4A.1 and Phase 4B live suites were excluded from the regression run. Phase 4B live verification passed separately.

The new database-backed fixture exercised both members, an outsider and no bearer token. It checked both directions of owner isolation at the API, and verified the restricted database role could not read the other member's documents, run or artifact. Upload replay returned the original ID without another object. Confirmed run replay returned the original result without another provider call. Denied preview and run requests produced zero fixture dispatches. Three fixture dispatches covered the permitted document extraction, brief and malformed result. The share preview made no shared record. Confirming it allowed the counterparty to see the selected description and preserved the other fields, quotes, source and private history as owner-only. All 15 domain fingerprints matched before and after extraction and share. Upload, document deletion and private metadata writes were asserted separately.

The parser fixtures covered UTF-8 normalization, empty and unsupported input, misleading type/extension, control characters, file and extracted-text limits, valid text PDF, malformed PDF, a PDF with no extractable text and a PDF declaring an active action. Original private downloads used a 60-second signed fixture URL. The test matrix reused the Phase 4A exact-citation, wrong-source, refusal, timeout, malformed, redirect and oversized-response tests. `go vet ./...` and `go build ./...` passed.

## Live local Ollama

Ran `go test -json -count=1 ./internal/platform -run '^TestPhase4BPrivateWorkspaceLiveOllama$'` with `PROMISELEDGER_TEST_PHASE4B_LIVE=1` and the isolated DB URL. Local `qwen2.5:3b`, short model ID `357c53fb659c`, ran with cloud disabled. The passing run extracted one cited term from the TXT import in **2,477 ms**, then generated one cited term from the brief in **2,238 ms** with amount and date unset. The full live test recorded **1 passed, 0 failed, 0 skipped**. An earlier successful HTTP draft response returned no expected term and failed the assertion. A dedicated generation instruction clarified how to select explicitly labelled deliverables. The existing local inference deadline remains 12 seconds.

## Authenticated browser verification

Ran `node private/phase4b-browser.cjs` with Microsoft Edge 158, Playwright Core 1.61.1, isolated Supabase Auth v2.196.0 and three synthetic accounts. The browser matrix used the ordinary Next.js sign-in, ordinary Go membership and approval flows, PostgreSQL 17.12, private Storage HTTP fixture and real loopback Ollama. The fixture checked service-only raw object access and signed attachment issuance and retrieval. This establishes the app's Storage contract and authorization. Supabase Storage service behavior was outside this local run.

| Viewport | Import and live result | Observed checks |
|---|---|---|
| 1440 × 1000 | TXT, 4 exact citations, 2,309 ms | 7 private-resource denials, original download, selective copy, confirmation and narrow share projection, no horizontal overflow |
| 390 × 844 | PDF page 1, 1 exact citation, 2,671 ms | The opposite member imported and shared, 7 private-resource denials, original download, selective copy and no horizontal overflow |

The browser generated a private draft from a brief with unsupported fields unset. Switching accounts and agreements cleared transient documents and review state. Manual save and proposal succeeded in manual mode. The first approval left the agreement inactive. The second approved the identical version and content hash, activating it. The first browser attempt lacked the local Go Auth publishable-key setting for email-bound invitation verification. The successful reruns supplied that setting. The API, Next.js browser instance and restarted local Auth container were stopped after verification. [Machine-readable results](phase-4b-browser-results.json) · [Desktop capture](phase-4b-browser-desktop.png) · [Narrow capture](phase-4b-browser-narrow.png)

## Frontend and repository checks

`npm run typecheck`, `npm run lint`, `npm run test` and `npm run build` passed. Vitest recorded **16 passed, 0 failed, 0 skipped** across 8 files. The first lint run flagged a React effect. Moving the async refresh into a promise callback cleared it. `node scripts/check-secrets.mjs` and `git -c core.safecrlf=false diff --check` passed.

The first sandboxed Go run could not reach its loopback fixture and recorded zero dispatches. The approved isolated rerun used the existing local Docker test harness. An early integration run returned an upload error because replay metadata was a JSON scalar. The existing idempotency store requires a JSON object. The corrected handler writes only an object containing the private document ID. No historical tests were disabled.

## Dependency security and open verification

- `govulncheck ./...` exited 1 and reported **48 reachable Go standard-library advisories** on Go 1.25.0, plus 8 package and 5 module findings without a reported call path. The findings include HTTP server cases relevant to a new upload route. [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859)
- `npm audit --json` exited 1 and reported **one low** transitive `minimatch` advisory. It reported zero moderate, high or critical vulnerabilities. [GHSA-3924-r96c-gp9w](https://github.com/advisories/GHSA-3924-r96c-gp9w)
- `Invoke-RestMethod https://pypi.org/pypi/pypdf/7.3.1/json` returned **zero** published vulnerabilities under that release's PyPI metadata. Initial private-environment DNS failures were resolved by approved network reruns.

The Go security gate remains open. The repository's pinned Go and frontend dependency baseline was retained. Phase 4A's cold timeout and limited natural-language amount and date grounding remain. Phase 3 hosted acceptance remains open. Phase 4B was exercised with synthetic data on isolated local services. See the [verification backlog](../final-verification-backlog.md) and the [Codex usage record](../model-usage-log.md).

**2026-12-12 follow-up.** The dependency findings above record the December 10 checkpoint. A fresh baseline reported 53 unique reachable Go issues. The Go 1.26.12 Windows and Linux scans and the frontend audit are clean. Local regressions, both authenticated browser viewports and the unchanged live Ollama retry passed. The first live attempt returned an empty draft. [Remediation and local acceptance recommendation](phase-4b-security-remediation.md)

## Changed files

- New backend files are `internal/ai/documents.go`, `internal/ai/documents_test.go`, `internal/ai/pdf_text.py`, `internal/database/migrations/0003_phase4b_private_ai.sql`, and `internal/platform/ai_artifacts.go`, `ai_documents.go`, `ai_private.go` and `ai_private_postgres_test.go`.
- Backend changes extend `backend/.env.example`, `cmd/api/main.go`, `internal/ai/{extraction,ollama,preview}.go`, `internal/config/{config,config_test}.go`, `internal/database/phase3_migrations_test.go`, `internal/platform/{ai,server}.go` and `internal/storage/storage.go`.
- Frontend changes add `private-ai-workspace.tsx` and `ai-suggestion-review.tsx`, and extend the agreement page, extraction panel and CSS, and multipart API client.
- Documentation changes cover `AGENTS.md`, `README.md`, `docs/{02-architecture,04-data,05-api,08-delivery,16-phase-4b}.md` and the existing decision, verification and model-usage records. The new Phase 4B evidence comprises this record, the sanitized browser JSON and the two browser captures.
