# Phase 4C · Bring your own cloud AI key

Phase 4C adds Google Gemini and OpenAI to the private AI workspace. Each member chooses a personal processing mode. Manual editing is the default and Ollama still runs through the existing trusted loopback adapter. The adapters support cited extraction from private TXT or PDF excerpts and cited drafting from a requirements brief. Users review the suggestions before copying fields, saving a draft or sharing a projection. The agreement workflow continues to require two approvals of the same immutable version and content hash.

## Implementation inventory

| Component | Phase 4C change |
|---|---|
| `ai.Provider`, Ollama adapter, line selection and citation validation | Reuse structured line selection, deterministic field grounding and read-only model output. Add two fixed-endpoint HTTPS adapters. |
| Private TXT/PDF documents, runs, artifacts and sharing | Reuse ownership checks, existing tables, private Storage and explicit sharing. Add provider provenance to the history response. |
| Personal preferences | Extend the provider allowlist. Each cloud provider maps to one allowed model, so the preference determines the model. A preference revision invalidates a pending cloud preview when the actor changes provider. |
| Preview and confirmation | Reuse the two-minute, one-shot preview. Bind provider, model, operation, exact normalized text hash, document identity/hash, page/range, requester, agreement and consent revisions. |
| Consent and dispatch quota | Record each party's provider-specific grant and current disclosure version. Serialize grant changes and admission by agreement/provider. Record a durable per-user quota across providers and agreements. |
| Workspace | Add processing mode, provider and model selectors, a masked key field, permission status, exact preview and confirmation, metadata probe, cancel control and sanitized errors. |

## Provider contracts

| Mode | Allowlisted model | Transport and authentication |
|---|---|---|
| Manual editing | — | Existing agreement editor |
| Local Ollama | Server-configured installed local tag | Existing loopback transport and cloud-disabled status check |
| Google Gemini BYOK | `gemini-3.5-flash-lite` | `generativelanguage.googleapis.com/v1beta/models/{model}:generateContent`, `x-goog-api-key`, JSON schema output |
| OpenAI BYOK | `gpt-5.4-mini-2026-03-17` | `api.openai.com/v1/chat/completions`, bearer authentication, strict JSON schema with `store:false` |

The connection check retrieves the selected model's metadata from the provider's fixed Models API. It sends the requester's key through provider authentication and has no document payload or generation request. Metadata access alone establishes connectivity and read permission. Provider account eligibility, inference permissions, quotas and billing still determine whether generation succeeds. [Gemini model](https://aistudio.google.com/docs/models/gemini-3.5-flash-lite) · [Gemini content API](https://aistudio.google.com/api-reference/generate-content/generate-content) · [Gemini Models API](https://aistudio.google.com/api-reference/models) · [OpenAI model](https://developers.openai.com/api/docs/models/gpt-5.4-mini) · [OpenAI Chat Completions](https://developers.openai.com/api/reference/resources/chat) · [OpenAI Models API](https://developers.openai.com/api/reference/resources/models)

The cloud prompt contains the normalized excerpt, a fixed source label, a content digest, candidate line numbers and operation instructions. The model returns line selections. The server reconstructs source-backed values and original citation offsets. Provider requests have a 2,400 UTF-8-byte source limit, a 32 KiB serialized request cap, a 64 KiB response cap and a 1,024 output-token budget. The API accepts six cloud admissions or metadata checks per user per one-minute window. One cloud inference per process is admitted at a time, and the shared outbound transport permits four simultaneous requests per process. Invalid keys and models return 422, missing bilateral consent returns 403, stale preview or duplicate admission returns 409, and throttles return 429. Provider refusals, timeouts and malformed or unverifiable responses use sanitized errors. The Go transport rejects redirects, passes request cancellation and has no automatic inference retry or provider switch.

## Credentials and consent

The masked field holds the key in the browser DOM while the private workspace is open. Clearing the field, changing provider, leaving the workspace, signing out, changing account and page exit discard the app's reference. Only a confirmed run or an explicitly requested connection check sends the key in a private JSON request body to the Go API. The frontend allows HTTPS and makes an exception for loopback-to-loopback development HTTP. It rejects redirects. The API uses the key transiently in the selected provider's authentication header and excludes it from prompts, responses, PostgreSQL, Storage, audit events and logs. Application code does not guarantee memory zeroization. JavaScript and Go may retain copies until garbage collection. A privileged debugger, browser extension or local compromise can observe in-memory values. Production ingress must avoid body/header capture and require HTTPS.

Both agreement parties grant permission for each provider, and the requester separately confirms the exact run after seeing the provider, model, purpose and text. External provider terms govern billing and data handling. PromiseLedger does not assert zero retention. Revocation committed before admission prevents dispatch. The API makes a final authorization check before contacting the provider. Revocation while processing prevents a result from being saved after the final authorization check. A request already sent cannot be recalled and cancellation may still incur provider charges. The authorization and persistence transaction is the result cutoff. Earlier completed artifacts retain the existing private history and sharing rules. [Gemini API terms](https://ai.google.dev/gemini-api/terms) · [OpenAI API data controls](https://developers.openai.com/api/docs/guides/your-data)

Bilateral provider permission also applies to an exclusively private document attached to the agreement. The grant allows use of the provider for that agreement. Document content and history stay owner-scoped under the ordinary rules, and disclosure to the provider still requires the owner’s exact one-time confirmation. [Hosted consent verification](../evidence/phase-4c/hosted-acceptance.md#consent-scope)

```mermaid
sequenceDiagram
    actor A as Requester
    actor B as Counterparty
    participant API as PromiseLedger Go API
    participant DB as PostgreSQL
    participant P as Selected cloud provider
    A->>API: Grant permission for provider
    B->>API: Independently grant permission for provider
    API->>DB: Record individual grant revisions
    A->>API: Preview provider, model, operation and source
    API->>DB: Check membership, ownership and both grants
    API-->>A: Exact normalized excerpt and expiring preview
    A->>API: Confirm preview with request-only key
    API->>DB: Recheck, consume quota and commit one-shot admission
    API->>DB: Recheck permissions before dispatch
    API->>P: Send the approved excerpt and authenticate with the requester's key
    P-->>API: Structured line selections
    API->>API: Reconstruct and validate grounded suggestions
    API->>DB: Recheck permissions and persist authorized result privately
    API-->>A: Cited result or sanitized error
```

## Configuration and operator verification

1. Use the existing synthetic development project, matching `AI_PRIVATE_HOSTED_PROJECT_REF` and `verify-full` Session Pooler connection. Use `APP_ENV=development`, `APP_MODE=local` and `AI_PRIVATE_ENABLED=true`. The API listens on loopback. Ollama uses its existing server configuration and requires disabled cloud features.
2. Leave `AI_BYOK_ENABLED=false` until the target has migration `0004` and enabling BYOK is authorized. For a disposable fixture or the separately approved hosted target, set it to `true`. `AI_BYOK_TIMEOUT_SECONDS` defaults to 12 and accepts 1–45. The API request deadline also applies. Public activation is a separate deployment gate.
3. Run `./scripts/postgres-test.ps1 -Action Test` to rehearse fresh installation and the upgrade from `0003` in disposable Docker PostgreSQL. Fixture tests use dummy credentials. Use `npm run test` from `frontend` for workspace behavior.
4. For each live provider, use separate synthetic browser accounts and the key owner’s authorized provider project. The operator enters the key directly in the masked local workspace field. Keep keys out of chat, shell arguments, environment files, screenshots and traces. Read the selected model's metadata with **Check provider connection**. Both parties must allow that specific provider. Preview a small synthetic excerpt, confirm one request and verify the cited result, private history and selective sharing. Repeat the other operation with the other party's own key. Remove each key and sign out after verification.

### Hosted migration procedure

Migration [0004](../backend/internal/database/migrations/0004_phase4c_byok.sql) extends the provider checks and adds consent and quota relations with forced RLS and explicit browser-role revocations. It adds no credential fields. The developer authorized the migration to the synthetic hosted project on 2026-12-14. The operator verified the Session Pooler target and `verify-full`, saved a current encrypted backup, and applied the original migration with the reviewed hosted transaction pattern. The wrapper revoked Supabase default service-role grants on the two new relations in the same transaction. Keep the accepted synthetic recovery and runtime-role/TLS limits documented. [Verified TLS and release gates](10-deployment.md) · [Hosted Phase 4C acceptance](../evidence/phase-4c/hosted-acceptance.md)
