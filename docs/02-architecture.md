# HLD and architecture decisions
**Baseline:** Foundation v1.2. Phase 1 hackathon MVP acceptance and explicit limitations are tracked in docs/12-phase-1.md.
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
 L --> C1[Exact confirmation and bilateral consent]
 C1 --> B[Gemini or OpenAI with requester key]
 B --> G[Grounded private suggestions]
 O --> G
 A --> R[Deterministic risk engine]
 A --> E[Audit and report service]
 E --> D
```
## Component boundaries
Go packages: auth, agreements, invitations, commitments, evidence, payments, risk, audit, reports, ai, persistence. HTTP handlers validate DTOs; services enforce authorization and transitions; repositories use explicit transactions. Frontend never writes domain tables directly. Use REST polling/refetch after mutations; no realtime infrastructure required.

Phase 1 implemented Go packages for config, auth/JWKS, agreement-scoped authorization, database/migrations, canonical hashing, audit, idempotency, private storage adapters, and the HTTP platform/profile route. The hackathon MVP may use the existing Supabase owner connection for API runtime, which bypasses table RLS and owner-targeted privilege restrictions. The Go API must explicitly authorize every operation. The restricted `promiseledger_app` role and RLS policies remain in the migration for later hardening. Browser clients receive no direct domain-table grants.

Phase 2 adds initial agreement, invitation, draft-version and approval handlers to the existing HTTP platform. They use the same PostgreSQL transaction helper, membership checks, canonical hashing and audit append. The existing 16-table migration supports this slice without a schema change. In the approved owner-runtime MVP exception, table RLS is bypassed; membership and creator checks in these handlers are the effective application boundary. Live cross-account verification remains an acceptance gate; see `evidence/phase-2/README.md`. Submission, payment, amendment, evidence-route, AI, report and risk workflows remain later-phase work.
## Deployment
See docs/10-deployment.md for local and hosted diagrams, configuration and release gates. Supabase Auth is the selected identity baseline in both modes; ADR-18 uses one existing Supabase project for the synthetic hackathon MVP. Local Go connects to Ollama; hosted Go uses BYOK or manual mode. Never expose local Ollama publicly.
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

## ADR-18 — Single-project hackathon database connection (approved 2026-11-30)

**Context:** The existing Supabase Session Pooler login reaches PostgreSQL, but `verify-full` requires a separately trusted CA and a restricted runtime login is not provisioned. These prerequisites delayed Phase 1 functional verification.

**Decision:** For this synthetic-data hackathon MVP, use the existing single Supabase project and Session Pooler port 5432. The explicit `migrate` command uses `MIGRATION_DATABASE_URL` when set and otherwise `DATABASE_URL`; normal API startup never migrates. Remote PostgreSQL must use encrypted `sslmode=require`, `verify-ca`, or `verify-full`. A separately downloaded CA, separate migration login, restricted runtime login, Docker and `TEST_DATABASE_URL` are optional for this MVP. Frontend uses the publishable API key; backend Storage uses the secret API key; user JWT verification remains separate.

**Alternatives and rationale:** The v1.2 least-privilege design with `verify-full`, a restricted runtime login and isolated test database remains the stronger production target. The user explicitly chose the simpler standard Supabase connection to complete Phase 1 and prioritize product work without removing existing security code.

**Consequences:** `sslmode=require` encrypts traffic but does not authenticate the server certificate or hostname. The Supabase owner login bypasses table RLS and owner privilege restrictions, including audit/approval write limits. The current `/api/v1/me` scopes its SQL to the verified JWT subject; all future domain routes must enforce membership and party role in Go before reads or writes. Structural RLS presence is not runtime RLS enforcement with this login. Seven write/concurrency integration tests remain skipped unless a disposable `TEST_DATABASE_URL` is provided. This is a demonstration-only exception, not production readiness.

**Status:** Approved by the user's 2026-11-30 MVP revision. It narrows the operational requirements of ADR-10/Phase 1 for the hackathon; it does not remove the v1.2 schema, RLS, JWT, private Storage, audit, canonical hash, or idempotency designs.

## ADR-19 — Phase 1 hackathon authentication acceptance (approved 2026-11-30)

**Context:** Phase 1's remaining functional gate was a real Supabase account browser session and authenticated Go profile retrieval. The developer supplied two synthetic, preconfirmed Auth accounts but no test inbox.

**Decision:** Accept successful login, authenticated profile retrieval, dashboard restoration, logout, unauthorized rejection and basic two-account isolation as the mandatory Phase 1 hackathon MVP authentication checks. Test registration email delivery and inbox verification later without disabling email verification. Preserve the existing JWT, API authorization and private Storage controls. The seven isolated PostgreSQL integration tests were deferred at the Phase 1 boundary and later executed successfully against disposable PostgreSQL 18 during Phase 2 verification. Strict database server identity verification, separate restricted runtime/migration logins, production security audit and agreement-level Storage authorization remain explicit deferred checks, never reported as passed.

**Alternatives and rationale:** Requiring a test inbox or new test infrastructure before closing the functional MVP was considered. The existing preconfirmed accounts exercised the implemented Auth and profile lifecycle without changing the application or global Supabase email policy.

**Consequences:** This classification establishes a synthetic hackathon MVP foundation, not production readiness. The owner database connection still bypasses RLS, and the unexecuted database and email-delivery checks remain risk items. Agreement membership and Storage authorization must be verified when those workflows exist.

**Status and supersession:** Approved by the user's Phase 1 authentication follow-up. It supersedes the earlier Phase 1 acceptance requirement for an inbox-driven registration test; it does not supersede Foundation v1.2 product rules or ADR-18's infrastructure limitations. Execution evidence is in `evidence/phase-1/auth-acceptance.md`.

## ADR-20 — Phase 4A local extraction and cloud consent cutoff (approved 2026-12-07)

**Context.** The readiness audit identified a local extraction slice and a later external-processing race between consent changes and an outbound call.

**Decision.** Approve Phase 4 Entry and 4A only. Preserve ADR-08, ADR-09 and ADR-12. Implement development-only synthetic TXT extraction with a test-only HTTP fixture and server-configured loopback Ollama. Preview and explicitly confirm exact text. Keep validated suggestions advisory. Copy selected values into the existing editor, where ordinary save, immutable proposal and bilateral approval still apply.

**Cloud consent decision.** Committed dispatch admission is the cutoff. Revocation committed before admission blocks the call. Revocation afterward cannot recall transmitted data. Revocation while inference is pending prevents artifact persistence and exposure. This governs later cloud work. Request-only BYOK remains P0 and the opt-in vault remains P1.

**Alternatives and rationale.** A persisted preview and consent schema would introduce later-phase work before the local extraction can be evaluated. Bounded, one-shot, process-local previews give this milestone an explicit admission boundary with no new tables. Existing deterministic draft handlers preserve human control.

**Consequences and status.** The development process has one inference slot. Previews expire, may be replaced and are lost on restart. Hosted AI and Phase 4B onward require separate authorization. Phase 3 hosted acceptance remains open. [Phase 4A evidence](../evidence/phase-4/README.md)

## ADR-21 — Phase 4B private source and sharing boundaries (2026-12-10)

The developer authorized the original private-input 4B milestone. Retain the 4C and 4D cloud milestones and the separately approved P1 vault. ADR-09, ADR-12 and ADR-20 continue to govern credential handling and cloud consent.

Use the existing private Storage boundary and bind imported documents and private artifacts to the requester and agreement. Require current membership and owner identity for original reads and downloads. Confirm an exact canonical page or excerpt before local inference. Parse static PDFs in a bounded local subprocess and preserve exact page citations. Persist a validated advisory artifact and limited requester-only run metadata. An explicit, digest-confirmed share creates a separate immutable projection of selected fields and provenance for current members. The existing draft, proposal, audit and approval handlers retain authority over official versions. [Phase 4B contracts](16-phase-4b.md)

## ADR-22 — Synthetic hosted development cutover (2026-12-12)

The developer approved the existing Supabase project as the primary development environment. Keep Go, Next.js and Ollama local and reserve Docker PostgreSQL for isolated tests. The private AI workspace can use hosted persistence only in local development, with an explicitly configured project reference, a matching Supabase origin and Session Pooler tenant, verified TLS, and BYOK disabled. The API remains on loopback in private AI mode.

The two reviewed migration bundles apply `0002` and `0003` in separate transactions and preserve their original checksums. They remove inherited access to the new private tables within each transaction. The existing `postgres` owner login and Go authorization boundary carry forward for synthetic testing. Before public deployment, verify persistent TLS in the actual runtime, enable SSL enforcement and complete the remaining security and privacy gates. [Hosted integration and H2A decision](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md)

The migration CLI now requires the explicit migration URL and exact target fields. ADR-18's earlier runtime URL fallback is superseded.

## ADR-23 — Phase 4C request-only cloud providers (authorized 2026-12-12)

Implement Gemini and OpenAI in the same phase, superseding the earlier proposed adapter split. Permit opt-in cloud inference from the local, loopback development application using the verified development datastore. This updates the BYOK-disabled restriction in ADR-22 for explicitly enabled Phase 4C. Private AI deployment remains gated. ADR-08, ADR-09, ADR-12 and ADR-20 remain in force.

Use fixed HTTPS endpoints with one allowlisted model per provider and reuse deterministic line selection, private history and sharing. OpenAI uses Chat Completions with strict JSON schema, and Gemini uses GenerateContent with JSON schema. Persist provider preference, grant revisions, quota and run metadata. The requester credential stays in the browser workspace and request lifetime only. Use the committed dispatch admission cutoff. Recheck access immediately before transport and serialize result authorization with consent updates and membership checks. Authorization for hosted migration `0004` is separate. [Provider and consent sequence](16-phase-4c-byok.md)

## ADR-24 — Restricted production runtime and manual-first release (2026-12-14)

Use the same Vercel, Render and Supabase architecture. The production Go service requires `verify-full` and a dedicated `promiseledger_runtime` login in `promiseledger_app`, with no table ownership or RLS bypass. Keep privileged migration credentials outside the service. The additive `0005` migration scopes the minimum pre-membership invitation lookup, membership locks and report labels that need narrowly defined database helpers. Application reads use the existing transaction actor context. The Linux Docker image bundles the patched Go toolchain output and the pinned PDF runtime.

The production workspace preserves the established private-document and advisory boundaries. Start the public demo with BYOK off and Ollama disabled. The operator may later enable BYOK under the existing requester-owned credential, one-shot confirmation and bilateral permission rules. Hosted migration and login changes, SSL enforcement and public deployment remain separately authorized operator actions. [Production runbook](17-production-deployment.md) · [Phase 5 evidence](../evidence/phase-5/deployment-readiness.md)
