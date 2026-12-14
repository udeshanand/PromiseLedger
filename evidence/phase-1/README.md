# Phase 1 evidence index

Phase 1 is **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT LIMITATIONS**. Foundation v1.2 only; no Phase 2 product workflow began. Earlier partial-status reports are historical and superseded by the authenticated acceptance follow-up. Evidence contains synthetic data and sanitized results. Do not add tokens, API keys, database URLs, real customer records, or raw private Codex transcripts.

The seven PostgreSQL integration cases recorded as skipped at the Phase 1 boundary later ran successfully against disposable PostgreSQL 18 during Phase 2 verification. This closes that test-execution gap only; it does not validate a restricted Supabase runtime role. Historical Phase 1 test records below are preserved as originally recorded. See `../phase-2/acceptance-follow-up.md`.

| File | Contents |
|---|---|
| [repository-inventory.md](repository-inventory.md) | Initial and Phase 1 repository state |
| [implementation-summary.md](implementation-summary.md) | What was implemented, documented, deferred and not claimed |
| [command-log.md](command-log.md) | Actual environment, install, build, lint, test, renderer and feasibility commands/results |
| [test-results.md](test-results.md) | Unit, frontend, static analysis, build and skipped integration outcomes |
| [database-verification.md](database-verification.md) | Migration/RLS status and authorized read-only Supabase check boundary |
| [browser-verification.md](browser-verification.md) | Browser and health endpoint verification boundary |
| [security-verification.md](security-verification.md) | Secret exclusion, auth, RLS, storage and limitations |
| [mermaid-validation.md](mermaid-validation.md) | Per-source count, CLI rendering result and CI boundary |
| [known-blockers.md](known-blockers.md) | Current blockers and next Phase 1 gates |
| [acceptance-follow-up.md](acceptance-follow-up.md) | 2026-11-30 acceptance retry, exact results, skill use and remaining gates |
| [db-connectivity-follow-up.md](db-connectivity-follow-up.md) | Read-only Session Pooler, TLS, key, bucket and role diagnostics; review-only SQL |
| [mvp-follow-up.md](mvp-follow-up.md) | Approved ADR-18 configuration, live migration/catalog/Storage/API/browser checks and final MVP acceptance gate |
| [auth-acceptance.md](auth-acceptance.md) | Two-account live browser authentication, profile, refresh, logout and focused regression results; current MVP acceptance status |

The global [model usage log](../model-usage-log.md) records actual model and reasoning effort as UNKNOWN because runtime metadata was not exposed. The [decision log](../decision-log.md), [traceability matrix](../traceability-matrix.md), and [risk register](../risk-register.md) remain at the evidence root. Exact implementation status and local setup are in [docs/12-phase-1.md](../../docs/12-phase-1.md) and [docs/13-local-development.md](../../docs/13-local-development.md).
