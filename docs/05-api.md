# API contracts and LLD
**Baseline:** Foundation v1.2. Unless marked implemented, these are proposed contracts. Phase 1 implements only `GET /health/live`, `GET /health/ready`, and authenticated `GET /api/v1/me`; see docs/12-phase-1.md.
Base /api/v1; authenticated bearer token except health. JSON; UTC ISO timestamps; money integer paise. Error envelope `{code,message,request_id,field_errors}`. 401 unauthenticated, 403 forbidden, 404 unknown/inaccessible object, 409 stale state or idempotency conflict, 422 invalid input, 429 throttled, 503 essential dependency unavailable or optional AI unavailable.
| Method / route | Actor | Input → result |
|---|---|---|
| GET /agreements | user | cursor → membership-scoped list |
| GET /me | authenticated user | idempotently bootstrap profile projection and return own profile |
| POST /agreements | user | title, party → draft ID |
| GET /agreements/{id} | member | shared summary and allowed actions |
| POST /agreements/{id}/invites | creator | email, party → link, expiry |
| POST /invites/redeem | invited user | token → membership |
| POST /agreements/{id}/documents | member | multipart → document ID |
| POST /agreements/{id}/extract | member | document ID → suggestions or fallback |
| POST /agreements/{id}/versions | member | parent ID, terms, expected revision → version/hash |
| GET /agreements/{id}/versions | member | version history |
| POST /agreements/{id}/versions/{v}/approve | member | hash, expected revision → approval/activation |
| GET /agreements/{id}/obligations | member | obligations and derived risk |
| POST /obligations/{id}/submissions | provider | note, evidence IDs → submission |
| POST /submissions/{id}/review | client | accept/request_revision, reason → decision |
| POST /obligations/{id}/payments | client | amount_minor, reference → reported payment |
| POST /payments/{id}/confirm | provider | `decision: CONFIRM\|DISPUTE`, `Idempotency-Key` → state; no general-purpose dispute notes in P0 |
| POST /agreements/{id}/close | member | expected revision → closure vote; complete on both |
| GET /agreements/{id}/activity | member | cursor → events |
| GET /agreements/{id}/report | member | printable HTML report |
| GET /health/live | public | process liveness only |
| GET /health/ready | public | essential DB/application readiness; 503 when unavailable; optional AI is excluded |
Evidence upload endpoint POST /obligations/{id}/evidence accepts provider multipart; returns private staged evidence ID; bind to submission only after ownership check. Unattached uploads expire. P1 dispute endpoint and scope comparison added only after P0.
Implemented profile contract: `GET /api/v1/me` returns `{id,display_name}` from the verified JWT subject and idempotently creates an empty profile projection. No caller-supplied user ID is accepted. It returns the standard request-ID error envelope and requires configured JWT verification plus a reachable database.
## Example version payload
```json
{"parent_id":null,"expected_revision":0,"terms":[{"stable_term_key":"frontend","description":"Deliver catalogue UI","acceptance_criteria":["Product list renders"],"due_at":"2026-12-15T12:00:00Z","review_days":2,"payment_due_days":3,"amount_minor":1500000}]}
```
## Transaction algorithm
Authenticate → resolve membership → validate role and request → lock aggregate → verify state/revision → apply transition → append audit event → commit → return. For retryable writes require Idempotency-Key; same key and payload returns stored response; different payload returns 409. Approval of second party activates exactly once; test concurrent requests. Closure votes bind active version and require all obligations accepted and payments confirmed. Report shows disputed and pending payments separately.

## AI API extensions
All routes under /api/v1; no secrets in URLs. AI request-only key passed in redacted HTTPS JSON body, never echoed. Existing extract route delegates to the same AI service.
| Method / route | Contract |
|---|---|
| GET /me/ai/preferences | Own provider/model and availability; no keys |
| PUT /me/ai/preferences | Set provider/model; validate allowlist |
| POST /me/ai/test | Provider/model/request-only key; synthetic probe only, no agreement data |
| PUT /agreements/{id}/ai-consent | Member grants/revokes own consent for provider |
| POST /agreements/{id}/ai/runs | Operation extract/generate (P0), compare (P1), source reference, provider/model, optional request key, external confirmation; synchronous bounded call |
| GET /agreements/{id}/ai/runs | Own sanitized history |
| POST /ai/artifacts/{id}/share | Owner explicitly shares validated suggestion; membership rechecked |
| PUT /me/ai/credentials/{provider} | P1 opt-in encrypted save/replace |
| DELETE /me/ai/credentials/{provider} | P1 delete own credential |
Use 422 for invalid provider/model, 403 for missing consent, 429 for quota/rate limit, 503 for unavailable inference; sanitize upstream errors. No automatic retries of billable calls. Recheck membership and consent immediately before dispatch; recheck membership before returning or persisting output. No long database transaction across network calls.

## v1.2 API contracts
`POST /agreements` requires the authenticated creator's selected `party` and derives the opposite counterparty role server-side. Invite create/reissue accepts only the opposite role. Redeem verifies authenticated email, agreement role vacancy, non-self membership and token status, then atomically consumes token and inserts membership. `DELETE /agreements/{id}/invites/{invite_id}` revokes a pending invite; role transfer/replacement is unavailable in P0. Invite tokens are 256-bit cryptographic random values; only digest is stored.

Version editing is permitted only while draft. Proposal freezes it. Approval input includes `agreement_id`, `version_id`, canonical schema version/hash, and expected revision. Backend recomputes hash; mismatch/stale revision returns 409. Activation requires both memberships to approve the same immutable hash and atomically activates/instantiates obligations. Amendment API: `POST /agreements/{id}/amendments` creates the sole open proposal based on active version/revision; `POST /amendments/{id}/approve` binds exact version/hash; `POST /amendments/{id}/withdraw` is proposer-only while open. Approval applies only eligible pending/no-activity obligations; removed ones become superseded. Active pointer and revision update in same transaction. Changed active parent or a second open amendment returns 409.

Payment correction API: `POST /payments/{id}/corrections` is available to either member for a disputed payment and creates a linked replacement in `PENDING_CORRECTION_APPROVAL`. Input binds the replacement ID, obligation ID, positive `amount_minor`, `currency`, safe reference and canonical request hash. Each agreement member explicitly approves the exact replacement ID/amount/currency/hash using `POST /payments/{replacement_id}/correction-approvals`. The database rejects mismatched hashes and a transition to `REPORTED` until one CLIENT and one PROVIDER approval exist. States are `PENDING_CORRECTION_APPROVAL → REPORTED → CONFIRMED|DISPUTED` or `REPORTED → CONFIRMED|DISPUTED`; final records cannot be rewritten. A normal report and correction request are created by the CLIENT; only the PROVIDER may confirm or dispute. No general-purpose dispute notes are included in P0. Original and replacement rows remain linked and auditable; the original disputed row is immutable, and only confirmed records count. Payment write/confirmation requires `Idempotency-Key`, per-obligation serialization, currency match and confirmed-total cap. An identical retry returns the original result; a different payload with the same key is 409.

`POST /obligations/{id}/evidence` and document upload return private IDs. `GET /evidence/{id}/download` and `GET /documents/{id}/download` require current membership and return a signed URL expiring in 60 seconds; already issued URLs remain usable until expiry. Never return permanent object URLs. Upload metadata retains original filename, MIME, size, SHA-256, uploader and timestamp. `GET /agreements/{id}/report` returns printable HTML, with a download disposition option; browser-based PDF export is P0, server PDF optional. Exclude credentials, private AI results and unrelated personal data.

Idempotency keys are scoped to authenticated user + operation, retain fingerprint and sanitized response metadata for 24 hours, and never store keys, AI prompts or credential-bearing bodies. Business uniqueness outlives these rows. Health responses are minimal. AI run history is requester-only; explicitly shared validated artifacts preserve run/provider/model/source provenance and are rechecked against membership before display.
