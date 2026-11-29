# Phase 0 risk register

| ID | Risk | Severity | Mitigation/owner | Status |
|---|---|---|---|---|
| RSK-01 | Authorization or concurrency defect exposes/mutates shared agreement | Critical | Composite constraints, membership checks, transaction locking, negative/concurrent tests; implementation phase | Open |
| RSK-02 | Ollama service/model unavailable or model inadequate | High | Run real synthetic benchmark before selecting model | Service/API responded; zero installed models; inference blocked |
| RSK-03 | Supabase Auth, database, Storage, RLS, TLS/pooler or redirect setup incompatible | High | Finish read-only/live integration checks with authorized backend credentials and dedicated test DB | Public Auth settings and ES256 JWKS verified; DB, real account, redirects and Storage unverified |
| RSK-04 | Exact one-month Build with Codex event rules, lifecycle names, cutoff and eligibility unknown | High | User must provide exact official event/Devpost materials; compare before release planning | Open; official OpenAI Build Week 2026 found but appears to be a different July event |
| RSK-05 | Vercel Hobby use not eligible for hackathon demo | High | Confirm eligibility or plan alternative; do not assume free | Open |
| RSK-06 | 60-hour plan insufficient for full P0 | High | Vertical slice; defer P1; explicit scope approval if needed | Open |
| RSK-07 | Retention/account-deletion conflict mishandled | High | Synthetic-only demo; privacy review before real users | Open/gated |
| RSK-08 | Signed URL usable after revocation until expiry | Medium | 60s TTL, warn and minimize issuance | Accepted residual |
| RSK-09 | Privileged DB actor rewrites audit chain | Medium | External signed checkpoints; not tamper-proof | Application chain foundation exists; trusted checkpoint signing/custody deferred |
| RSK-10 | Render sleep/cold start affects demo and synchronous calls | Medium | Measure, clear loading behavior; no fake keepalive | Open |
| RSK-11 | Migration SQL, triggers, RLS and payment/idempotency/audit concurrency behavior are not verified on PostgreSQL | Critical | Run integration suite against a dedicated disposable PostgreSQL database before any workflow uses the schema | Blocked: no local server, Docker engine, psql or TEST_DATABASE_URL |
| RSK-12 | Auth/profile lifecycle cannot be proven with real Supabase account; frontend protected shell and API profile remain integration-unverified | High | Configure authorized synthetic test accounts and exact redirect allowlist; execute browser smoke test | Blocked: no sign-in was authorized and no test credentials were available |
| RSK-13 | Private Storage bucket, policies, signing and backend credential unavailable | High | Configure private bucket and server-only key; validate with synthetic object on authorized test project | Blocked; no Storage call made |
| RSK-14 | GitHub workflow may fail in hosted environment despite local checks | Medium | Run CI on authorized remote after push is authorized | Workflow configured; not hosted-run |
| RSK-15 | User's overall ~60-hour schedule remains aggressive for P0 end-to-end and security verification | High | Prioritize vertical slice, retain security gates, request explicit scope decision if schedule cannot fit | Open |
