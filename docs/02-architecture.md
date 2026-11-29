# HLD and architecture decisions
**Baseline:** Foundation v1.2. Phase 1 implementation is in progress; runtime claims and blockers are tracked in docs/12-phase-1.md.
```mermaid
flowchart TD
 C[Client browser] --> W[Next.js UI]
 F[Freelancer browser] --> W
 W --> A[Go REST API]
 W --> S[Supabase Auth]
 A --> J[JWKS verification]
 A --> D[(PostgreSQL)]
 A --> V[Private evidence storage]
 A --> P[Document parser]
 P --> L[AI provider router]
 L --> O[Local Ollama]
 L --> B[Gemini or OpenAI BYOK]
 A --> R[Deterministic risk engine]
 A --> E[Audit and report service]
 E --> D
```
## Component boundaries
Go packages: auth, agreements, invitations, commitments, evidence, payments, risk, audit, reports, ai, persistence. HTTP handlers validate DTOs; services enforce authorization and transitions; repositories use explicit transactions. Frontend never writes domain tables directly. Use REST polling/refetch after mutations; no realtime infrastructure required.

Phase 1 currently implements Go packages for config, auth/JWKS, agreement-scoped authorization, database/migrations, canonical hashing, audit, idempotency, private storage adapters, and the HTTP platform/profile route. Agreement, invitation, obligation, payment, AI, report and risk service workflows remain planned. The trusted runtime DB login inherits grants from the non-login `promiseledger_app` role and does not bypass RLS; the service layer remains the authorization boundary. Browser clients receive no direct domain-table grants.
## Deployment
See docs/10-deployment.md for local and hosted diagrams, configuration and release gates. Supabase Auth is the selected identity baseline in both modes; use separate development and demo projects where quotas permit. Local Go connects to Ollama; hosted Go uses BYOK or manual mode. Never expose local Ollama publicly.
## ADRs
ADR-01 modular monolith: lower deployment overhead. ADR-02 relational versioning: strong consistency over event sourcing. ADR-03 superseded by ADR-08: optional provider routing. ADR-04 invitation linking: explicit consent over similarity matching. ADR-05 polling: simpler than websockets. ADR-06 private storage with short-lived access: no public evidence URLs. ADR-07 integer minor units and INR-only MVP: avoid rounding/currency ambiguity.
## Nonfunctional targets
Local CRUD p95 under 500ms on seeded 100 agreements, excluding uploads/inference; AI timeout 90s configurable; 10MB upload cap; 100 pages max; bounded text extraction. Targets to benchmark, not guarantees. Accessibility: keyboard navigation, labelled fields, visible focus. Logs structured with request IDs and no document contents.

## New ADRs
ADR-08: provider abstraction with local Ollama, Gemini and OpenAI; manual fallback, no automatic failover. ADR-09: request-only credentials P0, encrypted vault P1 to reduce secret exposure. ADR-10: Vercel/Render/Supabase hosted demo plus runnable local release. ADR-11: compute risk on reads using current UTC time; scheduled reconciliation optional because free services may sleep. ADR-12: bilateral external processing consent, scoped to provider and agreement.

## v1.2 transaction and service boundaries
All aggregate writes resolve membership and role, validate state/revision, lock the agreement row, perform domain changes and append audit events in one PostgreSQL transaction. Never hold that transaction across object storage or inference calls. For approval, insert a hash-bound approval under unique constraints; lock/re-read the version and both approvals; activate exactly once, instantiate obligations, update active pointer/revision, append audit, then commit. Amendment activation similarly locks the agreement, verifies it remains the sole open amendment and active parent, supersedes eligible obligations without deletion, creates/updates eligible obligations and atomically changes active pointer/revision. Concurrent stale operations return 409.

`GET /health/live` reports process liveness. `GET /health/ready` checks essential application/database readiness and returns 503 when unavailable; optional AI providers do not affect readiness. Public responses reveal no secrets or infrastructure detail. Evidence access authorizes current membership before issuing a private signed URL (60-second default); an issued URL remains usable until expiry. Local development uses hosted Supabase services and is not offline. Fully self-hosted infrastructure is outside P0.

## ADR record format
Each ADR must record context, decision, alternatives, rationale, consequences, status, and superseded decisions. The v1.1 ADR list is retained as summaries; missing historical alternatives/owners are unknown, not reconstructed. Expanded v1.2 decisions and statuses are in docs/11-phase-0.md.
