# Data model and ERD

Migration `0004_phase4c_byok.sql` extends the private run and personal preference provider checks. `agreement_ai_consents` binds each party's provider grant to the current notice and a revision. `user_ai_dispatch_limits` stores one one-minute dispatch window per personal profile. Both tables use forced RLS and revoke direct browser-role access. Existing documents, run history and artifacts keep their owner and agreement bindings. Keys stay out of the schema. [Phase 4C data boundary and rehearsal](16-phase-4c-byok.md)
**Baseline:** Foundation v1.2. Hosted Supabase reported PostgreSQL 17.12 by an independently executed read-only version query; the pinned local compatibility image is official `postgres:17.12-bookworm`. Migration `0001_foundation.sql` establishes the 16-table Phase 1 schema. Phase 3 adds `0002_phase3_closure_votes.sql` for bilateral closure votes and a nullable obligation link on evidence. Fresh-install, representative Phase 2 upgrade and mandatory Phase 3 workflow scenarios pass on isolated local PostgreSQL 17.12. This does not prove Supabase Auth/Storage or managed-role compatibility; hosted preflight and lifecycle gates remain open. Phase 3 transaction behavior is documented in `docs/03-workflows.md` and `docs/05-api.md`; local results are in `evidence/phase-3/docker-postgres-verification.md`.
```mermaid
erDiagram
 AGREEMENTS ||--o{ MEMBERSHIPS : has
 AGREEMENTS ||--o{ INVITATIONS : issues
 AGREEMENTS ||--o{ VERSIONS : contains
 VERSIONS ||--o{ APPROVALS : receives
 VERSIONS ||--o{ TERMS : defines
 AGREEMENTS ||--o{ OBLIGATIONS : tracks
 TERMS ||--o{ OBLIGATIONS : instantiates
 OBLIGATIONS ||--o{ SUBMISSIONS : receives
 SUBMISSIONS ||--o{ EVIDENCE : includes
 OBLIGATIONS ||--o{ PAYMENTS : settles
 PAYMENTS ||--o{ CORRECTION_APPROVALS : requires
 MEMBERSHIPS ||--o{ CORRECTION_APPROVALS : approves
 AGREEMENTS ||--o{ AUDIT_EVENTS : records
 AGREEMENTS ||--o{ DOCUMENTS : imports
 AGREEMENTS ||--o{ DISPUTES : records
 AGREEMENTS ||--o{ CLOSURE_VOTES : receives
```
## Logical schema (UUID PKs unless noted)
| Table | Key fields and constraints |
|---|---|
| profiles | id = auth subject, display_name |
| agreements | id, title, currency INR, state, active_version_id nullable, created_at, revision counter; deferred composite FK requires creator membership in same agreement |
| memberships | agreement_id, user_id, party CLIENT/PROVIDER; unique agreement+party and agreement+user |
| invitations | agreement_id, intended_email, party, token_digest unique, expires_at, consumed_at, revoked_at |
| versions | agreement_id, version_no unique per agreement, parent_id, change_type INITIAL/AMENDMENT, state DRAFT/PROPOSED/ACTIVE/SUPERSEDED/REJECTED/WITHDRAWN, canonical_schema_version, canonical_json, content_hash, author_id, created_at; editable only while DRAFT, immutable from PROPOSED onward |
| terms | version_id, stable_term_key, description, acceptance_criteria, due_at, review_days, payment_due_days, amount_minor >=0 |
| approvals | version_id, user_id, content_hash, approved_at; unique version+user |
| obligations | agreement_id, term_id, stable_term_key, state, accepted_at; unique agreement+stable_term_key for active obligations |
| submissions | obligation_id, author_id, revision_no, note, submitted_at, decision, reviewed_by, reviewed_at, reason |
| evidence | agreement_id, obligation_id nullable until staged evidence is submitted, submission_id nullable, private_object_key, original_filename, sha256, size_bytes, media_type, uploaded_by, uploaded_at |
| payments | agreement_id, obligation_id, reported_by, amount_minor 1..2^53-1, currency INR, reference, state, confirmed_by/at, disputed_by/at, replacement_of_payment_id, correction_request_hash |
| correction_approvals | payment_id (replacement), agreement_id, user_id, request_hash, approved_at; unique replacement+user; both approvals bind the same canonical request hash |
| documents | agreement_id, object_key, original_filename, media_type, size_bytes, sha256, parser_status, uploaded_by, uploaded_at |
| disputes | agreement_id, related_record_id, opened_by, reason, status, resolution |
| audit_events | agreement_id, sequence_no, actor_id, action, entity_type, entity_id, request_id, payload_schema_version, metadata_json, occurred_at, prev_hash, event_hash; unique agreement+sequence_no |
| closure_votes | agreement_id, active version_id, user_id, voted_at; one immutable vote per agreement member |
| idempotency_keys | actor_id, operation, key, request_fingerprint, sanitized_response_metadata, expires_at; unique actor+operation+key; 24h TTL |
## Invariants
Every child record belongs to the same agreement through composite foreign keys. No global client/provider role. Version JSON uses deterministic canonical serialization; approvals bind the version content hash. Draft terms may change; a trigger rejects term edits after proposal. The version trigger freezes proposed content and permits only documented lifecycle transitions. One active version and one open amendment are protected by partial unique indexes; the active pointer has a deferred composite FK and consistency triggers. Optimistic revision checks and aggregate locking remain service transaction requirements. Stable term keys preserve obligation history; superseded rows are retained.

Payment rows use integer paise, INR and a safe-integer upper bound compatible with the canonical JSON number profile. The payment guard permits only `REPORTED → CONFIRMED|DISPUTED` and `PENDING_CORRECTION_APPROVAL → REPORTED`, requires the CLIENT to report a normal payment, allows either member to request a linked correction, binds PROVIDER confirmation/dispute roles, verifies correction approvals from both agreement parties, rejects correction branches from non-disputed records, and serializes confirmed-total checks per obligation. Confirmed totals cannot exceed the originating term amount. Confirmed and disputed payment rows cannot be rewritten or deleted. Service transactions still must use idempotency and keep business changes and audit appends atomic.

Indexes include memberships(user_id), versions(agreement_id,version_no), obligations(agreement_id,state), terms(due_at), payments(obligation_id,state), and audit_events(agreement_id,sequence_no). RLS is enabled; direct browser roles receive no domain table privileges. The trusted non-login `promiseledger_app` role does not bypass RLS. Its transaction-local actor setting limits rows to that actor's agreements; the Go service remains responsible for role authorization. The security-definer RLS helper is scoped to the actor's own agreement membership. Migration execution has not yet been verified against a live PostgreSQL instance.
Audit hash chain is tamper-evident only relative to trusted checkpoints; a privileged DB operator could rewrite history. Restrict update/delete and export checkpoint hashes. No blockchain claim.

## AI schema additions
| Table | Fields / constraints |
|---|---|
| user_ai_preferences | user_id PK, provider, model, updated_at; no secret |
| agreement_ai_consents | agreement_id, user_id, provider, granted_at, revoked_at; unique agreement/user/provider; membership FK |
| ai_execution_runs | id, agreement_id, requester_id, operation, provider, model, status, started_at, finished_at, safe_error_code |
| ai_usage_records | run_id unique FK, latency_ms, input_tokens nullable, output_tokens nullable; no estimated charges presented as actual |
| ai_generated_artifacts | id, run_id, agreement_id, owner_id, validated_json, visibility PRIVATE/SHARED, created_at; explicit share action |
| user_ai_credentials (P1) | id, user_id, provider, ciphertext, nonce, key_version, created_at, updated_at; unique user/provider |
Extend ERD:
```mermaid
erDiagram
 PROFILES ||--o| USER_AI_PREFERENCES : configures
 PROFILES ||--o{ USER_AI_CREDENTIALS : owns
 PROFILES ||--o{ AGREEMENT_AI_CONSENTS : grants
 AGREEMENTS ||--o{ AI_EXECUTION_RUNS : contains
 PROFILES ||--o{ AI_EXECUTION_RUNS : requests
 AI_EXECUTION_RUNS ||--o| AI_USAGE_RECORDS : measures
 AI_EXECUTION_RUNS ||--o{ AI_GENERATED_ARTIFACTS : produces
```
P0 never persists credentials. Credential table is backend-only, deny browser access; owner and provider bound as authenticated encryption associated data. Private artifacts visible only to owner until shared with current members. All AI rows use membership checks and same-agreement foreign keys. Consent revocation blocks new dispatches; cannot recall already transmitted data. No raw prompts in run metadata.

## v1.2 implementation constraints
Use composite unique keys and foreign keys carrying `agreement_id` through child records so cross-agreement references cannot be represented. `memberships` has `UNIQUE(agreement_id,user_id)` and `UNIQUE(agreement_id,party)`. `versions` has `UNIQUE(agreement_id,version_no)` and composite parent/version keys. Add a partial unique index on `(agreement_id)` where `change_type='AMENDMENT'` and state is `DRAFT` or `PROPOSED`, enforcing one open amendment. Draft versions are editable; proposal freezes canonical payload/hash. `approvals` has `UNIQUE(version_id,user_id)` and references the approved content hash; a trigger or service transaction rejects mismatch with immutable version hash. Only `agreements.active_version_id` identifies the sole active version; a composite FK guarantees it belongs to that agreement. Activation changes the version's state and pointer atomically; previous active version becomes `SUPERSEDED` during amendment activation.

Obligations use `(agreement_id,stable_term_key,instance_no)` identity. Removed eligible obligations transition to `SUPERSEDED` and remain; an active-only partial unique index on `(agreement_id,stable_term_key)` excludes superseded rows. Amendments may affect only pending obligations with no submissions, evidence or payments. Payment rows store currency and positive integer minor units; currency must match the approved obligation/agreement currency. A transaction locks the obligation and ensures confirmed totals do not exceed its approved amount. Payment rows are immutable after reporting; disputed records remain immutable historical records. A correction is a linked replacement payment row, with state `PENDING_CORRECTION_APPROVAL` until both client and provider approve its exact amount/currency/request hash, then `REPORTED` for provider confirmation/dispute. The original is not mutated; `replacement_of_payment_id` expresses succession. Only confirmed records count. Client reports; provider confirms/disputes; both approve correction. Duplicate commands use idempotency and business constraints.

Idempotency uniqueness is `(actor_id,operation,key)` with request fingerprint and sanitized response metadata, 24-hour expiry. Same key/fingerprint returns original result; a different fingerprint is 409. Expired keys are lazily replaceable on reuse; a bounded maintenance cleanup helper uses `SKIP LOCKED`; no scheduled worker is required or implemented. Expiry never removes permanent business uniqueness. Agreement revision is checked optimistically and again after row lock. Audit insertion is in the same transaction as its domain mutation; application role is append-only.

## Canonical content and audit hashing
Agreement content uses schema version `1` and RFC 8785 JSON Canonicalization Scheme (JCS) over a versioned payload: agreement ID, currency, party role identifiers, ordered terms, stable keys, descriptions, acceptance criteria, UTC RFC 3339 timestamps, integer minor-unit amounts, and approved timing offsets. Exclude approvals, approval/database timestamps, actor display names and mutable UI fields; title is excluded unless treated as an approved term. Preserve meaningful array order; otherwise sort by stable key. Normalize strings to Unicode NFC before JCS. SHA-256 is over UTF-8 canonical bytes, lowercase hex. Store canonical schema version with hash. Verify by re-canonicalizing immutable payload and comparing digest before approval/activation/export; reject unsupported schema versions. Future versions require explicit compatibility readers and golden fixtures; never silently rehash old versions. Golden fixtures and expected digests are required tests before implementation.

Audit event schema version `1` canonical payload contains actor, agreement, action, target entity/type, UTC timestamp, request ID and sanitized metadata. Event hash is SHA-256 over versioned canonical event bytes plus prior hash. Trusted checkpoints are signed/exported outside the mutable database and periodically verified. A privileged database operator may rewrite events between checkpoints: this is tamper-evident relative to trusted checkpoints, not tamper-proof or legally certified.

## Phase 4B private input

Migration `0003_phase4b_private_ai.sql` applies owner and membership policies to `documents` and adds local AI preference, requester-only run, validated artifact and shared-projection tables. An immutable shared projection restricts deletion of its provenance. Document, run and artifact relationships bind the same agreement and owner. See the [implemented data and API contract](16-phase-4b.md#api-and-persistence).

## Privacy retention and deletion
Hackathon data is synthetic and the hosted demo displays a notice. Authorized owners may delete unapproved drafts and unreferenced uploads; referenced evidence and approved versions cannot be unilaterally deleted. Completed agreements may be archived. Account deletion disables authentication and removes profile/auth credentials where supported; shared agreement, approval, payment, evidence and audit records remain with a pseudonymous actor reference to preserve the other party's records and integrity. Retention duration and this conflict require privacy review before real-customer onboarding. No production or regulatory compliance claim.
