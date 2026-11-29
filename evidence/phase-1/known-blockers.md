# Phase 1 blockers and next gates

## Phase 1 gates

1. **Dedicated PostgreSQL:** configure a disposable database and run migration, RLS, uniqueness, rollback, payment/correction guards, idempotency and audit concurrency/cleanup integration tests. None ran locally.
2. **Runtime DB role:** verify a dedicated non-owner TLS login with inherited `promiseledger_app` membership, transaction-local actor context, least privilege and RLS against the target Supabase project.
3. **Real Supabase auth/browser:** provision authorized synthetic accounts, confirm email/redirect settings, exercise registration/login/callback/session refresh/profile retrieval/logout and protected-route behavior. Read-only public JWKS/settings checks do not prove this workflow.
4. **Private Storage:** configure a private bucket and backend-only credential, verify safe synthetic upload metadata and 60-second membership-checked download signing; do not test using real agreement files.
5. **Hosted CI:** run the added GitHub Actions workflow after remote access/push is separately authorized; local CI-equivalent commands are not hosted-run evidence.

## Outstanding Phase 0 feasibility

- Ollama CLI/service works, but no model is installed. Synthetic structured inference, malformed input, 3B adequacy, latency and citation validation are untested; model download awaits approval.
- Exact one-month “Build with Codex” official event has not been identified. The OpenAI Build Week 2026 official rules found are for a July event that appears different. Lifecycle stages, judging, evidence, public repo/release, solo eligibility and cutoff remain unverified.
- Official Vercel Hobby terms restrict personal/non-commercial use; hackathon eligibility needs clarification. Render/Supabase free-tier limits create availability/cold-start risk. No hosting plan is approved or deployed.

## Deferred scope

Phase 2 and later product workflows are not started. Persistent credential vault and other P1 scope remain deferred. No production or real-customer readiness is claimed; retention policy review remains a gate.
