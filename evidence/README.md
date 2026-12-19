# PromiseLedger evidence index

Use the [active documentation](../README.md#documentation) for current contracts. The records here preserve original phase status and commands. Later follow-ups supersede earlier status only for the stated scope. The repository and historical evidence remain under the [publication hold](phase-5/release-baseline-capture.md#public-release-hold). Use synthetic examples in new records and keep credentials, personal data and private transcripts out of them.

## Development chronology

| Phase | Evidence and verification boundary |
|---|---|
| Foundation v1.2 and Phase 0 | [Foundation findings](phase-0/foundation-findings.md), [feasibility summary](phase-0/feasibility.md), [delivery plan](planning/delivery-plan.md) and [evidence-pack plan](planning/evidence-pack-plan.md). The lifecycle labels and event eligibility remain provisional. |
| Phase 1 | [Implementation report](phase-1/implementation-report.md) and [evidence index](phase-1/README.md). Two preconfirmed synthetic accounts passed Auth/profile checks. Earlier skips remain recorded. |
| Phase 2 | [Agreement and invitation evidence](phase-2/README.md) and [acceptance follow-up](phase-2/acceptance-follow-up.md). The authorized MVP decision records replay and comparison limits. |
| Phase 3 | [Execution evidence](phase-3/README.md), [isolated PostgreSQL results](phase-3/docker-postgres-verification.md) and [hosted cutover](hosted-integration/hosted-supabase-migration-and-e2e.md). The hosted run records migration, data reconciliation, agreement-level Storage and a two-party synthetic lifecycle. |
| Phase 4A and 4B | [Readiness audit and original plans](phase-4/planning/readiness-audit.md), [local live Ollama](phase-4/phase-4a1-live-verification.md), [Phase 4 evidence index](phase-4/README.md), [private-workspace security and verification](phase-4/phase-4b-security-remediation.md). Hosted synthetic Auth/Database/Storage and local Ollama were used in the [cutover](hosted-integration/hosted-supabase-migration-and-e2e.md). |
| Phase 4C | [Implementation and fixtures](phase-4c/implementation-and-verification.md) and [hosted acceptance](phase-4c/hosted-acceptance.md). Hosted ledger reached `0004`. Both cloud providers used deterministic response fixtures and live keys were not exercised. |
| Phase 5 and 5.1 | [Deployment readiness](phase-5/deployment-readiness.md), [approved baseline capture](phase-5/release-baseline-capture.md) and [cleanup verification](phase-5/repository-cleanup.md). `0005` and the restricted runtime were rehearsed locally. The public activation gates remain open. |
| Phase 6B.3 | [Hosted two-party acceptance plan](phase-6/two-party-workflow-acceptance-plan.md), [checkpoint A results](phase-6/two-party-workflow-checkpoint-a.md), [local UTC remediation](phase-6/utc-deadline-remediation.md) and [release preparation](phase-6/utc-deadline-release-preparation.md). Hosted UTC proposal and bilateral activation passed in R3. Checkpoint A remains failed at the CLIENT submission-control defect. |
| Phase 6B.3-A-R4 and R5 | [Execution-control investigation](phase-6/execution-control-authorization-remediation.md) and [targeted security and execution-control remediation](phase-6/targeted-security-execution-remediation.md). A separate post-closure correction state bypass was reproduced and remediated locally. Both frontend and backend execution controls passed focused and full local verification. |
| Phase 6B.3-A-R6 | [Release preparation and verification](phase-6/security-execution-release-preparation.md). Candidate assembly, isolated verification and PR authorized. Merge, production deployment and hosted retest remain gated. |

## Decisions, verification and recovery

- [Decision log](decision-log.md) and [architecture decisions](../docs/architecture.md#historical-adrs) record authorizations and exceptions.
- [Model usage log](model-usage-log.md) records development model metadata when available. Runtime Ollama and provider fixture results appear in their phase records. Unavailable model or reasoning metadata remains unknown.
- [Traceability matrix](traceability-matrix.md), [risk register](risk-register.md) and [verification backlog](final-verification-backlog.md) tie requirements to verified results and pending checks.
- [Phase 1 security verification](phase-1/security-verification.md), [hosted migration readiness](phase-3/hosted-migration-readiness.md), [H2A verification](phase-3/h2a-closure-verification.md), and [operator backup and recovery](phase-3/operator-backup-recovery.md) document authorization, recovery and TLS limits. The approved synthetic backup is scoped and depends on the original Windows profile.
- [Skill provenance manifest](../skills-lock.json) records three upstream repositories, skill paths and content fingerprints. Installed skill contents are machine-local and excluded from Git. The manifest has no upstream commit pins, so it cannot reproduce an exact reinstall. [Baseline manifest detail](phase-5/release-baseline-capture.md)

Read the reports for the actual commands and outcomes. Local Docker, browser fixtures and real synthetic hosted checks establish different parts of the workflow. Public email, public release, hosted restricted-runtime setup, SSL enforcement and live cloud inference remain operator gates.
