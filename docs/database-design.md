# Database design

The application uses PostgreSQL with agreement-scoped foreign keys, explicit transactions and transaction-local actor context. The hosted synthetic development ledger contains `0001`–`0004`. Migration `0005` is prepared and rehearsed only locally. The hosted development runtime uses the separately approved owner connection; the restricted login remains a public release gate. The migration runner maintains a separate `public.schema_migrations` ledger. [Hosted ledger](../evidence/phase-4c/hosted-acceptance.md#final-hosted-migration-ledger) · [Local restricted-role rehearsal](../evidence/phase-5/deployment-readiness.md#restricted-runtime)

| Migration | Schema and privilege changes |
|---|---|
| [0001 Foundation](../backend/internal/database/migrations/0001_foundation.sql) | 16 domain tables, version/integrity constraints, base RLS and a non-login `promiseledger_app` role. |
| [0002 Closure and evidence](../backend/internal/database/migrations/0002_phase3_closure_votes.sql) | Adds `closure_votes` and a nullable agreement-scoped obligation FK on `evidence`. |
| [0003 Private workspace](../backend/internal/database/migrations/0003_phase4b_private_ai.sql) | Adds owner-only document policy, parser and deletion metadata, four private AI tables and forced RLS on those new tables. |
| [0004 BYOK](../backend/internal/database/migrations/0004_phase4c_byok.sql) | Extends provider allowlists, revision-binds preference changes, and adds consent and per-user dispatch limits with forced RLS. |
| [0005 Restricted runtime](../backend/internal/database/migrations/0005_restricted_runtime.sql) | Adds narrow invitation, membership-lock and report participant helpers, and revises app-role grants. The separate [operator SQL](../scripts/production-runtime-role.sql) provisions the inheriting login after authorization. |

The 23 public application tables are shown below. The general-purpose `disputes` relation exists in the foundation and has no current route. The restricted-runtime migration removes the group’s access to it.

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
 OBLIGATIONS o|--o{ EVIDENCE : stages
 SUBMISSIONS o|--o{ EVIDENCE : includes
 OBLIGATIONS ||--o{ PAYMENTS : settles
 PAYMENTS ||--o{ CORRECTION_APPROVALS : requires
 MEMBERSHIPS ||--o{ CORRECTION_APPROVALS : approves
 AGREEMENTS ||--o{ AUDIT_EVENTS : records
 AGREEMENTS ||--o{ DOCUMENTS : imports
 AGREEMENTS ||--o{ DISPUTES : reserved
 AGREEMENTS ||--o{ CLOSURE_VOTES : receives
```
## Shared schema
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
| disputes | Reserved relation with typed link to exactly one payment, obligation or submission, plus opener, status and reason. |
| audit_events | agreement_id, sequence_no, actor_id, action, entity_type, entity_id, request_id, payload_schema_version, metadata_json, occurred_at, prev_hash, event_hash; unique agreement+sequence_no |
| closure_votes | agreement_id, version_id, user_id, voted_at; one immutable vote per member per version |
| idempotency_keys | actor_id, operation, key, request_fingerprint, sanitized_response_metadata, expires_at; unique actor+operation+key; 24h TTL |
## Invariants
Every child record belongs to the same agreement through composite foreign keys. No global client/provider role. Version JSON uses deterministic canonical serialization; approvals bind the version content hash. Draft terms may change; a trigger rejects term edits after proposal. The version trigger freezes proposed content and permits only documented lifecycle transitions. One active version and one open amendment are protected by partial unique indexes; the active pointer has a deferred composite FK and consistency triggers. Optimistic revision checks and aggregate locking remain service transaction requirements. Stable term keys preserve obligation history; superseded rows are retained.

Payment rows use integer paise, INR and a safe-integer upper bound compatible with the canonical JSON number profile. The payment guard permits only `REPORTED → CONFIRMED|DISPUTED` and `PENDING_CORRECTION_APPROVAL → REPORTED`, requires the CLIENT to report a normal payment, allows either member to request a linked correction, binds PROVIDER confirmation/dispute roles, verifies correction approvals from both agreement parties, rejects correction branches from non-disputed records, and serializes confirmed-total checks per obligation. Confirmed totals cannot exceed the originating term amount. Confirmed and disputed payment rows cannot be rewritten or deleted. Service transactions still must use idempotency and keep business changes and audit appends atomic.

Indexes include memberships(user_id), versions(agreement_id,version_no), obligations(agreement_id,state), terms(due_at), payments(obligation_id,state), and audit_events(agreement_id,sequence_no). RLS is enabled; direct browser roles receive no domain table privileges. The trusted non-login `promiseledger_app` role does not bypass RLS. Its transaction-local actor setting limits rows to that actor's agreements; the Go service remains responsible for role authorization. The security-definer RLS helper is scoped to the actor's own agreement membership. The synthetic hosted owner bypasses table RLS. Go membership and party-role checks remain mandatory in every runtime. Hosted restricted-role checks remain pending.
Audit hash chain is tamper-evident only relative to trusted checkpoints; a privileged DB operator could rewrite history. Restrict update/delete. Exported, trusted checkpoints are a deferred operational control. No blockchain claim.

## Private AI and cloud consent

| Table | Fields and scope |
|---|---|
| `documents` (extended in `0003`) | `parser_version` and `deleting_at`, plus composite agreement/document/uploader key. Current members can access only their own imports. |
| `user_ai_preferences` | Profile PK, `provider` and `cloud_revision`. Changing provider rotates the revision. The allowlist is `disabled`, `ollama`, `gemini` and `openai`. |
| `ai_execution_runs` | Agreement, requester, source document/selection/hash, operation, model, provider, status, timestamps, safe failure code and usage JSON. The source document and requester must match the same agreement/owner. |
| `ai_generated_artifacts` | One validated private JSON result per run, bound to the same agreement and owner. |
| `ai_shared_suggestions` | One explicitly shared immutable JSON projection per artifact. It preserves provenance via a restrictive FK. |
| `agreement_ai_consents` | Per agreement/member/provider PK with `notice_version`, `revision`, `granted` and `updated_at`. Member-scoped writes; current grants and revisions bind preview and dispatch. |
| `user_ai_dispatch_limits` | Profile PK with one one-minute window and up to six attempts across cloud providers and agreements, including metadata checks. |

```mermaid
erDiagram
 PROFILES ||--o| USER_AI_PREFERENCES : configures
 PROFILES ||--o| USER_AI_DISPATCH_LIMITS : limits
 MEMBERSHIPS ||--o{ AGREEMENT_AI_CONSENTS : grants
 MEMBERSHIPS ||--o{ AI_EXECUTION_RUNS : requests
 DOCUMENTS o|--o{ AI_EXECUTION_RUNS : provides_source
 AI_EXECUTION_RUNS ||--o| AI_GENERATED_ARTIFACTS : produces
 AI_GENERATED_ARTIFACTS ||--o| AI_SHARED_SUGGESTIONS : projects
```

Usage stays on the run row. P0 keeps provider credentials in request memory. Separate usage and encrypted credential tables were proposed and are outside the implemented schema. [Private history and sharing](ai-governance.md#private-history-and-selective-sharing)

## Constraints and transactional behavior
Use composite unique keys and foreign keys carrying `agreement_id` through child records so cross-agreement references cannot be represented. `memberships` has `UNIQUE(agreement_id,user_id)` and `UNIQUE(agreement_id,party)`. `versions` has `UNIQUE(agreement_id,version_no)` and composite parent/version keys. A partial unique index applies on `(agreement_id)` where `change_type='AMENDMENT'` and state is `DRAFT` or `PROPOSED`, enforcing one open amendment. Draft versions are editable; proposal freezes canonical payload/hash. `approvals` has `UNIQUE(version_id,user_id)` and references the approved content hash; a composite foreign key and service transaction bind the immutable version hash. Only `agreements.active_version_id` identifies the sole active version; a composite FK guarantees it belongs to that agreement. Activation changes the version's state and pointer atomically; previous active version becomes `SUPERSEDED` during amendment activation.

Obligations use `(agreement_id,stable_term_key,instance_no)` identity. Removed eligible obligations transition to `SUPERSEDED` and remain; an active-only partial unique index on `(agreement_id,stable_term_key)` excludes superseded rows. Amendments may affect only pending obligations with no submissions, evidence or payments. Payment rows store currency and positive integer minor units; currency must match the approved obligation/agreement currency. A transaction locks the obligation and ensures confirmed totals do not exceed its approved amount. Payment rows are immutable after reporting; disputed records remain immutable historical records. A correction is a linked replacement payment row, with state `PENDING_CORRECTION_APPROVAL` until both client and provider approve its exact amount/currency/request hash, then `REPORTED` for provider confirmation/dispute. The original is not mutated; `replacement_of_payment_id` expresses succession. Only confirmed records count. Client reports; provider confirms/disputes; both approve correction. Duplicate commands use idempotency and business constraints.

Idempotency uniqueness is `(actor_id,operation,key)` with request fingerprint and sanitized response metadata, 24-hour expiry. Same key/fingerprint returns original result; a different fingerprint is 409. Expired keys are lazily replaceable on reuse; a bounded maintenance cleanup helper uses `SKIP LOCKED`; no scheduled worker is required or implemented. Expiry never removes permanent business uniqueness. Agreement revision is checked optimistically and again after row lock. Audit insertion is in the same transaction as its domain mutation; application role is append-only.

## Canonical content and audit hashing
Agreement content uses schema version `1` and RFC 8785 JSON Canonicalization Scheme (JCS). The payload contains `agreement_id`, `currency`, `client_id`, `provider_id` and `terms`, with stable keys, descriptions, acceptance criteria, UTC RFC 3339 deadlines, integer minor-unit amounts and approved timing offsets. The title, approvals, database timestamps, display names and mutable UI fields are outside the payload. Initial proposals read terms in stable-key order. Amendments hash terms in the submitted order. JCS preserves array order and the implementation normalizes strings to Unicode NFC. SHA-256 covers the UTF-8 canonical bytes. The database stores the hash as bytes and the API returns lowercase hex. Approval re-canonicalizes the immutable payload, compares the digest and rejects unsupported schema versions. Reports show approved versions and hashes. Future schema versions require explicit compatibility readers and golden fixtures. The canonicalization suite includes golden fixtures and expected digests.

Agreement deadlines are nullable `timestamptz` instants with PostgreSQL microsecond precision. PostgreSQL stores the instant independently of the input location or offset. On read, the service converts deadlines to UTC before displaying or validating them for proposals. Submitted terms accept explicit zero offsets and reject nonzero offsets. The schema-1 serializer remains Go's UTC RFC 3339 representation with significant fractional digits, using the persisted microsecond value for initial proposals. The existing amendment path hashes validated submitted values directly. Callers should use microsecond precision or coarser to match stored instants. Approval continues to re-canonicalize the stored immutable `canonical_json` and verify its recorded hash. [UTC deadline remediation](../evidence/phase-6/utc-deadline-remediation.md)

Audit event schema version `1` canonical payload contains actor, agreement, action, target entity/type, UTC timestamp, request ID and sanitized metadata. The prior hash is a field in the versioned canonical event bytes before SHA-256. The Go audit helper normalizes UTC to PostgreSQL microsecond precision and appends under the agreement lock. A privileged database operator could rewrite the chain. External signed checkpoints and their custody and verification are deferred.

## RLS and the restricted runtime

The production login inherits `promiseledger_app` and has no ownership, administrative-role path, `BYPASSRLS` or `CREATE` privilege in the public schema. Startup validates effective role safety and RLS. Migration `0005` grants only the necessary operations and removes effective browser and service-role execution of the three new security-definer helpers. The invitation helper checks the matching digest and verified email before membership exists. The other helpers acquire agreement-scoped membership locks and return participant labels for reports. The API still applies verified identity and role checks. [Runtime grants and smoke gates](deployment.md#database-and-tls)

## Privacy, retention and deletion

See [the hackathon privacy policy](security.md#privacy-retention-and-deletion-policy-hackathon). Private imports can be deleted by the uploader when shared provenance is absent. Shared approvals and referenced evidence must be retained for record integrity.
