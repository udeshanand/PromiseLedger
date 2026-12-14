# Foundation v1.2 — Phase 0 findings and completion status

**Historical record.** Status, commands and decisions reflect the original phase. Current contracts are linked from the [evidence index](../README.md).

**Date:** 2026-11-29. **Status:** Phase 0 partially complete; Phase 1 not authorized or started. This is the single current proposed baseline alongside docs 01–10, not a competing architecture.

## Revision and decision record

v1.2 incorporates the user's approved business, data-integrity, privacy, AI, health, feasibility and evidence requirements. Full revision summary is in README.md. The old ADR-01–12 short decisions remain part of the history. Context/alternatives/owners not present in v1.1 are marked unknown rather than invented.

| ADR | Context and decision | Alternatives and rationale | Consequences/status |
|---|---|---|---|
| 01 Modular monolith | One Go modular monolith and Next.js UI. | Microservices rejected in the v1.1 summary for solo deployment overhead; no fuller alternatives record existed. | One deployable API; accepted baseline, proposed. |
| 02 Relational versioning | PostgreSQL transactions and version rows. | Event sourcing rejected in v1.1 summary for consistency; details historically unavailable. | Relational constraints/locking required; proposed. |
| 03 Provider routing | Superseded by ADR-08. | Historical alternatives unavailable. | Not current. |
| 04 Invitation linking | Explicit invite/consent rather than identity similarity matching. | Auto matching rejected to avoid false joins; expanded rationale not captured originally. | Invite is verified-email bound and single-use; proposed. |
| 05 Polling | REST polling/refetch. | WebSockets rejected for lower complexity; historical detail limited. | No realtime dependency; proposed. |
| 06 Private storage | Private objects and short-lived authorized access. | Public URLs rejected for confidentiality; details expanded in v1.2 docs. | Membership check and 60s signed URL; proposed. |
| 07 Currency | INR-only MVP and integer minor units. | Multi-currency deferred to reduce ambiguity; proposed. |
| 08 Provider abstraction | Ollama local, Gemini/OpenAI user BYOK, manual fallback; no auto failover. | Platform key/automatic fallback rejected for ownership, consent and billing boundaries. | Four explicit modes; proposed. |
| 09 Credential lifecycle | Request-only key P0; encrypted vault P1. | Persisted P0 key rejected to reduce exposure. | No P1 vault in Phase 0; proposed. |
| 10 Deployment | Vercel/Render/Supabase target plus runnable local configuration. | Alternatives not documented in v1.1; current free-tier constraints impose eligibility and cold-start risks. | No deployment in Phase 0; proposed. |
| 11 Risk calculation | Compute overdue on read using UTC. | Scheduled worker unnecessary for correctness and may sleep. | Read-time consistency; proposed. |
| 12 External processing | Agreement/provider bilateral consent plus requester confirmation. | One-sided consent rejected for shared content privacy. | Recheck directly before dispatch; proposed. |
| 13 Content hash | Versioned JCS canonical payload + SHA-256. | Ad hoc serialization rejected for inconsistent hashes. | Golden fixtures, explicit schema evolution; proposed. |
| 14 Audit chain | Append-only transactional events and external trusted checkpoints. | Claiming immutable ledger/blockchain rejected; a DB admin can rewrite between checkpoints. | Tamper-evident only relative to checkpoints; proposed. |
| 15 Idempotency | Actor+operation key, fingerprint, 24-hour record. | Permanent key rows rejected as unnecessary; business uniqueness remains durable. | Sanitized result replay; proposed. |
| 16 Amendment constraints | One open proposal; only untouched pending obligations may change; removed rows superseded. | Rewriting submitted/accepted/paid obligations rejected to preserve history. | Additional work is new obligations; proposed. |
| 17 Privacy/retention | Synthetic demo, protected approved/shared records, archive completed, account removal pseudonymizes shared actor. | Destructive shared deletion rejected to protect counterparty/audit; legal retention term remains unreviewed. | Real-customer onboarding gated; proposed. |

## Initial report's 17 gaps — resolution/deferral matrix

| # | Gap | v1.2 disposition |
|---:|---|---|
| 1 | Creator/invite roles | Resolved: creator selects role; backend derives opposite role; invite only to vacancy; self/duplicate blocked; no transfer/replacement P0. |
| 2 | Amendment mapping/activation | Resolved: one open proposal, exact version/hash approvals, active base remains, locked atomic pointer/revision change; only untouched pending obligations affected; removed rows superseded. |
| 3 | Dispute scope | Resolved: payment dispute remains P0; correction linked replacement with both approvals; general notes/management P1. |
| 4 | Evidence/report download | Resolved: authorize then 60s signed URL, private object; downloadable printable HTML and browser PDF; URL remains live until expiration. |
| 5 | Original retention | Resolved for hackathon policy: preserve metadata/hash, owner deletion only for unapproved drafts/unreferenced uploads; no unilateral deletion of approved/referenced records. |
| 6 | Privacy deletion | Documented policy; retention duration and privacy review are deferred/block real customer onboarding. |
| 7 | Health endpoints | Resolved: live and ready; essential dependencies only for ready, 503; AI excluded. |
| 8 | Local infra hybrid | Resolved: local frontend/API/Ollama still uses hosted Supabase; not offline; self-hosting excluded P0. |
| 9 | Schema implementation precision | Resolved at logical level: composite FKs/uniques, partial indexes, superseded strategy, payment currency, optimistic revision, audit transaction. Must be implemented/tested in later phase. |
| 10 | Canonical hash | Resolved: schema v1 JCS + NFC + SHA-256, include/exclude/order/time/money/verification/evolution specified; golden tests required later. |
| 11 | Audit checkpoints | Resolved at design level: canonical event v1 hash chain, external signed checkpoints; not tamper-proof/legal certification. Key custody/frequency remain deployment decisions. |
| 12 | P1 vault operations | Deferred P1; requirements now include rotation, loss, deletion, backup implications. No vault implementation in Phase 0. |
| 13 | AI history visibility | Resolved: requester-only private history; explicitly shared artifact carries provenance. |
| 14 | Consent/provider UX | Resolved: provider-specific consent, display selected provider and payload, explicit confirmation, provider switch consent, revocation and recheck. |
| 15 | Connection test quota | Resolved: synthetic only, explicit user initiation, quota warning, rate limit. |
| 16 | Citation source format | Resolved: document/hash/page/offsets/quote/schema; offsets on normalized NFC/LF extraction; TXT page null; quote validation. |
| 17 | Lifecycle, eligibility, ADR completeness | Partially resolved: official sources reviewed; exact event rules remain unverified; ADR historic context/alternatives marked unknown; no invention. |

## Feasibility checks (actual observations)

Repository inventory before: 12 Markdown files (AGENTS, README, docs 01–10), no application source, manifests, migrations or tests, no Git metadata. Git was initialized during this authorized Phase 0. After edits, see completion report for exact inventory.

| Tool | Observed result | Meaning |
|---|---|---|
| Go | `go version go1.25.0 windows/amd64` | Installed; no project code to compile. |
| Node | `v22.18.0` | Installed; no frontend project. |
| npm | `10.9.3` | Installed; no package manifest. |
| Git | `2.51.0.windows.1` | Installed. Identity observed as `Udesh kumar`, `udeshk28@gmail.com`; no identity change. |
| Ollama CLI | client `0.40.19`; warning could not connect to running instance | CLI present, server/model availability not verified; live inference blocked. Do not infer installed models. |
| Docker | `29.2.1` | Installed; no containers launched. |
| Supabase | No credentials supplied/located or connectivity check authorized | Live Auth/JWKS/Postgres/Storage/TLS/RLS/pooling/redirect validation blocked. Required: dedicated non-production project, scoped credentials, exact allowed checks. No resources/migrations created. |
| Mermaid | Source inspected only; no renderer/tooling confirmed | Syntax/render verification not performed. |
| Tests/build | Not run; no source or manifests | Not applicable in documentation-only Phase 0. |

Observed commands: `Get-ChildItem -Force`; `Get-ChildItem -Recurse -File`; `git --version`; `git config --get user.name`; `git config --get user.email`; `go version`; `node --version`; `npm --version`; `ollama --version`; `docker --version`; `git init`; `git status --short --branch`; `Get-Command mmdc -ErrorAction SilentlyContinue`; `git diff --check`. Version outputs are recorded above. `git init` created the local repository; `git diff --check` returned no whitespace errors. `mmdc` was not found. These are environment/documentation checks, not application tests.

Ollama setup when authorized: start local Ollama service, verify `ollama list`, explicitly pull an approved model (candidate `qwen2.5:3b`), then run a synthetic structured-output extraction and JSON/schema/source validation; record actual model and latency. Missing service/model means blocked, not a fabricated result.

### Hosted target and hackathon verification

Official pages checked 2026-11-29:

- Vercel Hobby documentation and terms restrict Hobby usage to personal/non-commercial use: [Vercel Hobby](https://vercel.com/docs/plans/hobby), [Vercel Terms](https://vercel.com/legal/terms). Hackathon/public demo eligibility is not established; confirm with organizer/platform or use an eligible plan.
- Render documents free services spin down after 15 minutes idle, take about a minute to restart, have ephemeral filesystems, and warn free instances are not for production: [Render free services](https://render.com/docs/free).
- Supabase currently lists Free at $0, 500 MB database and 1 GB storage, with projects pausing after one week inactivity; limits can change: [Supabase pricing](https://supabase.com/pricing).
- Supabase documents JWKS verification and key caching/rotation implications: [JWT signing keys](https://supabase.com/docs/guides/auth/signing-keys), [JWT guide](https://supabase.com/docs/guides/auth/jwts).
- Search did not establish an authoritative official listing for the exact “Build with Codex” challenge/rubric/deadline in this submission context. The README's user-provided Razorpay source/rubric is not verified official challenge evidence. Eight lifecycle labels, judging, public repo/release requirements, solo eligibility and cutoff remain unverified. Do not assume the Dec 29 date.

The proposed topology is technically plausible but not live-validated. Next.js/Vercel, Go/Render, Supabase Auth/Postgres/private Storage and HTTPS are architecture decisions, not deployment evidence. Render cold starts plus synchronous 90-second AI calls and hosting request limits require testing. Supabase free pause and storage limits undermine any guarantee of continuously available demo. No services were provisioned.

## Phase 0 prioritized implementation backlog

Phase 1 authorization required before any item:

1. Repository bootstrap and reproducible local setup, env example, ignore rules, CI skeleton (docs only now).
2. PostgreSQL schema/migrations, RLS/backend role, canonical hash golden fixtures, audit schema and idempotency constraints.
3. Supabase JWT verification, agreement membership, invitation lifecycle and negative authorization checks.
4. Draft/proposal/dual approval/atomic activation and one-open-amendment concurrency.
5. Obligations, superseding amendments, private evidence/document upload/download, payment correction, report and deterministic risk.
6. Manual-first UI, then local Ollama extraction with source citations/fallback.
7. Gemini/OpenAI request-only adapters, consent/confirmation and credential-leak tests.
8. Security/E2E tests, deployment eligibility validation and hosted release only after separate authorization.

Defer P1 vault, scope comparison, WhatsApp import, reminders, general dispute management, integrations, formal e-signatures and payment reconciliation. 60 hours remains aggressive; Phase 3 scope (correction flow + private storage + report) and Phase 4 (two BYOK providers and local model) likely exceed estimates. Do not cut security or silently remove P0 requirements; ask for explicit scope change if needed.

## Phase 0 acceptance checklist

- [x] Repository/docs reviewed and v1.2 edits made.
- [x] 17 gaps dispositioned; technical implementations still need later verification.
- [x] Business/API/security requirements aligned at documented design level.
- [ ] All required Mermaid diagrams source-added and validated/rendered. (Not complete.)
- [ ] Live Ollama structured extraction and model adequacy. (Blocked: no running service.)
- [ ] Supabase connectivity/security spike. (Blocked: no authorized credentials/project.)
- [ ] Official event rules verified. (Blocked/unverified from accessible sources.)
- [x] Prioritized backlog and risk register created.
- [x] Genuine Phase 0 evidence recorded, with unknown metadata marked.
- [x] No application code, migrations, dependencies or deployments created.
- [ ] Phase 0 fully complete. **Not met** due to listed blockers/diagram validation.

## Risks and blockers

| Risk | Severity | Treatment/status |
|---|---|---|
| No running Ollama/model; extraction quality unknown | High | Blocked live test; follow setup then synthetic evaluation. |
| No Supabase test credentials/project | High | Auth/JWKS/storage/RLS/TLS/pooler/redirect assumptions unverified. |
| Event eligibility and deadline unknown | High | Obtain official organizer confirmation before release planning. |
| Vercel Hobby non-commercial eligibility | High | Resolve before public demo; possible paid plan conflicts zero-cost constraint. |
| Render cold starts and service limits | Medium/high | Measure; design user-facing retries/timeouts without billable retry. |
| Scope exceeds 60h | High | Defer P1; vertical slice and approve scope changes explicitly. |
| Retention/account deletion legal ambiguity | High | Synthetic demo only; review before real users. |
| Mermaid not rendered | Medium | Validate through renderer when available; current docs make no render claim. |
| Audit checkpoint signing/custody unspecified | Medium | Set algorithm, signer, cadence and recovery before implementation. |
| OAuth/email verification and invite email delivery | Medium | Email delivery excluded; copied link remains. Verify verified-email claim source/UX in auth spike. |

## Evidence metadata

Tools actually used: local PowerShell via Codex exec, Git, Go/Node/npm/Ollama/Docker version commands, and web search/open-result retrieval for the official URLs above. Files changed are listed by Git. No subagents, tests, builds, model inference, Supabase access, Mermaid renderer, deployment, or migration were used. Actual Codex model and reasoning effort are not exposed to this evidence file; they are recorded as UNKNOWN in `evidence/model-usage-log.md`. This report itself is the prompt reference for Phase 0. Human-approved decisions are the user prompt authorizing Foundation v1.2/Phase 0.
