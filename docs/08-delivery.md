# Delivery plan — 30 days / approximately 60 hours
**Baseline:** Foundation v1.2. Phase 0 only is currently authorized; later phases require explicit authorization.
Assumption: 2 hours/day, solo. Scope is aggressive; prioritize end-to-end slice over feature count.
| Phase | Days | Hours | Deliverable / gate |
|---|---|---:|---|
| 0 Understand & plan | 1–3 | 6 | validate problem, confirm rules, approve docs, repo and auth spike |
| 1 Foundation | 4–7 | 8 | migrations, auth, membership, invite, CI; third user denied |
| 2 Agreement | 8–13 | 12 | draft, version, diff, dual approval; concurrency tests |
| 3 Execution | 14–19 | 12 | evidence, review, payments, risk, amendment and report |
| 4 AI | 20–23 | 8 | local extraction/generation, request-only BYOK adapters, consent, manual fallback, evaluation |
| 5 Verify & release | 24–27 | 8 | E2E, security fixes, hosted HTTPS demo, runnable release and automation |
| 6 Submission | 28–30 | 6 | demo, evidence pack, clean clone verification, buffer |
Cut P1 first. If delayed, simplify PDF report to print-ready HTML, use copied invitation links, no live integrations. If AI quality fails, retain experimental adapter and clearly disclose results; core must work. Do not sacrifice authorization or mutual approval. Phase 0 verifies selected Supabase auth, Ollama model and Vercel/Render hosting with a spike.
## Release checklist
Clean clone, documented Windows prerequisites, .env.example, migrations, synthetic seed, two demo accounts, health check, test commands, optional Ollama setup, no secrets, tagged release, public repository and runnable instructions. Target live HTTPS URL plus runnable release; confirm organizer rules. Deadline assumed around Dec 29 2026; submit early and confirm cutoff.

## Scope pressure
Eight hours for Phase 4 is aggressive. Start with provider contract, local inference and one cloud adapter; implement second adapter before optional vault or scope comparison. If P0 cannot be completed, explicitly report the gap and seek approval to revise scope. Do not reduce security gates. Verify hosting early; reserve final days for real two-party hosted smoke tests. See deployment runbook.

## v1.2 Phase 0 feasibility and backlog gate
The Phase 0 findings and validated/documented blockers are in docs/11-phase-0.md. Phase 1 backlog must begin only after explicit authorization. Priority within the existing roadmap: (1) membership/invite + database integrity and audit; (2) immutable versions/dual approval; (3) obligations/evidence/private downloads/payments/corrections/report; (4) deterministic risk; (5) local extraction/manual fallback; (6) consented BYOK Gemini/OpenAI and tests; (7) hosted deployment/release evidence. Defer all P1 features. The existing 60-hour estimate is optimistic for full P0 including bilateral payment correction, private signed URLs, two cloud adapters and hosted smoke tests; retain all security requirements and obtain approval for any scope change.
