# Phase 4C implementation and verification

**2026-12-12 · Synthetic development**

**PHASE 4C IMPLEMENTED — LIVE PROVIDER OR HOSTED VERIFICATION PENDING**

The private workspace supports manual editing, loopback Ollama and request-only Gemini and OpenAI BYOK. Cloud inference starts disabled. Each agreement party controls their own preference and provider permission. A confirmed run uses only the requester-supplied credential. Local and cloud suggestions share source grounding, private history and selective sharing. Explicit saves and same-hash bilateral approval remain in the deterministic agreement workflow.

## Entry inventory and scope decisions

The existing working tree contained Phase 2 through 4B implementation, evidence and hosted cutover files. Git history and the current working tree were reviewed together. The Phase 4C change extends existing files in place. The earlier delivery proposal split Gemini into a second milestone and the hosted Phase 4B gate rejected BYOK. The developer's later request authorizes both adapters from the loopback development app, with hosted `0004` subject to separate approval. The request-only lifecycle agrees with ADR-09. Bilateral scope and the committed admission cutoff follow ADR-12 and ADR-20.

Reused `ai.Provider`, the loopback gate, bounded line selection, strict JSON and citation validation, document ownership and parser, expiry-bound previews, personal preferences, run reservation, private artifacts, sharing and draft editor components. Added the two HTTP adapters and metadata checks, provider selection and consent binding, revocable consent, shared per-user quota, transient browser key control and safe transport handling. [Implementation and ADR](../../docs/ai-governance.md)

## Provider verification

| Provider | Automated contract and application checks | Live verification |
|---|---|---|
| Manual | Default for a new user. Existing save, proposal and bilateral approval suites pass. | Hosted manual save and same-hash activation passed in Edge. |
| Local Ollama · `qwen2.5:3b` | Existing loopback-only fixtures pass. The disabled/local provider path reaches no cloud adapter. | Hosted-data TXT/PDF extraction passed in 6,586 ms and 6,597 ms. Cited brief generation passed in 5,483 ms. Ollama reported cloud disabled. |
| Google Gemini · `gemini-3.5-flash-lite` | Loopback HTTP fixtures cover both operations, the metadata check and failure taxonomy. Go/PostgreSQL and isolated Edge verified permissions and the exact-preview workflow. | Pending. No developer-provided key was available for this run. |
| OpenAI · `gpt-5.4-mini-2026-03-17` | Same contract and isolated workspace coverage, including strict structured output, bearer header and `store:false`. | Pending. No developer-provided key was available for this run. |

The initial hosted rerun stopped at a 404 preloading the approved Ollama tag. `ollama list` showed an empty cache. `ollama pull qwen2.5:3b` restored the tag and verified the digest. The next run completed the hosted workflow. Neither provider received a live BYOK request or document. Official model and REST references are linked from the provider contract. [Provider contracts](../../docs/ai-governance.md#provider-contracts)

## Focused security review

| Boundary | Observed result |
|---|---|
| Credential lifecycle | Transport fixtures used two distinct dummy keys in provider authentication headers. No key appeared in a provider request body or URL. The PostgreSQL integration asserted that the keys were absent from preferences, consent, quotas, run metadata, artifacts, responses and captured logs. Frontend tests checked clearing, provider and account change, logout/unmount, page exit and HTTPS/redirect enforcement. Edge additionally checked clear/reload and absence from localStorage, sessionStorage and cookies. |
| Outbound access and resource use | Fixed model endpoints, no environment proxy or redirects, bounded source/request/response, four outbound slots and one admitted cloud inference per process, a shared per-user database quota, one-shot preview and durable admission. Fixture responses covered invalid keys, rate limits, timeouts, cancellation, malformed or oversized output, refusals, unsupported models and hostile error strings. |
| Consent and authorization | Missing confirmation, incomplete grants, edited source, model/provider changes, revoke/regrant, unauthorized document access, and cloud-disabled requests did not dispatch. Consent revocation and counterparty membership removal during inference prevented result persistence and delivery. Different parties could select different providers, and neither party could read the other's private run. Unrelated users were denied. |
| Source grounding and agreement integrity | The cloud provider could select eligible lines only. Go reconstructed cited values, rejected unverifiable output and wrote through the private artifact path. The integration checked domain rows for unintended mutation and guarded the selected sharing projection. The hosted browser verified selected-field copy, explicit sharing, manual save and matching-hash activation. |
| Deployment and runtime limits | `0004` adds provider and revision metadata, bilateral consent and quota state. Isolated fresh and upgrade tests passed, including preservation of prior Ollama rows and effective browser table and column privilege denials under simulated Supabase default grants. Actual hosted privileges for the new objects are pending. Hosted Supabase remains at `0003`. The accepted recovery point, owner runtime and pooler-to-database TLS limitations still apply. |

Application logs emit the request path and sanitized outcomes. The browser and Go runtimes provide no guaranteed zeroization. Provider policy governs data handling and billing. Revocation or cancellation does not recall a request already sent.

## Commands and observed outcomes

| Verification | Result |
|---|---|
| `./scripts/postgres-test.ps1 -Action Test` with `GOFLAGS=-json` and isolated `PROMISELEDGER_TEST_PDF_PYTHON` | 207 named Go pass events, 0 failures, 7 skips across the fresh-install, populated upgrade and full Docker PostgreSQL 17.12 runs. The seven skips were four scenario-selector skips, one optional Phase 2 hosted read-only fixture, and two opt-in Ollama Go checkpoints. Live Ollama was exercised separately through the hosted-data browser. |
| `go mod verify`, `go vet ./...`, `go build ./...` | Passed. |
| `govulncheck ./...` | Passed with no findings. |
| `npm run typecheck`, `npm run lint`, `npm run test`, `npm run build` in `frontend` | Passed. Vitest reported 19 tests in 9 files. |
| `npm audit --json` | Zero vulnerabilities. |
| `node private/phase4c-browser.cjs` | Edge 158.0.4370.61 with isolated Go, PostgreSQL and Auth. Desktop 1440 × 1000 and mobile 375 × 812 plus 812 × 375 landscape. Keyboard consent and dispatch, labeled password fields, focus on exact preview, no horizontal overflow, independent preferences, persisted bilateral grants and real server preview passed. The metadata and inference responses were intercepted using synthetic fixtures. |
| `node private/phase4c-hosted-browser.cjs` | Edge 158.0.4370.61 with local Go/Next.js and hosted Supabase Auth, PostgreSQL and private Storage. Three controlled synthetic identities, agreement and execution flows, private Storage checks, TXT/PDF exact citations, private brief and history, selective copy/share, same-hash approval and unrelated-user denial passed. Signed URL returned 400 after expiry. Eight scoped integrity assertions passed after API restart. BYOK remained disabled. |
| `npm run validate` in `tools/mermaid` | 23 diagrams rendered, 0 failures. |
| `node scripts/check-secrets.mjs`, `git -c core.safecrlf=false diff --check` | Passed. |

The browser harnesses are ignored local test files. Evidence includes observations only and omits synthetic login details, tokens and provider credentials. Hosted integration created synthetic application data through normal flows. Automated destructive tests used the isolated PostgreSQL test databases.

## Changed files

- **Provider and workspace service** · `backend/internal/ai/{cloud.go,cloud_test.go,extraction.go,preview.go}` and `backend/internal/platform/{ai.go,ai_cloud.go,ai_cloud_postgres_test.go,ai_documents.go,ai_private.go,server.go}`
- **Configuration and database** · `backend/.env.example`, `backend/internal/config/{config.go,config_test.go}`, `backend/internal/database/{database.go,phase3_migrations_test.go,migrations/0004_phase4c_byok.sql}`
- **Frontend** · `frontend/src/components/{ai-extraction-panel.module.css,ai-extraction-panel.tsx,ai-suggestion-review.tsx,private-ai-workspace.tsx,private-ai-workspace.test.tsx}`, `frontend/src/lib/{api.ts,api.test.ts}`
- **Guides and evidence** · `AGENTS.md`, `README.md`, `backend/README.md`, `frontend/README.md`, `docs/{02-architecture,04-data,05-api,06-ai,08-delivery,10-deployment,13-local-development,16-phase-4c-byok}.md`, `docs/phase-4/implementation.md`, `evidence/{README,decision-log,model-usage-log,risk-register}.md` and this report

## Remaining acceptance gates

Obtain separate authorization for hosted migration `0004`, verify its effective hosted grants and preserved records, then run one synthetic smoke for each live provider using the key owner's masked local workspace input. Leave public deployment, restricted runtime identity, independent recovery and end-to-end deployment TLS in the separate release gate. [Live operator verification](../../docs/development.md#byok-verification) · [Migration procedure](../../docs/deployment.md#database-and-tls)
