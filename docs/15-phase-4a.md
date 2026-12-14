# Phase 4A local TXT extraction

**Scope:** Entry and 4A, approved 2026-12-07. [ADR-20](02-architecture.md#adr-20--phase-4a-local-extraction-and-cloud-consent-cutoff-approved-2026-12-07) · [Verification](../evidence/phase-4/README.md)

## Run the panel locally

The panel appears above the editable initial draft when running Next.js in development. Run Go with `APP_ENV=development`, `APP_MODE=local` and `AI_OLLAMA_ENABLED=true`. Point `OLLAMA_BASE_URL` to the trusted loopback service (default `http://127.0.0.1:11434`) and explicitly select an installed local tag with `OLLAMA_MODEL` (default candidate `qwen2.5:3b`). The adapter requires Ollama's loopback `/api/status` to report cloud features disabled before sending source text. Have the developer approve model installation and any local runtime configuration before enabling it. [Ollama local-only setup](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features) · [Status client in Ollama 0.40.19](https://github.com/ollama/ollama/blob/v0.40.19/api/client.go)

In a synthetic agreement, paste a short UTF-8 excerpt, preview it, then choose **Extract from this text**. Select each value to copy, complete the draft fields and use the normal save and proposal actions. Copied values with missing amounts stay blank. Before proposal, deliberately enter a verified value or zero as appropriate. Two members still approve the same immutable version and hash.

```text
Deliverable: Publish the synthetic catalogue
Acceptance: The catalogue opens from the sample dashboard
Amount: INR 1250.00
Due: 2027-01-05T12:00:00Z
```

Use a blank line between commitments. Phase 4A accepts exact trimmed line citations. Ollama selects description line numbers from the confirmed excerpt. The adapter resolves those selections to exact quotes and Unicode scalar offsets and grounds `Acceptance:`, `Amount: INR …` and `Due: …Z` lines in the same paragraph. Conflicting or unsupported amounts and dates stay unset and need review. The [live checkpoint](../evidence/phase-4/phase-4a1-live-verification.md) records the labelled and natural-language results.

## Implemented HTTP contract

All three routes use `/api/v1/agreements/{id}/ai` and the current bearer JWT principal. Successful and authenticated error responses have `Cache-Control: no-store`. Go registers these routes only in local development. The `GET` status is feature configuration availability. Ollama liveness and cloud-disabled state are checked when the user confirms extraction. Tests use a deterministic HTTP fixture on loopback through the same adapter. The fixture has no runtime provider registration.

| Route | Request and response |
|---|---|
| `GET /ai` | `{enabled}` for authorized members. |
| `POST /ai/preview` | `{text}` returns `{preview_id, source: {id, sha256, text}, model, expires_at}`. `source.text` is exact NFC and LF normalized text. No inference or provider status call occurs during preview. |
| `POST /ai/runs` | `{preview_id, text, confirm: true}` returns `200` with schema version, source ID/digest, model, terms, warnings and usage. Each field citation has a source ID, SHA-256 digest, null TXT page, zero-based Unicode scalar start/end (exclusive) and exact quote. Usage includes bounded load, prompt evaluation and generation times in milliseconds when Ollama reports them. Candidate data is in the response only. |

Preview metadata only stays in memory for two minutes, capped at 128 reservations. One preview per requester/agreement is valid at a time. A submission must match actor, agreement and normalized source digest. Each admission consumes the preview and takes a single process-wide inference slot. A changed, expired, consumed or wrong-context preview returns `409`. Busy returns `429`. Restarts invalidate all previews. Create a new preview after a provider failure. The ordinary global HTTP deadline stays unchanged. Ollama has a total 12-second deadline and its source-free cloud-status check is capped at two seconds. The input is limited to 2,400 UTF-8 bytes, candidate JSON to 24 KiB, and the chat envelope to 64 KiB. Member checks run before preview, at dispatch and before delivery.

## Phase boundary

The local implementation adds no DB objects and does not depend on hosted AI or a worker. Persistent history, sharing, private document handling, PDF, cloud adapters, credential handling and external consent routes belong to future authorized milestones. The approved cloud admission cutoff is recorded in ADR-20. See the Phase 3 backlog for the open hosted migration, isolation and lifecycle gates.
