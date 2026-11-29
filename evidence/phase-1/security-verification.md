# Security verification

- Config and JWT verifier unit tests passed for validation and token rejection/verification paths; JWKS operations in tests use an in-memory HTTP transport. Live public Auth JWKS read-only check separately confirmed ES256. No actual session token was collected or stored as evidence.
- Agreement membership/role helpers have unit tests. Database isolation test is present but skipped without PostgreSQL. No user-supplied party role is accepted by the profile route; no agreement routes exist yet.
- Exact CORS origin allowlist is enforced; credentialed CORS is disabled because browser-to-API requests use bearer tokens. Request IDs are generated server-side; safe API errors do not expose dependency details. Logs omit bodies/tokens/keys.
- Canonical payload helper normalizes strings/keys to NFC, detects duplicate/normalization-colliding keys, uses JCS and SHA-256; unit fixtures passed. Hash does not include presentation or approval timestamps.
- Audit append/hash helpers are implemented. Database transaction/lock behavior and trusted external checkpoint signing are not verified/implemented.
- Idempotency stores a fingerprint and caller-sanitized response metadata, not raw request bytes; no database replay test ran. Credential/content redaction remains dependent on future handlers only passing whitelisted metadata.
- Storage helper tests cover authorization, allowlist, server-generated paths and signed URL checks; live private bucket verification is blocked. No permanent public evidence URL route exists.
- Git ignored both existing local `.env` files and did not track them. Secret scan result is in the command log; scanner scans files eligible for Git and flags tracked private environment files. No secrets were committed in Phase 1 changes.
- No deployment, production use, real agreement data, regulatory-compliance assertion or tamper-proof audit claim.

Residual: database-backed tests are a critical release gate. Supabase project/Auth config and actual browser flows remain live-integration blockers. Signed URLs can be used until the 60-second expiry even if membership is later revoked.
