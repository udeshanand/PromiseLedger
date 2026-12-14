# Delivery plan — 30 days / approximately 60 hours

**Historical record.** Status, commands and decisions reflect the original phase. Current contracts are linked from the [evidence index](../README.md).

**2026-12-14 hosted development checkpoint.** The approved synthetic schema is applied through `0004`, with the original migration checksums and existing application records preserved. Public rollout requires separate authorization. [Hosted Phase 4C acceptance](../phase-4c/hosted-acceptance.md) · [Earlier hosted cutover](../hosted-integration/hosted-supabase-migration-and-e2e.md)

**Baseline:** Foundation v1.2. Phase 1 and Phase 2 are **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT VERIFICATION LIMITATIONS**. Local and hosted checkpoints record the implemented Phase 3 and Phase 4B workflows separately. [Phase 3 evidence](../phase-3/README.md) · [Phase 4 evidence](../phase-4/README.md)
Assumption: 2 hours/day, solo. Scope is aggressive; prioritize end-to-end slice over feature count.
| Phase | Days | Hours | Deliverable / gate |
|---|---|---:|---|
| 0 Understand & plan | 1–3 | 6 | validate problem, confirm rules, approve docs, repo and auth spike |
| 1 Foundation | 4–7 | 8 | runnable API/UI, auth/profile foundation, schema, scoped authorization, canonical hash/audit/idempotency/storage foundations, tests and CI |
| 2 Agreement | 8–13 | 12 | draft, version, diff, dual approval; concurrency tests |
| 3 Execution | 14–19 | 12 | evidence, review, payments, risk, amendment and report |
| 4 AI | 20–23 | 8 | local extraction/generation, request-only BYOK adapters, consent, manual fallback, evaluation |
| 5 Deployment preparation | 24–27 | 8 | Production configuration, restricted role, security fixes and isolated production rehearsal |
| 6 Public rollout and submission | 28–30 | 6 | Separately authorized hosted activation, live HTTPS and inbox checks, demo and submission |
Cut P1 first. If delayed, simplify PDF report to print-ready HTML and use copied invitation links. If AI quality fails, retain manual mode and clearly disclose results; core must work. Do not sacrifice authorization or mutual approval. Phase 0 findings are recorded in the [Phase 0 findings](../phase-0/foundation-findings.md); the Phase 1 read-only Supabase JWKS/Auth-settings check succeeded, but database, real-account, Storage, Ollama inference and hosting checks remain unresolved.
## Release checklist
Use the [ordered Phase 6 operator checklist](../../docs/deployment.md#phase-6-checklist-and-rollback). Phase 5 prepared `0005` and the restricted runtime locally. The current synthetic hosted ledger remains at `0004`. Start the demo in manual mode with BYOK disabled while live provider credentials remain unavailable. [Phase 5 evidence](../phase-5/deployment-readiness.md)

Clean clone, documented Windows prerequisites, `.env.example`, migrations verified against PostgreSQL, synthetic seed, authorized demo accounts, health check, test commands, optional Ollama setup, no secrets, tagged release, public repository and runnable instructions. A live HTTPS URL and runnable release remain targets subject to official organizer rules. The submission cutoff and eligibility must be confirmed from official materials; no date is assumed here.

## Scope pressure
Eight hours for Phase 4 is aggressive. Start with provider contract, local inference and one cloud adapter; implement second adapter before optional vault or scope comparison. If P0 cannot be completed, explicitly report the gap and seek approval to revise scope. Do not reduce security gates. Verify hosting early; reserve final days for real two-party hosted smoke tests. See deployment runbook.

## v1.2 feasibility and remaining backlog gate
The consolidated verification backlog preserves Phase 1–3 limitations. The developer authorized local private-input Phase 4B on 2026-12-10 and the expanded Gemini and OpenAI Phase 4C on 2026-12-12. Work after Phase 4C requires separate authorization. [Backlog](../final-verification-backlog.md) · [Phase 4 plan](../phase-4/planning/implementation.md)

On 2026-12-12 the developer recorded **PHASE 4B ACCEPTED FOR LOCAL HACKATHON MVP — WITH EXPLICIT LIMITATIONS** for the isolated synthetic environment. The subsequent hosted cutover has its own evidence. [Local acceptance and H2A assessment](../phase-3/h2a-closure-verification.md)
