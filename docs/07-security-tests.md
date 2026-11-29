# Security, privacy and verification
**Baseline:** Foundation v1.2. Demonstration only; not production-ready.
## Threat model
| Threat | Control / test |
|---|---|
| Cross-agreement IDOR | membership on every object lookup; third-account negative tests |
| Invite theft/replay | 256-bit random token, digest at rest, expiry, verified email, single-use atomic redemption; redact URLs from logs |
| Stale approval | immutable versions, hash binding, revision checks, concurrent approval test |
| Malicious upload | size/type/magic validation, bounded parser, private storage, no execution, attachment download, reject encrypted/unsupported files |
| Prompt injection | no tools, schema validation, human approval, adversarial fixtures |
| Payment duplication | idempotency and row lock; concurrent confirmation test |
| Audit tampering | append-only restricted role, hash verification and export checkpoints |
| Credential leakage | env examples only, secret scanning, no service keys in UI, synthetic demo data |
| JWT forgery | verify issuer/audience/signature/expiry via trusted JWKS; fail closed |
| Abuse | per-user rate limits, bounded uploads and inference, exact CORS origins |
## Test matrix
T01 two users join same agreement (R01); T02 expired/replayed/wrong-email invite rejected (R01); T03 unauthorized read/write denied across every endpoint (R01); T04 manual/import draft and AI disabled fallback (R02,R10); T05 stale approval and version diff (R03); T06 concurrent approvals activate once (R04); T07 submission revision and acceptance (R05); T08 duplicate payment and overpayment rejected (R06); T09 amendment preserves completed records (R07); T10 boundary-time overdue calculations (R08); T11 report totals and audit integrity (R09); T12 malformed model JSON and prompt injection (R10); T13 invalid upload and private download; T14 restart persistence; T15 closure requires both votes and settlement.
Unit tests for rules and validators; integration tests against actual PostgreSQL migrations; Playwright two independent browser contexts plus unauthorized user. CI runs go test, go vet, frontend lint/typecheck/build and integration/E2E where configured. Never mark skipped tests passed. Use synthetic data. Release gate: all P0 acceptance tests pass, no unresolved critical/high security defects, reproducible setup, evidence pack reviewed.
## Privacy
Only authorized parties access shared documents. No public indexing or training uploads. Document retention and deletion policy must be defined before real customer use; demo uses synthetic data only. No claim of regulatory compliance or legally binding signature certification.

## Additional security and release tests
| ID | Test |
|---|---|
| T16 | Request-only keys absent from DB, browser persistence, logs, traces and errors; cross-user credential access denied. |
| T17 | Missing/revoked bilateral consent blocks cloud dispatch; local/manual mode still works. |
| T18 | Fixed endpoints reject arbitrary URLs, redirects and unsupported models; cloud Ollama disabled. |
| T19 | Invalid key, quota, timeout and malformed output yield safe errors and manual fallback without silent provider switch. |
| T20 | HTTPS frontend/API, exact CORS, JWT issuer/audience, private storage and TLS database smoke tests. |
| T21 | Backend restart/cold start preserves data and correctly computes overdue risk without scheduler. |
| T22 | P1 vault: nonce uniqueness, tamper rejection, owner isolation, replace/delete and rotation failure handling. |
| T23 | Private AI artifact cannot be read by counterparty until explicitly shared; nonmember always denied. |
| T24 | Real local inference benchmark; cloud live test only with authorized key; distinguish mocks and skipped tests. |
Trust boundary: browsers are untrusted; Go API alone handles credentials; private DB and storage require scoped access; cloud provider is an external processor. Redact Authorization and AI key fields at ingress and application layers; do not log request bodies. Demo uses synthetic agreements only.

## Privacy, retention and deletion policy (hackathon)
The hosted service must visibly identify itself as a demonstration; all public demo agreements and evidence are synthetic. No real confidential agreements, credentials, personal data or raw private Codex transcripts in repository/evidence. Unapproved drafts and unreferenced uploads may be deleted by their authorized owner. Approved versions and referenced evidence cannot be unilaterally deleted. Completed agreements may be archived. Account deletion disables login and removes identity/profile credentials where supported; shared agreement, approval, payment, evidence and audit records remain with a pseudonymous actor reference to preserve the other party's record and audit continuity. Document deletion requests and retention duration remain a pre-real-customer policy decision; real-customer onboarding is blocked pending privacy/retention review. No regulatory compliance or production-readiness claim.

All document/evidence objects are private. Every download checks current membership and authorization before issuing a 60-second signed URL. Issued URLs remain usable until expiry even if access is revoked afterward; minimize this exposure and never issue permanent public URLs. Preserve original filename, MIME type, size, SHA-256, uploader and upload timestamp.

## Phase 1 foundation verification

Phase 1 adds automated unit tests for configuration rejection, JWT signature/issuer/audience/expiry, agreement-scoped role resolution, JCS/NFC hashing, audit hash verification, idempotency fingerprinting, standard health/CORS/auth responses, and storage authorization/path/type/size/content checks. These unit tests use synthetic data and in-memory transports. PostgreSQL migration/RLS/payment-guard/idempotency replay/audit concurrency tests are wired to `TEST_DATABASE_URL`; they are not evidence of execution unless they ran against a dedicated database. Supabase public JWKS/Auth settings were checked read-only; real account flows, redirect allowlist, database, private bucket and browser integration remain separate checks. See `evidence/phase-1/` for actual results.
