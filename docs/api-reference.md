# API reference

The registered Go routes are listed below. Health paths are public and unversioned. Every other path is relative to `/api/v1` and requires a verified Supabase bearer token. The API checks agreement membership and party role using PostgreSQL. JSON uses UTC timestamps and INR amounts in integer paise. Error responses carry `code`, `message` and `request_id`, plus `field_errors` when applicable.

| Method and path | Contract |
|---|---|
| `GET /health/live` | Process liveness. |
| `GET /health/ready` | Essential PostgreSQL readiness; responds with 503 when unavailable. Optional AI is outside readiness. |

## Agreements, invitations and versions

| Method and path | Contract |
|---|---|
| `GET /me` | Bootstrap and return the verified subject's profile (`id`, `display_name`). |
| `GET /agreements` | Return up to 100 recent agreements for the requester’s memberships. |
| `POST /agreements` | Create an agreement and version 1 draft from `title` and the creator’s selected `party`. |
| `GET /agreements/{id}` | Member reads the agreement and version summary. |
| `GET /agreements/{id}/invites` | Creator lists pending invitation metadata, without token or digest. |
| `POST /agreements/{id}/invites` | Creator supplies `email` and opposite `party`. The API returns the expiring token for the fragment link. |
| `DELETE /agreements/{id}/invites/{invite_id}` | Creator revokes a pending invitation, returning 204. |
| `POST /invites/redeem` | Invitee submits `token`. Current confirmed Auth email and verified JWT identity must match the invitation. |
| `GET /agreements/{id}/versions` | Member lists all initial and amendment versions, ordered by `version_no`, with `change_type`, parent, state, exact terms, immutable content hash, canonical schema version, author and approving member IDs. Initial-negotiation mutation routes remain restricted to initial versions. |
| `POST /agreements/{id}/versions` | Member creates a replacement draft from the latest proposed parent using `parent_id`, `terms` and `expected_revision`. |
| `PUT /agreements/{id}/versions/{version_id}` | Member edits an existing draft using `terms` and `expected_revision`. |
| `POST /agreements/{id}/versions/{version_id}/propose` | Member freezes schema version 1 and its content hash using `expected_revision`. |
| `POST /agreements/{id}/versions/{version_id}/approve` | Member submits `agreement_id`, `version_id`, `canonical_schema_version`, `content_hash` and `expected_revision`. |

Invitation links use `/invites#token=…`. The backend derives the token with a stable 256-bit server-only HMAC secret and a scoped idempotency key. PostgreSQL stores its digest. Matching replay can reproduce the link. Redemption checks the current confirmed email from Supabase Auth's `/user` endpoint, validates vacancy and non-self membership, and consumes the token and inserts membership in one transaction. Role transfer and counterparty replacement are deferred. The UI compares adjacent versions. A dedicated version diff endpoint is deferred.

## Example version payload

```json
{"parent_id":null,"expected_revision":0,"terms":[{"stable_term_key":"frontend","description":"Deliver catalogue UI","acceptance_criteria":["Product list renders"],"due_at":"2026-12-15T12:00:00Z","review_days":2,"payment_due_days":3,"amount_minor":1500000}]}
```

`due_at` is optional. An omitted or `null` deadline represents no deadline. Supply an RFC 3339 timestamp with an explicit UTC offset (`Z` or numeric zero offset); the service normalizes accepted values to UTC. Nonzero offsets, missing timezones and malformed timestamps return HTTP 422. PostgreSQL stores deadline instants as `timestamptz` at microsecond precision. Initial proposal hashes use the persisted deadline, with fractional precision finer than a microsecond truncated by the existing pgx encoding path. Canonical JSON represents deadlines in UTC with `Z` and only the significant fractional digits. [Canonical content](database-design.md#canonical-content-and-audit-hashing)

## Execution, evidence and reports

| Method and path | Contract |
|---|---|
| `GET /agreements/{id}/obligations` | Member reads obligations, submission history, payments and derived risk. |
| `POST /obligations/{id}/submissions` | Provider submits `note` and staged `evidence_ids` tied to the same obligation and uploader. |
| `POST /submissions/{id}/review` | Client sends `decision` of `ACCEPTED` or `REVISION_REQUESTED`, with `reason` required for revision. |
| `POST /obligations/{id}/evidence` | Provider uploads multipart `file` (PDF, DOCX, JPEG, PNG or plain text, up to 10 MiB). Returns a staged private evidence ID. |
| `GET /evidence/{id}/download` | Current member receives `url` and `expires_in_seconds` of 60. |
| `POST /obligations/{id}/payments` | Client reports `amount_minor`, `currency` and `reference`. |
| `POST /payments/{id}/confirm` | Provider submits `decision` of `CONFIRM` or `DISPUTE` for a reported payment on an active agreement. |
| `POST /payments/{id}/corrections` | Either member requests a linked replacement for a disputed original on an active agreement using `amount_minor`, `currency` and `reference`. |
| `POST /payments/{id}/correction-approvals` | Either member approves the replacement’s exact `content_hash` on an active agreement. The first approval leaves it pending; both approvals move it to `REPORTED`. |
| `POST /agreements/{id}/amendments` | Member proposes replacement `terms` with `expected_revision`. The current active version remains in force. |
| `POST /amendments/{id}/approve` | Member approves the exact `content_hash` and `expected_revision`. |
| `POST /amendments/{id}/withdraw` | Proposer withdraws the open amendment on an active agreement. |
| `POST /agreements/{id}/close` | Member votes to close with `expected_revision`. Both votes and settlement are required to complete. |
| `GET /agreements/{id}/activity` | Member reads up to 100 events, with an optional `cursor` and returned `next_cursor`. |
| `GET /agreements/{id}/report` | Member reads printable HTML. Add `?download=1` for an attachment. Use browser print to export to PDF. |

Closure, corrections and amendments preserve immutable historical records. Only confirmed payments count, and a confirmation cannot exceed the obligation’s approved total. An amendment applies only to untouched pending obligations and supersedes removed terms. The report excludes private AI results, credentials and unrelated personal data. General-purpose disputes and server-side PDF rendering are deferred. [Transaction diagrams](workflows.md#creation-amendment-correction-and-evidence-transactions)

Payment confirmation, dispute, correction creation and correction approval check `ACTIVE` under the same agreement-row lock used for closure. New payment commands on a completed agreement return HTTP 409 after membership and role checks. An exact replay of a previously successful payment confirmation, dispute, correction creation or correction approval within its idempotency window returns the stored response without repeating the mutation. A confirmed replacement settles its disputed original for closure while preserving the original record.

## Private documents and AI

The status, preview and run routes are registered when the private workspace is enabled or the API runs in local development. The other routes below require the private workspace. Cloud operations also require BYOK to be enabled. Private responses use `Cache-Control: no-store`. Unknown and inaccessible private resources return 404.

| Method and path | Contract |
|---|---|
| `POST /agreements/{id}/documents` | Member sends one multipart `file` with an `Idempotency-Key`; returns 201 with the private ID, media, size, SHA-256 and parser metadata. |
| `GET /agreements/{id}/documents` | List up to 50 of the requester’s own recent imports, including pending deletion for retry. |
| `GET /documents/{document}/text` | Owner and current member receive verified canonical text pages. |
| `GET /documents/{document}/download` | Owner and current member receive `url` and `expires_at` for a 60-second attachment URL. |
| `DELETE /documents/{document}` | Owner deletes an unreferenced import; retry interrupted deletion with the same ID. Shared provenance blocks deletion. |
| `GET /agreements/{id}/ai` | Reports local Ollama configuration availability. Private mode additionally reports `private_workspace` and available `cloud_models`. |
| `POST /agreements/{id}/ai/preview` | Member previews a private source selection or brief. Returns the exact normalized source/digest, provider/model where applicable and the expiring preview ID. |
| `POST /agreements/{id}/ai/runs` | Member resends the source parameters, `preview_id` and `confirm:true` with an `Idempotency-Key`. A cloud run uses the requester’s `api_key`. Private success returns 201 with the run and validated artifact; matching completed replay returns 200. |
| `GET /agreements/{id}/ai/runs` | Requester-only history. Use `?before={run_id}` for bounded pagination and follow `next_cursor`. |
| `GET /agreements/{id}/ai/artifacts` | Up to 50 recent explicitly shared projections visible to current members. |
| `GET /ai/artifacts/{artifact}` | Owner reads the validated private artifact; other current members can read only its shared projection after sharing. |
| `POST /ai/artifacts/{artifact}/share` | Owner previews selected grounded fields with `confirm:false` and `selections`. Confirm the same sorted zero-based term indexes and fields with `confirm:true` and `projection_sha256`. Identical confirmation is idempotent. |
| `GET /me/ai/preferences` | Read personal mode. |
| `PUT /me/ai/preferences` | Set `provider` to `disabled`, `ollama`, `gemini` or `openai`, subject to configuration. |
| `GET /agreements/{id}/ai/consent` | Read own and bilateral grant status for `?provider=gemini` or `?provider=openai`. |
| `PUT /agreements/{id}/ai/consent` | With the same provider query, grant or revoke the actor’s permission with `granted` and the current `notice_version`. |
| `POST /me/ai/connection` | Requester sends `provider`, allowlisted `model` and `api_key` for a quota-limited metadata check without document text. |

For extraction use `operation:"extract"`, `document_id` and `page`. TXT uses page zero or omits it; PDF pages are one-based. Optional `start` and `end` select whole lines using zero-based Unicode scalar offsets and an exclusive end. For generation use `operation:"generate"` and `text`. Cloud requests include the selected provider and model. For limits, key handling and final authorization cutoffs, see [AI governance](ai-governance.md#credentials-and-consent).

### Development-only paste fallback

Without the private workspace, the same status, preview and run routes serve the local synthetic paste panel. Status returns `{enabled}` without contacting Ollama. Preview accepts `{text}` and returns `preview_id`, `source: {id, sha256, text}`, `model` and `expires_at`. Confirm with `{preview_id,text,confirm:true}` to return HTTP 200 with grounded terms, citations, warnings and usage when available. The fallback stores preview metadata in process memory and sends the result only in the response. [Local Ollama limits](ai-governance.md#local-ollama)

## Transaction and error behavior

Agreement, version and execution writes require `Idempotency-Key` (8–200 characters). The server scopes keys to actor and operation/resource, retains the request fingerprint and sanitized response metadata for 24 hours, and commits the domain write and audit append atomically. Matching retries return the original result; different inputs under the same scoped key return 409. Private uploads and runs use their own documented replay contracts. Business uniqueness survives key expiry.

Status conventions include 401 for unauthenticated requests, 403 for forbidden operations, 404 for unknown or inaccessible resources, 409 for stale state or replay conflict, 413 for oversized inputs, 422 for invalid domain inputs, 429 for throttling and 503 when an essential dependency or requested AI path is unavailable. See [hosted Phase 3 and 4B verification](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md) and [hosted Phase 4C acceptance](../evidence/phase-4c/hosted-acceptance.md) for observed outcomes.
