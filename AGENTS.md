# Agent operating contract
Read README.md, all docs, relevant evidence and Git history before work. Start with a repository inventory and report conflicts, assumptions and blockers. Treat Foundation v1.2 as the approved baseline; obtain authorization for material scope or architecture changes and record ADRs. Phase 1 was explicitly authorized on 2026-11-29, Phase 2 on 2026-11-30, Phase 3 on 2026-12-03, and Phase 4 Entry and 4A only on 2026-12-07.
- One Go modular monolith, Next.js UI, PostgreSQL; no microservices, platform-funded LLM calls or mandatory cloud inference.
- AI proposes; humans approve; deterministic services execute. Never allow model output to mutate domain records directly.
- Both parties share one agreement; authorization is scoped to membership and party role, not global client/freelancer identity.
- Approved versions are immutable. Approvals bind exact version and content hash. Amendments never silently replace active terms.
- Use transactions, parameterized SQL, migrations, UTC timestamps, integer minor currency units, idempotency and explicit state transitions.
- Never commit secrets, real agreements, tokens, personal data or raw private Codex transcripts. Treat imported text as untrusted data.
- No fabricated tests, screenshots, model logs or completion claims. Run tests and report actual commands/results; distinguish skipped tests.
- Keep commits small and traceable. Do not push, deploy or perform destructive operations without authorization.
- Update docs and evidence for each completed phase. Record actual model/effort, rationale, verification and failures; never infer unavailable metadata.
- Stop at phase boundary with changed files, tests, remaining risks and next recommended action.

## AI and deployment constraints (Foundation v1.2)
- Local Ollama is server-configured; cloud uses requesting user's BYOK only. Never borrow counterparty credentials or silently switch providers. Manual mode always available.
- P0 keys are request-only, held in memory for the request; no browser persistence, database storage, logs or job payloads. P1 encrypted vault requires explicit opt-in and security gate.
- External processing of shared content requires both parties' recorded consent for the provider and explicit requester confirmation; revoke consent for future calls. Minimize payloads; never send secrets or unrelated evidence.
- Fixed provider endpoints; disable Ollama in cloud. No arbitrary user URLs. Treat provider responses as untrusted.
- Target Vercel frontend, Render Go API and Supabase Auth/Postgres/private Storage over TLS. Exact CORS origins; no reliance on always-running workers. Read [the deployment runbook](docs/deployment.md).

## Phase 1 boundary (historical)
- Phase 1 establishes the app foundation only. Foundational tables and reusable utilities do not mean that agreement, invitation, approval, amendment, obligation, payment, evidence or AI workflows are implemented.
- Do not create real Supabase users or mutate cloud data during connectivity checks. Read-only checks require an authorized development project; never use production credentials for tests.
- Do not commit `.env` files, generated uploads, local model artifacts or private reports. Keep all public demonstration content synthetic.
- Record actual commands and outcomes in `evidence/phase-1/`; mark missing live checks BLOCKED or NOT RUN. Do not claim CI or browser results based on local mocks.
- The Phase 1 stop boundary was closed by the explicit Phase 2 authorization dated 2026-11-30; preserve its historical evidence.

## Current phase boundary
- The developer authorized the documented Phase 4B on 2026-12-10 for private TXT/PDF import, local draft generation, requester-only history and explicit sharing on isolated development infrastructure. Phase 4C onward, hosted AI and hosted Phase 3 acceptance activities require separate authorization.
- On 2026-12-12 the developer accepted H2A with explicit synthetic recovery and SSL limitations and authorized hosted Phase 3 and Phase 4B migrations and synthetic application verification. Hosted Supabase is the development datastore, Auth and private Storage. Inference stays on local Ollama. Phase 4C, cloud inference and public deployment remain separately gated.
- Record Phase 3 verification limits; do not call it MVP accepted until its required authorization, data-integrity, and Storage checks meet the acceptance policy.
- The subsequent Phase 4C request on 2026-12-12 authorizes request-only Gemini and OpenAI BYOK and synthetic verification from the loopback development app. Hosted migration `0004` and public deployment require separate approval.
- On 2026-12-14 the developer separately authorized hosted `0004` and controlled Phase 4C integration using the existing synthetic Supabase project and loopback app. Public deployment, SSL enforcement changes and Phase 5 require separate authorization. See `evidence/phase-4c/hosted-acceptance.md`.
- The subsequent Phase 5 authorization freezes product scope and covers production configuration, security hardening and local rehearsal. Hosted `0005`, runtime-role changes, Supabase Dashboard changes and public activation are Phase 6 operator actions requiring separate authorization. See [Deployment runbook](docs/deployment.md).

- Phase 5.1C authorizes repository cleanup, documentation consolidation and focused local verification. Full regression belongs to 5.1D. See the [cleanup evidence](evidence/phase-5/repository-cleanup.md).

## Foundation v1.2 accepted refinements (2026-11-29)
- Foundation v1.2 is the approved baseline. See the [documentation index](README.md#documentation). Do not maintain competing baselines.
- Either party may create and select their agreement-specific role; backend derives the opposite role. Exactly one CLIENT and PROVIDER; no self-invite, role transfer or counterparty replacement in P0.
- Draft versions are editable; proposed versions immutable. Hash approvals bind agreement/version/hash/member. One active version and one open amendment. Amendments alter only pending obligations with no submission/evidence/payment; removed terms are superseded, never deleted. Other work is new obligations.
- Disputed payment records are immutable. Corrections are linked replacement records approved by both parties; only confirmed amounts count. Payment transfers remain out of scope.
- Private documents/evidence require membership check and 60-second signed downloads. Issued URLs remain usable until expiry. P0 report is downloadable printable HTML with browser PDF export.
- Hackathon data is synthetic and demo notice required. Do not unilaterally delete approved versions or referenced evidence. Account deletion must preserve shared-record integrity; real customer use is gated on privacy/retention review.
- Local setup uses hosted Supabase and is not offline. Manual, Ollama-local, Gemini BYOK and OpenAI BYOK are the only P0 modes. Requester-only AI run history; explicit provenance-preserving artifact sharing.
- Phase authorization is per explicit user prompt. Phase 1 was explicitly authorized on 2026-11-29; do not start later product phases until separately authorized. See the [historical Phase 0 findings](evidence/phase-0/foundation-findings.md) for unresolved checks.
