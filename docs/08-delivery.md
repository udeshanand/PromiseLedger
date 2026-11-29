# Delivery plan — 30 days / approximately 60 hours
**Baseline:** Foundation v1.2. Phase 0 was partially complete; Phase 1 is explicitly authorized and in progress. Phase 2 and later remain unauthorized until a separate prompt.
Assumption: 2 hours/day, solo. Scope is aggressive; prioritize end-to-end slice over feature count.
| Phase | Days | Hours | Deliverable / gate |
|---|---|---:|---|
| 0 Understand & plan | 1–3 | 6 | validate problem, confirm rules, approve docs, repo and auth spike |
| 1 Foundation | 4–7 | 8 | runnable API/UI, auth/profile foundation, schema, scoped authorization, canonical hash/audit/idempotency/storage foundations, tests and CI |
| 2 Agreement | 8–13 | 12 | draft, version, diff, dual approval; concurrency tests |
| 3 Execution | 14–19 | 12 | evidence, review, payments, risk, amendment and report |
| 4 AI | 20–23 | 8 | local extraction/generation, request-only BYOK adapters, consent, manual fallback, evaluation |
| 5 Verify & release | 24–27 | 8 | E2E, security fixes, hosted HTTPS demo, runnable release and automation |
| 6 Submission | 28–30 | 6 | demo, evidence pack, clean clone verification, buffer |
Cut P1 first. If delayed, simplify PDF report to print-ready HTML and use copied invitation links. If AI quality fails, retain manual mode and clearly disclose results; core must work. Do not sacrifice authorization or mutual approval. Phase 0 findings are recorded in docs/11-phase-0.md and evidence/phase-0; the Phase 1 read-only Supabase JWKS/Auth-settings check succeeded, but database, real-account, Storage, Ollama inference and hosting checks remain unresolved.
## Release checklist
Clean clone, documented Windows prerequisites, `.env.example`, migrations verified against PostgreSQL, synthetic seed, authorized demo accounts, health check, test commands, optional Ollama setup, no secrets, tagged release, public repository and runnable instructions. A live HTTPS URL and runnable release remain targets subject to official organizer rules. The submission cutoff and eligibility must be confirmed from official materials; no date is assumed here.

## Scope pressure
Eight hours for Phase 4 is aggressive. Start with provider contract, local inference and one cloud adapter; implement second adapter before optional vault or scope comparison. If P0 cannot be completed, explicitly report the gap and seek approval to revise scope. Do not reduce security gates. Verify hosting early; reserve final days for real two-party hosted smoke tests. See deployment runbook.

## v1.2 feasibility and remaining backlog gate
The Phase 0 findings and blockers are in docs/11-phase-0.md; Phase 1 actual checks are in docs/12-phase-1.md and evidence/phase-1. Phase 1 is partially complete: its code foundation and local checks exist, while live PostgreSQL, Supabase account/Storage, browser and hosted CI verification remain open. Remaining priority within the existing roadmap: (1) verify migration/RLS/payment guards against dedicated PostgreSQL; (2) complete real-account browser verification once authorized; (3) implement agreement and invitation workflows in their authorized phase; (4) immutable versions and dual approval; (5) obligations/evidence/private downloads/payments/corrections/report; (6) deterministic risk; (7) local extraction/manual fallback; (8) consented BYOK Gemini/OpenAI; (9) hosted release evidence. Defer all P1 features. The approximately 60-hour total is optimistic for full P0 including mutual correction, private files, two cloud adapters and hosted smoke tests; retain security gates and seek explicit scope approval for any proposed reduction.
