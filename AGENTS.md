# Agent operating contract
Read README.md and all docs before work. Start with a repository inventory and report conflicts, assumptions and blockers. Do not implement until the user provides the phase prompt. Treat docs as proposed baseline; obtain approval for material scope or architecture changes and record ADRs.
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

## AI and deployment constraints (v1.1)
- Local Ollama is server-configured; cloud uses requesting user's BYOK only. Never borrow counterparty credentials or silently switch providers. Manual mode always available.
- P0 keys are request-only, held in memory for the request; no browser persistence, database storage, logs or job payloads. P1 encrypted vault requires explicit opt-in and security gate.
- External processing of shared content requires both parties' recorded consent for the provider and explicit requester confirmation; revoke consent for future calls. Minimize payloads; never send secrets or unrelated evidence.
- Fixed provider endpoints; disable Ollama in cloud. No arbitrary user URLs. Treat provider responses as untrusted.
- Target Vercel frontend, Render Go API and Supabase Auth/Postgres/private Storage over TLS. Exact CORS origins; no reliance on always-running workers. Read docs/10-deployment.md.
