# AI governance

Phase 4C adds Google Gemini and OpenAI to the private AI workspace. Each member chooses a personal processing mode. Manual editing is the default and Ollama still runs through the existing trusted loopback adapter. The adapters support cited extraction from private TXT or PDF excerpts and cited drafting from a requirements brief. Users review the suggestions before copying fields, saving a draft or sharing a projection. The agreement workflow continues to require two approvals of the same immutable version and content hash.


## Local Ollama

Local inference is development-only. The server uses an installed, configured tag on the fixed loopback address (`qwen2.5:3b` was used in recorded verification). Go checks Ollama's cloud-disabled status using a source-free request before sending anything. The status request has a two-second cap and the total Ollama deadline is 12 seconds. The AI source limit is 2,400 UTF-8 bytes; the candidate JSON limit is 24 KiB and the response envelope limit is 64 KiB. One local inference slot is available per process. The paste fallback is development-only and returns suggestions without private run persistence. [Setup](development.md#local-ai-and-pdf-setup) · [HTTP contract](api-reference.md#development-only-paste-fallback)

Use a blank line between commitments. The server grounds `Acceptance:`, `Amount: INR …` and `Due: …Z` lines in the paragraph containing the selected description. Review copied terms and supply verified missing fields before proposing.

```text
Deliverable: Publish the synthetic catalogue
Acceptance: The catalogue opens from the sample dashboard
Amount: INR 1250.00
Due: 2027-01-05T12:00:00Z
```

## Private source import

The private workspace accepts a single UTF-8 TXT or static text PDF up to 10 MiB. Canonical text is capped at 64 KiB and PDFs at 100 pages. Scanned, encrypted, malformed and interactive PDFs are unsupported. The Go API validates filenames and media, saves originals under generated private object keys and verifies the original length and SHA-256 before parsing and excerpt selection. Membership and uploader ownership guard imports, original downloads and extracted text. Document downloads use 60-second attachment URLs. [Storage access](security.md#private-storage-and-authorization)

PDF extraction uses an isolated-mode Python process with a reduced environment, bounded stdout and parser limits on streams, operations and page traversal. It has one process-wide slot, a four-second deadline and a 256 MiB address-space cap on supported POSIX systems. Windows uses the parser work, input, output and deadline bounds. An unavailable or mismatched parser leaves TXT and manual editing available. [Parser setup](development.md#local-ai-and-pdf-setup) · [pypdf security limits](https://pypdf.readthedocs.io/en/stable/user/security.html)

## Source grounding and human review

Treat every source and provider response as untrusted data. The model gets a bounded excerpt or brief and returns structured line selections. The Go adapter reconstructs suggested values and checks exact normalized text, digest and line positions. Canonical text is UTF-8 with LF newlines and NFC normalization. Citations identify the source, SHA-256, PDF page when applicable, exact quote and zero-based Unicode scalar offsets with an exclusive end. Unsupported or conflicting fields stay unset or require manual review.

Preview shows the exact normalized source and reserves an opaque ID for two minutes. The reservation binds actor, agreement, operation, source digest and selection, provider and model, plus cloud preference and consent revisions where applicable. At most 128 reservations are kept in memory and only the latest preview for an actor/agreement may be used. Confirm separately to consume the reservation once. Changed, expired, consumed or mismatched previews require a fresh preview. After a provider failure, create a new preview or continue editing manually. The provider has no database credentials or tools. Human review and explicit copying precede draft save and proposal, and the ordinary two-party hash-bound approval remains authoritative.


## Provider contracts

| Mode | Allowlisted model | Transport and authentication |
|---|---|---|
| Manual editing | — | Existing agreement editor |
| Local Ollama | Server-configured installed local tag | Existing loopback transport and cloud-disabled status check |
| Google Gemini BYOK | `gemini-3.5-flash-lite` | `generativelanguage.googleapis.com/v1beta/models/{model}:generateContent`, `x-goog-api-key`, JSON schema output |
| OpenAI BYOK | `gpt-5.4-mini-2026-03-17` | `api.openai.com/v1/chat/completions`, bearer authentication, strict JSON schema with `store:false` |

The connection check retrieves the selected model's metadata from the provider's fixed Models API. It sends the requester's key through provider authentication and has no document payload or generation request. Metadata access alone establishes connectivity and read permission. Provider account eligibility, inference permissions, quotas and billing still determine whether generation succeeds. [Gemini model](https://aistudio.google.com/docs/models/gemini-3.5-flash-lite) · [Gemini content API](https://aistudio.google.com/api-reference/generate-content/generate-content) · [Gemini Models API](https://aistudio.google.com/api-reference/models) · [OpenAI model](https://developers.openai.com/api/docs/models/gpt-5.4-mini) · [OpenAI Chat Completions](https://developers.openai.com/api/reference/resources/chat) · [OpenAI Models API](https://developers.openai.com/api/reference/resources/models)

The cloud prompt contains the normalized excerpt, a fixed source label, a content digest, candidate line numbers and operation instructions. The model returns line selections. The server reconstructs source-backed values and original citation offsets. Provider requests have a 2,400 UTF-8-byte source limit, a 32 KiB serialized request cap, a 64 KiB response cap and a 1,024 output-token budget. The API accepts six cloud admissions or metadata checks per user per one-minute window. One cloud inference per process is admitted at a time, and the shared outbound transport permits four simultaneous requests per process. Invalid keys and models return 422, missing bilateral consent returns 403, stale preview or duplicate admission returns 409, and throttles return 429. Provider refusals, timeouts and malformed or unverifiable responses use sanitized errors. The Go transport rejects redirects, passes request cancellation and has no automatic inference retry or provider switch.


## Provider selection

```mermaid
flowchart TD
 A[Choose a personal processing mode] --> B{Selected mode}
 B -->|Manual| M[Use editor]
 B -->|Ollama| L{Local development and approved configuration}
 L -->|Available| O[Preview and confirm local inference]
 L -->|Unavailable| M
 B -->|Gemini or OpenAI| C{BYOK enabled and both provider grants current}
 C -->|Missing| M
 C -->|Granted| X[Preview and confirm with own key]
 X --> P[Fixed provider endpoint]
 O --> V[Ground and validate suggestion]
 P --> V
 V --> H[Review and choose fields to copy]
```

## Credentials and consent

The masked field holds the key in the browser DOM while the private workspace is open. Clearing the field, changing provider, leaving the workspace, signing out, changing account and page exit discard the app's reference. Only a confirmed run or an explicitly requested connection check sends the key in a private JSON request body to the Go API. The frontend allows HTTPS and makes an exception for loopback-to-loopback development HTTP. It rejects redirects. The API uses the key transiently in the selected provider's authentication header and excludes it from prompts, responses, PostgreSQL, Storage, audit events and logs. Application code does not guarantee memory zeroization. JavaScript and Go may retain copies until garbage collection. A privileged debugger, browser extension or local compromise can observe in-memory values. Production ingress must avoid body/header capture and require HTTPS.

Both agreement parties grant permission for each provider, and the requester separately confirms the exact run after seeing the provider, model, purpose and text. External provider terms govern billing and data handling. PromiseLedger does not assert zero retention. Revocation committed before admission prevents dispatch. The API makes a final authorization check before contacting the provider. Revocation while processing prevents a result from being saved after the final authorization check. A request already sent cannot be recalled and cancellation may still incur provider charges. The authorization and persistence transaction is the result cutoff. Earlier completed artifacts retain the existing private history and sharing rules. [Gemini API terms](https://ai.google.dev/gemini-api/terms) · [OpenAI API data controls](https://developers.openai.com/api/docs/guides/your-data)

Bilateral provider permission also applies to an exclusively private document attached to the agreement. The grant allows use of the provider for that agreement. Document content and history stay owner-scoped under the ordinary rules, and disclosure to the provider still requires the owner’s exact one-time confirmation. [Hosted consent verification](../evidence/phase-4c/hosted-acceptance.md#consent-scope)

### Provider consent sequence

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


## Private history and selective sharing

A private run records the requester, safe status, provenance and available usage information. The requester sees the run history and validated result. Model responses and raw prompts stay out of history and operational logs. To share, preview specific grounded fields, then confirm the same selection and projection hash. Current agreement members see only the confirmed projection and its narrow provenance. They do not receive the original file, source text, citation quotes or private history. Copying either a private result or a shared selection into the editor requires an explicit user action. Removing an unreferenced original removes its dependent private results. A shared projection preserves its source provenance and prevents source deletion. [Storage and deletion contract](api-reference.md#private-documents-and-ai) · [Schema](database-design.md#private-ai-and-cloud-consent)

## Verification and limits

Local Ollama passed targeted synthetic extraction and browser flows. The original labelled benchmark remains at [phase-4a1-benchmark.json](../evidence/phase-4/phase-4a1-benchmark.json). The Phase 4B run recorded an initial empty draft and a successful unchanged retry. Phase 4C used the real hosted synthetic Supabase Auth, PostgreSQL and Storage through the loopback app with deterministic Gemini/OpenAI response fixtures. Live cloud model metadata, extraction and drafting remain unverified for both providers. [Live Ollama checkpoint](../evidence/phase-4/phase-4a1-live-verification.md) · [Private workspace verification](../evidence/phase-4/phase-4b-security-remediation.md) · [Hosted Phase 4C evidence](../evidence/phase-4c/hosted-acceptance.md) · [Live smoke procedure](development.md#byok-verification)

The original evaluation target is 90% exact amount/date accuracy on unambiguous labelled fixtures. Evaluate missing and conflicting values, source-injected instructions, latency, unsupported claims, usage when available and manual fallback. Production launches manual-first with BYOK off. Public opt-in requires separately authorized activation, live provider checks and verified ingress credential handling. [Production release gates](deployment.md#phase-6-checklist-and-rollback)

## Deferred P1 credential vault

The optional credential vault and scope comparison are deferred. The vault design requires explicit opt-in, AES-256-GCM with fresh nonces, a versioned backend master key and owner/provider authenticated data. Review rotation or re-entry, key loss, masked metadata, deletion, backup retention and fail-closed behavior before implementation. The design has no plaintext retrieval endpoint. See [historical planning](../evidence/phase-4/planning/architecture.md#p1-opt-in-vault-design-for-later-review).

```mermaid
sequenceDiagram
 participant U as User
 participant A as Credential service
 participant D as Private database
 U->>A: Opt in and submit key over HTTPS
 A->>A: Validate owner and encrypt with AES-256-GCM
 A->>D: Store ciphertext, nonce, key version and owner
 A-->>U: Masked metadata only
 U->>A: Request AI using own saved credential
 A->>D: Read owner-scoped ciphertext
 A->>A: Decrypt in memory and use fixed provider
 A-->>U: Validated suggestion
 U->>A: Delete credential
 A->>D: Remove credential and disable future use
```
