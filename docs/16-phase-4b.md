# Phase 4B private input and suggestions

Developer authorization on 2026-12-10 confirmed the original roadmap. Phase 4B uses local Ollama and private TXT and text PDF input. OpenAI and consent remain in 4C, Gemini in 4D, and credential persistence in the separately approved P1 vault. ADR-09, ADR-12 and ADR-20 govern those later phases.

## Implementation plan

1. Keep the existing Go service, loopback Ollama, source validator, Supabase private object store, JWT membership boundary, and ordinary draft and approval handlers. Restrict the private workspace to isolated local development.
2. Accept one bounded multipart file. Validate the original filename and declared media against the format. Parse UTF-8 TXT and bounded PDF text locally. Keep the original in private storage under a generated UUID. Re-read with server authorization, verify SHA-256, and preview the exact NFC/LF text of the chosen page or excerpt before local processing.
3. Support private document extraction and generation from a requirements brief through the same bounded selection and deterministic citation pipeline. Capture requester-only run status and validated artifacts. Keep unsupported values blank.
4. Enforce uploader ownership and current membership in SQL and the API, with RLS and composite agreement keys. Add only forward migrations. Preserve 60-second signed original downloads and allow owners to remove unreferenced imports and their private results.
5. Add import and source selection, review and private history, and a separate preview and confirmation for sharing selected fields. Send recipients a narrow shared projection with provenance. Copy remains an explicit action into the existing editor, whose proposal and bilateral approval bind the same immutable version hash.
6. Check resource-ID substitution, prompt and PDF content isolation, upload limits, replay, revocation, safe errors, source and history disclosure, and manual workflow independence. Exercise both members, an outsider and a signed-out client using synthetic files, isolated PostgreSQL, local Supabase Auth and Storage, local Ollama, and the 1440 × 1000 and 390 × 844 browser viewports. Compare the existing domain fingerprints separately from authorized import and private history writes.

See the [original milestone](phase-4/implementation.md), [security plan](phase-4/security-tests.md) and [Phase 4 evidence](../evidence/phase-4/README.md).

## Run locally

Set `APP_ENV=development`, `APP_MODE=local`, `AI_PRIVATE_ENABLED=true`, `AI_OLLAMA_ENABLED=true` and `AI_BYOK_ENABLED=false`. For the hosted synthetic environment, set `AI_PRIVATE_HOSTED_PROJECT_REF` to the approved development project reference and configure its matching Supabase origin, private Storage and `verify-full` Session Pooler. Leave the project flag empty for the isolated loopback fixture. In both configurations the API listens on loopback and inference uses local Ollama. Select **Local Ollama** before processing. The default personal setting is manual editing. [Development setup](13-local-development.md)

TXT works without a separate parser. For PDF, create an isolated Python 3 virtual environment, install `pypdf==7.3.1`, and set `AI_PDF_PYTHON` to its absolute Python executable path. Go passes bytes through stdin to a local, isolated-mode interpreter with a reduced environment, bounded stdout, a four-second deadline, one process-wide parser slot, and parser limits on streams, operations and page traversal. The subprocess also applies a 256 MiB address-space limit where POSIX `RLIMIT_AS` is available. Windows uses the bounded input, output, parser work and deadline. Missing or mismatched pypdf makes PDF import unavailable and leaves TXT and manual editing available. [pypdf limits](https://pypdf.readthedocs.io/en/stable/user/security.html)

## API and persistence

All routes use `/api/v1`, bearer authentication, and uncached private responses. Unknown and inaccessible private identifiers are concealed with `404`. Membership and owner predicates are evaluated in Go and backed by RLS. The authenticated user's subject comes from Supabase Auth.

| Route | Contract |
|---|---|
| `POST /agreements/{id}/documents` | Current member sends one `file` multipart part and an `Idempotency-Key`. Returns `201` with private ID, name, media, SHA-256, size, parser status/version and upload time. The validated original goes to a UUID-derived private Storage path. |
| `GET /agreements/{id}/documents` | Up to 50 recent imports for the requester. Pending deletions are visible only to the owner for retry. |
| `GET /documents/{id}/text`, `GET /documents/{id}/download` | Owner and current member receive canonical text pages or a 60-second signed attachment URL. Go verifies original byte count and SHA-256 before parsing. |
| `DELETE /documents/{id}` | Owner removes an unreferenced import and dependent private runs and artifacts. The database marks the source unavailable before deleting the object. Retry an interrupted deletion with the same ID. Shared provenance blocks deletion. |
| `GET /agreements/{id}/ai` | `enabled` is Ollama configuration availability. `private_workspace` indicates that private routes are enabled. |
| `GET`, `PUT /me/ai/preferences` | Requester-only `{provider}` with `disabled` or `ollama`. |
| `POST /agreements/{id}/ai/preview` | For extraction, send `{operation:"extract",document_id,page,start,end}`. TXT uses page zero or omits it. PDF pages are one-based. Omit offsets to use the full selected page. Optional ranges are zero-based Unicode scalar positions with an exclusive end and must select complete lines. For generation send `{operation:"generate",text}`. Returns opaque preview ID, exact normalized source and digest, model and expiry. |
| `POST /agreements/{id}/ai/runs` | Resend the source selection or brief, `preview_id`, and `confirm:true`, with an `Idempotency-Key`. Server rechecks scope and source and consumes the short-lived reservation. Returns `201` with grounded terms, run ID and artifact ID. A completed matching replay returns `200` with the existing result. Abandoned admissions remain visible as unknown in history. |
| `GET /agreements/{id}/ai/runs?before={id}` | Requester-only history with bounded pages and `next_cursor`. Returns status, operation, model, start time and the requester's artifact link when available. |
| `GET /ai/artifacts/{id}` | Owner sees the private validated extraction. Current members can read the selected projection after explicit sharing. Private artifacts are concealed from all other requesters. |
| `POST /ai/artifacts/{id}/share` | Owner sends sorted zero-based term indexes and selected grounded field names in `selections`. Preview with `confirm:false`. Send the same selection with `confirm:true` and `projection_sha256` to share. Identical confirmation is idempotent. Recipients get selected fields and narrow provenance without source text, original download, citation quotes or private history. |
| `GET /agreements/{id}/ai/artifacts` | Current members receive up to 50 recent explicitly shared projections. |

The Phase 4A synthetic paste contract remains available when the private workspace is off. Private-mode confirmation uses the same 2-minute preview expiry, 2,400 UTF-8 byte inference limit and 12-second Ollama deadline. Invalid or oversized files, supported files with no selectable text, missing parser setup, stale previews, ungrounded provider output and permission failures each have safe API messages. TXT and PDF source text is limited to 64 KiB, file size to 10 MiB, and PDF length to 100 pages. Scanned, malformed, encrypted or interactive PDFs are unsupported. An excerpt over the AI limit can be reduced by choosing complete lines.

Migration `0003` adds parser and deletion metadata to `documents`, owner-only policies, and separate tables for runs, private artifacts, shared projections and personal mode. Composite keys prevent cross-agreement or cross-owner attachment. The migration preserves previous migration checksums. Operational logs omit payloads, filenames, prompts, citations and raw provider errors. Storage returns only server-validated signed URLs for original downloads. Review identifies suggested values and page/character citations before the user copies fields into the normal draft editor. An explicit proposal freezes official terms for approval against their exact hash.

Private history retains validated artifacts and safe metadata on the isolated development instance. A coordinated owner deletion removes an unreferenced source and its dependent private results. A shared artifact preserves its provenance and source reference. Production retention, interrupted upload reconciliation, account erasure and hosted service verification remain separate gates.
