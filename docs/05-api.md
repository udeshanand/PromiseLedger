# API contracts and LLD

**Phase 2 write behavior:** The implemented agreement, invitation and initial-version write routes require `Idempotency-Key` (8–200 characters). The Go API stores the authenticated actor, normalized operation/resource, request fingerprint and sanitized response metadata for 24 hours in the same transaction as the domain write and audit event. An identical retry returns the original status/body without repeating the operation; a different payload under the same scoped key returns HTTP 409. Invitation tokens are deterministically derived with a stable server-only 256-bit HMAC secret so replay can return the same link while PostgreSQL stores only its digest and non-secret response metadata. A fresh key is required for a new operation.
**Phase 3 implementation status:** The obligation, submission/review, evidence, payment/correction, amendment, closure, activity and printable-report routes in this document are implemented in the Go platform handler. Write routes use durable idempotency and transaction-local audit events. MVP acceptance remains pending disposable PostgreSQL and agreement-level Supabase Storage verification; see `evidence/phase-3/README.md`.

Phase 4B defines private document ownership and 60-second signed downloads. Phase 4C extends its preview, confirmation, run metadata and preference contracts. [Private AI API](16-phase-4b.md#api-and-persistence) · [Phase 4C provider and consent behavior](16-phase-4c-byok.md)
**Baseline:** Foundation v1.2. Phase 1 implements health/profile; Phase 2 implements agreement, invitation and initial-version routes; Phase 3 implements execution routes below. See `evidence/phase-2/README.md` and `evidence/phase-3/README.md` for verification status.
Base /api/v1; authenticated bearer token except health. JSON; UTC ISO timestamps; money integer paise. Error envelope `{code,message,request_id,field_errors}`. 401 unauthenticated, 403 forbidden, 404 unknown/inaccessible object, 409 stale state or idempotency conflict, 422 invalid input, 429 throttled, 503 essential dependency unavailable or optional AI unavailable.
| Method / route | Actor | Input → result |
|---|---|---|
| GET /agreements | user | cursor → membership-scoped list |
| GET /me | authenticated user | idempotently bootstrap profile projection and return own profile |
| POST /agreements | user | title, party → draft ID |
| GET /agreements/{id} | member | shared summary and allowed actions |
| POST /agreements/{id}/invites | creator | email, party → link, expiry |
| GET /agreements/{id}/invites | creator | pending invite metadata, excluding token/digest |
| DELETE /agreements/{id}/invites/{invite_id} | creator | revoke pending invite → 204 |
| POST /invites/redeem | invited user | token → membership |
| POST /agreements/{id}/documents | member | multipart → document ID |
| POST /agreements/{id}/extract | member | document ID → suggestions or fallback |
| POST /agreements/{id}/versions | member | proposed parent ID, terms, expected revision → replacement draft ID |
| PUT /agreements/{id}/versions/{v} | member | terms, expected revision → saved draft/revision |
| POST /agreements/{id}/versions/{v}/propose | member | expected revision → immutable version/hash |
| GET /agreements/{id}/versions | member | version history |
| POST /agreements/{id}/versions/{v}/approve | member | hash, expected revision → approval/activation |
| GET /agreements/{id}/obligations | member | obligations and derived risk |
| POST /obligations/{id}/submissions | provider | note, evidence IDs → submission |
| POST /submissions/{id}/review | client | accept/request_revision, reason → decision |
| POST /obligations/{id}/payments | client | amount_minor, reference → reported payment |
| POST /payments/{id}/confirm | provider | `decision: CONFIRM\|DISPUTE`, `Idempotency-Key` → state; no general-purpose dispute notes in P0 |
| POST /payments/{id}/corrections | member | replacement amount, currency and reference for a disputed original |
| POST /payments/{replacement_id}/correction-approvals | member | exact request hash → bilateral approval |
| POST /agreements/{id}/amendments | member | expected revision and replacement terms → isolated proposed amendment |
| POST /amendments/{id}/approve | member | exact version hash and expected revision → approval/activation |
| POST /amendments/{id}/withdraw | proposer | open amendment → withdrawn |
| POST /agreements/{id}/close | member | expected revision → closure vote; complete on both |
| GET /agreements/{id}/activity | member | cursor → events |
| GET /agreements/{id}/report | member | printable HTML report |
| GET /health/live | public | process liveness only |
| GET /health/ready | public | essential DB/application readiness; 503 when unavailable; optional AI is excluded |
Evidence upload endpoint POST /obligations/{id}/evidence accepts provider multipart (PDF, DOCX, JPEG, PNG, or text; at most 10 MiB); returns a server-generated private staged evidence ID linked to its agreement and obligation. Submission binds only evidence owned by the submitting member for the same obligation. GET /evidence/{id}/download checks membership and returns a signed URL with 60-second expiry. Storage bucket-level privacy alone is not evidence of object isolation; live checks remain pending. P1 dispute endpoint and scope comparison added only after P0.
Implemented profile contract: `GET /api/v1/me` returns `{id,display_name}` from the verified JWT subject and idempotently creates an empty profile projection. No caller-supplied user ID is accepted. It returns the standard request-ID error envelope and requires configured JWT verification plus a reachable database.
## Example version payload
```json
{"parent_id":null,"expected_revision":0,"terms":[{"stable_term_key":"frontend","description":"Deliver catalogue UI","acceptance_criteria":["Product list renders"],"due_at":"2026-12-15T12:00:00Z","review_days":2,"payment_due_days":3,"amount_minor":1500000}]}
```
## Transaction algorithm
Authenticate → resolve membership → validate role and request → lock aggregate → verify state/revision → apply transition → append audit event → commit → return. For retryable writes require Idempotency-Key; same key and payload returns stored response; different payload returns 409. Approval of second party activates exactly once; test concurrent requests. Closure votes bind active version and require all obligations accepted and payments confirmed. Report shows disputed and pending payments separately.

## AI API extensions
Routes are under `/api/v1` and authenticate the requester. Send the request-only key only as `api_key` in the JSON body on the connection and confirmed cloud run routes. Use HTTPS outside loopback development.
| Method / route | Contract |
|---|---|
| GET /agreements/{id}/ai | Member sees Ollama availability, private workspace availability and allowlisted cloud models when enabled. |
| GET /me/ai/preferences | Own `provider`, default `disabled`. |
| PUT /me/ai/preferences | Set own provider to `disabled`, `ollama`, or an enabled cloud provider. The allowlist determines the cloud model. |
| POST /me/ai/connection | `provider`, `model`, `api_key` → 204 after a model metadata lookup. No inference or document content. |
| GET /agreements/{id}/ai/consent?provider=… | `provider`, `notice_version`, `self_granted`, `both_granted`. |
| PUT /agreements/{id}/ai/consent?provider=… | `granted` and current `notice_version` → same status response. Writes only the authenticated member's grant. |
| POST /agreements/{id}/ai/preview | Existing source fields and `operation: extract\|generate`. Cloud supplies `provider` and `model`. Returns exact normalized source text and expiring preview. |
| POST /agreements/{id}/ai/runs | Same source and selection plus `preview_id`, `confirm: true`, and `Idempotency-Key` header for private workflows. Cloud also supplies `api_key`. Returns 201 with the private result. A duplicate cloud admission returns 409. |
| GET /agreements/{id}/ai/runs | Own sanitized history |
| POST /ai/artifacts/{id}/share | Owner explicitly shares validated suggestion; membership rechecked |
The API uses 403 for missing bilateral consent, 409 for stale previews, 422 for bad provider/model/key, 429 for app or upstream throttles and 503 for disabled or unavailable inference. Upstream resource IDs, response bodies and credentials are excluded from error messages. Connection checks and confirmed cloud requests share a durable per-user admission limit. [Limits and contracts](16-phase-4c-byok.md#provider-contracts)

## v1.2 API contracts
`POST /agreements` requires the authenticated creator's selected `party` and derives the opposite counterparty role server-side. Invite create/reissue accepts only the opposite role. Redeem verifies authenticated email, agreement role vacancy, non-self membership and token status, then atomically consumes token and inserts membership. `DELETE /agreements/{id}/invites/{invite_id}` revokes a pending invite; role transfer/replacement is unavailable in P0. Invite tokens are 256-bit HMAC outputs derived from a server-only secret and the scoped idempotency key; only their digest is stored.

Phase 2 initial-version implementation creates version 1 as an empty draft with the agreement. `PUT /versions/{v}` saves its terms, `POST /versions/{v}/propose` freezes and hashes it, and `POST /versions` creates a replacement draft from the latest proposed parent when a member requests changes. This makes the previously implicit editable-draft transition explicit. The UI compares adjacent versions; the dedicated diff endpoint remains unimplemented. Copied invitation links place the token in a URL fragment so it is not sent in HTTP request paths. Redemption calls the configured Supabase Auth `/user` endpoint and requires its current confirmed email to match the signed JWT subject/email and the invitation address.

Version editing is permitted only while draft. Proposal freezes it. Approval input includes `agreement_id`, `version_id`, canonical schema version/hash, and expected revision. Backend recomputes hash; mismatch/stale revision returns 409. Activation requires both memberships to approve the same immutable hash and atomically activates/instantiates obligations. Amendment API: `POST /agreements/{id}/amendments` creates the sole open proposal based on active version/revision; `POST /amendments/{id}/approve` binds exact version/hash; `POST /amendments/{id}/withdraw` is proposer-only while open. Approval applies only eligible pending/no-activity obligations; removed ones become superseded. Active pointer and revision update in same transaction. Changed active parent or a second open amendment returns 409.

Payment correction API: `POST /payments/{id}/corrections` is available to either member for a disputed payment and creates a linked replacement in `PENDING_CORRECTION_APPROVAL`. Input binds the replacement ID, obligation ID, positive `amount_minor`, `currency`, safe reference and canonical request hash. Each agreement member explicitly approves the exact replacement ID/amount/currency/hash using `POST /payments/{replacement_id}/correction-approvals`. The database rejects mismatched hashes and a transition to `REPORTED` until one CLIENT and one PROVIDER approval exist. States are `PENDING_CORRECTION_APPROVAL → REPORTED → CONFIRMED|DISPUTED` or `REPORTED → CONFIRMED|DISPUTED`; final records cannot be rewritten. A normal report and correction request are created by the CLIENT; only the PROVIDER may confirm or dispute. No general-purpose dispute notes are included in P0. Original and replacement rows remain linked and auditable; the original disputed row is immutable, and only confirmed records count. Payment write/confirmation requires `Idempotency-Key`, per-obligation serialization, currency match and confirmed-total cap. An identical retry returns the original result; a different payload with the same key is 409.

`POST /obligations/{id}/evidence` and document upload return private IDs. `GET /evidence/{id}/download` and `GET /documents/{id}/download` require current membership and return a signed URL expiring in 60 seconds; already issued URLs remain usable until expiry. Never return permanent object URLs. Upload metadata retains original filename, MIME, size, SHA-256, uploader and timestamp. `GET /agreements/{id}/report` returns printable HTML, with a download disposition option; browser-based PDF export is P0, server PDF optional. Exclude credentials, private AI results and unrelated personal data.

Idempotency keys are scoped to authenticated user + operation, retain fingerprint and sanitized response metadata for 24 hours, and never store keys, AI prompts or credential-bearing bodies. Business uniqueness outlives these rows. Health responses are minimal. AI run history is requester-only; explicitly shared validated artifacts preserve run/provider/model/source provenance and are rechecked against membership before display.
