# Phase 0 risk register

| ID | Risk | Severity | Mitigation/owner | Status |
|---|---|---|---|---|
| RSK-01 | Authorization or concurrency defect exposes/mutates shared agreement | Critical | Composite constraints, membership checks, transaction locking, negative/concurrent tests; implementation phase | Open |
| RSK-02 | Ollama service/model unavailable or model inadequate | High | Run real synthetic benchmark before selecting model | Blocked: service unavailable |
| RSK-03 | Supabase auth/storage/RLS/TLS setup incompatible | High | Non-production spike before Phase 1 schema commitment | Blocked: no authorized credentials/project |
| RSK-04 | Hackathon rules/deadline/eligibility unknown | High | Confirm from organizer's official materials | Open/unverified |
| RSK-05 | Vercel Hobby use not eligible for hackathon demo | High | Confirm eligibility or plan alternative; do not assume free | Open |
| RSK-06 | 60-hour plan insufficient for full P0 | High | Vertical slice; defer P1; explicit scope approval if needed | Open |
| RSK-07 | Retention/account-deletion conflict mishandled | High | Synthetic-only demo; privacy review before real users | Open/gated |
| RSK-08 | Signed URL usable after revocation until expiry | Medium | 60s TTL, warn and minimize issuance | Accepted residual |
| RSK-09 | Privileged DB actor rewrites audit chain | Medium | External signed checkpoints; not tamper-proof | Open design detail |
| RSK-10 | Render sleep/cold start affects demo and synchronous calls | Medium | Measure, clear loading behavior; no fake keepalive | Open |

