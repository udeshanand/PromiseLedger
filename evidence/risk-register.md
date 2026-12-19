# Phase 0 risk register

| ID | Risk | Severity | Mitigation/owner | Status |
|---|---|---|---|---|
| RSK-01 | Authorization or concurrency defect exposes/mutates shared agreement | Critical | Composite constraints, membership checks, transaction locking, negative/concurrent tests; implementation phase | Phase 2 paths passed isolated PostgreSQL concurrency checks, unauthenticated HTTP 401, unrelated-member HTTP 404 and live two-party approval/activation; Phase 2 MVP was accepted with its recorded limits. Phase 3 financial concurrency and DB-backed object authorization remain unverified and are open critical gates RSK-21/22; this Phase 2 status does not establish Phase 3 acceptance. |
| RSK-02 | Ollama service/model unavailable or model inadequate | High | Run real synthetic benchmark before selecting model | Service/API responded; zero installed models; inference blocked |
| RSK-03 | Supabase Auth, database, Storage, RLS, TLS/pooler or redirect setup incompatible | High | Keep exact origins and JWT verification; verify each implemented integration boundary | Session Pooler, migration, two-account browser Auth/profile and synthetic private object/signing checks succeeded. Runtime RLS and agreement Storage authorization remain unverified. |
| RSK-04 | Exact one-month Build with Codex event rules, lifecycle names, cutoff and eligibility unknown | High | User must provide exact official event/Devpost materials; compare before release planning | Open; official OpenAI Build Week 2026 found but appears to be a different July event |
| RSK-05 | Vercel Hobby use not eligible for hackathon demo | High | Confirm eligibility or plan alternative; do not assume free | Open |
| RSK-06 | 60-hour plan insufficient for full P0 | High | Vertical slice; defer P1; explicit scope approval if needed | Open |
| RSK-07 | Retention/account-deletion conflict mishandled | High | Synthetic-only demo; privacy review before real users | Open/gated |
| RSK-08 | Signed URL usable after revocation until expiry | Medium | 60s TTL, warn and minimize issuance | Accepted residual |
| RSK-09 | Privileged DB actor rewrites audit chain | Medium | External signed checkpoints; not tamper-proof | Application chain foundation exists; trusted checkpoint signing/custody deferred |
| RSK-10 | Render sleep/cold start affects demo and synchronous calls | Medium | Measure, clear loading behavior; no fake keepalive | Open |
| RSK-11 | Isolated database behavior may differ from privileged Supabase runtime | Medium | Seven Phase 1-deferred PostgreSQL cases and Phase 2 cases ran in a disposable PostgreSQL 18 cluster; retain live access checks and restricted-role hardening | Resolved for test execution: full backend suite 59 passed, 1 opt-in live fixture skipped; all seven previously deferred cases executed successfully. Does not validate restricted-role behavior against Supabase; runtime owner still bypasses RLS. |
| RSK-12 | Registration email delivery and inbox verification remain untested | Medium | Test with a controlled inbox before relying on self-registration; keep Supabase email confirmation enabled | Two preconfirmed synthetic accounts passed login, profile, refresh, logout and basic isolation checks; inbox delivery is deferred under ADR-19. |
| RSK-13 | Agreement-level Storage authorization remains unverified | High | Test membership-controlled upload and cross-agreement denial when an agreement-scoped Storage route is in scope | Private bucket, synthetic upload, signed URL generation/expiry and cleanup passed. Agreement-level Storage authorization remains deferred and is not part of the Phase 2 initial agreement workflow. |
| RSK-14 | GitHub workflow may fail in hosted environment despite local checks | Medium | Run CI on authorized remote after push is authorized | Workflow configured; not hosted-run |
| RSK-15 | User's overall ~60-hour schedule remains aggressive for P0 end-to-end and security verification | High | Prioritize vertical slice, retain security gates, request explicit scope decision if schedule cannot fit | Open |
| RSK-16 | MVP owner PostgreSQL runtime bypasses RLS and app-role audit/approval privilege limits | High | Enforce verified JWT plus explicit object-level membership/role checks in Go before every operation; retain RLS/restricted role for production hardening | User-approved synthetic hackathon exception (ADR-18); Phase 2 routes check membership and roles in Go/SQL. Unauthenticated requests returned 401 and a controlled unrelated fixture returned 404; restricted-role behavior remains unverified. Backend authorization is the effective boundary while the runtime database role bypasses RLS. |
| RSK-18 | Phase 2 agreement workflow lacks complete observed two-account session acceptance | High | Capture signed-in lifecycle, refresh persistence and access denial | Resolved for tested acceptance paths: fresh synthetic Provider redemption/proposal, one-of-two state, observed Client approval, Active state after refresh; authorized Client comparison and unrelated-member version denial HTTP 404 also observed. |
| RSK-19 | Direct live replay and post-action side-effect verification incomplete for some write operations | Medium | Preserve live verification limitation; isolated real-PostgreSQL replay tests cover the accepted MVP gate | Agreement and invitation creation each returned initial/replay HTTP 201 and changed-input HTTP 409 from the live Go API. Live approval/redemption replay and independent business/approval/obligation/audit counts remain deferred; isolated PostgreSQL replay/concurrency tests passed. Accepted for hackathon MVP under the developer-authorized 2026-12-01 decision; not a production control. See `evidence/final-verification-backlog.md`. |
| RSK-20 | Authenticated comparison of persisted versions with genuinely different content is not verified | Medium | Include the differing-content comparison in consolidated final end-to-end verification; compare persisted values, UI output and participant authorization | The UI regression fixture passes changed/added/removed/unchanged cases; prior live comparison showed persisted adjacent versions with identical content only. Explicitly deferred, not passed, under the developer-authorized 2026-12-01 MVP acceptance decision. See `evidence/final-verification-backlog.md`. |
| RSK-17 | MVP `sslmode=require` encrypts without authenticating database certificate or hostname | Medium | Use only the known Supabase Connect-panel host for the synthetic MVP; restore `verify-full` with trusted CA before production | User-approved ADR-18 exception; encrypted connection and SQL query observed, no certificate/hostname verification claimed. |

## Phase 3 risks

| ID | Risk | Severity | Mitigation/owner | Status |
|---|---|---|---|---|
| RSK-21 | Phase 3 migration and transaction/concurrency behavior may differ from source assumptions | Critical | Apply migrations and execute the Phase 3 matrix against isolated PostgreSQL; never use shared Supabase for destructive tests | Mandatory local PG17.12 matrix passed: fresh/upgrade paths, checksums/replay, synthetic preservation, 105 named Go pass events, 0 failed, 3 skipped (two migration cases separately passed; hosted fixture disabled). Evidence/payment amendment history, report reconciliation/privacy, financial races and rollback passed. Earlier PG18.7 results remain historical. Hosted preflight/migration and Auth/Storage gates still block Phase 3 acceptance. |
| RSK-22 | Agreement-level private evidence Storage isolation is not verified against Supabase | Critical | Exercise authorized upload/download and cross-agreement/cross-account denial using synthetic test agreements; inspect no object paths or secrets in responses | Backend membership checks and fixed server-side object paths are implemented; no Phase 3 object upload/isolation run. Blocks enabling evidence access for MVP acceptance. |
| RSK-23 | Phase 3 authenticated two-party browser lifecycle and hosted report/privacy behavior not verified | High | Complete an authorized synthetic browser lifecycle and unrelated-user denial; inspect report contents and refresh persistence | Local PostgreSQL report reconciles persisted participants, versions, submissions, payments/corrections, amendments, closure, activity and evidence; private sentinels are omitted and unrelated user denied. Hosted authenticated browser lifecycle and report review remain unverified. |
| RSK-24 | Best-effort cleanup may leave a private staged object if database completion fails or the process exits | Medium | Keep objects private and paths server-generated; add bounded reconciliation for unreferenced staging objects before real customer use | Upload failure cleanup is implemented for synchronous DB failures; crash/reconciliation behavior remains unverified and is tracked in backlog. |
| RSK-25 | Supabase default grants or restricted runtime privileges differ from vanilla PG17 role rehearsal | Medium | Inspect actual `anon`/`authenticated` grants and `pg_default_acl` before/after hosted migration; retain Go authorization for approved owner-runtime MVP | Synthetic NOLOGIN roles had zero direct domain-table privileges locally. `promiseledger_app` lacks `closure_votes` SELECT; a reviewed forward grant migration is required before restricted-runtime adoption. Hosted managed roles/default grants were not inspected in this sprint. |

## Phase 4A risks

| Item | Current boundary | Evidence or next check |
|---|---|---|
| RSK-02 Ollama availability/quality | Live verification pending | Ollama 0.40.19 listed no models on 2026-12-07. Provisioning requires developer approval. Establish local-only runtime status, record actual digest and validate structured output and warm/cold latency. |
| Phase 4A grounding and uptime | Synthetic development only | Character citations and explicit labeled facts are validated. The two-minute memory-only preview and single inference slot are deliberate local limits. Reassess replay and limit design before using multiple processes or enabling cloud. |
| Hosted Phase 3 and authentic browser flow | Separate acceptance gate | Phase 4A local evidence leaves hosted preflight/migration, Supabase Storage and two-party lifecycle gates open. [Verification](phase-4/README.md) |

## Phase 4B risks

| Item | Current boundary | Evidence or next check |
|---|---|---|
| Go 1.25.0 reachable standard-library advisories and lint dependency advisory | Local dependency gate closed | Go 1.26.12 returned zero findings on Windows and Linux. npm audit returned zero after the lockfile-only `minimatch` update. [Security remediation](phase-4/phase-4b-security-remediation.md) |
| Empty or slow local output | Synthetic local MVP limitation | The first live brief returned zero terms within the deadline. The unchanged retry and authenticated browser draft passed. Manual editing and same-hash approval passed with AI disabled. |
| Private Storage enforcement in hosted deployment | Separate hosted gate | Local tests checked the adapter, ownership, signed retrieval and fixture expiry. Hosted service policy and actual signed URL expiry still require separately authorized verification. |
| Hosted database and Storage acceptance | Outside the developer's 2026-12-12 local acceptance | Phase 4B is accepted for the isolated synthetic local hackathon MVP with explicit limitations. Hosted acceptance remains pending. [Acceptance and supporting evidence](phase-3/h2a-closure-verification.md#phase-4b-developer-acceptance) |

## H2A recovery and transport risks

| Risk | Severity | Evidence and next action |
|---|---|---|
| RSK-26 Managed and independent recovery | High | The developer accepted the verified original-profile recovery point for the synthetic MVP. Independent recovery is deferred and managed backups and PITR are unavailable. The application archive excludes Auth identities, Storage bytes, managed settings and role passwords. [Recovery runbook](phase-3/operator-backup-recovery.md) |
| RSK-27 Pooler-to-database TLS enforcement disabled | High | The developer accepted disabled enforcement temporarily. Client `verify-full` was used for both migrations and is persisted for the local backend. The observed upstream `ssl=false` requires remediation and persistent TLS verification in the actual runtime before public deployment. [TLS activation and test instructions](../docs/deployment.md#verified-tls-for-postgresql-clients) |

## Phase 4C risks

| Risk | Boundary and remaining verification |
|---|---|
| Provider availability, costs and terms | Official docs confirm both identifiers. Live provider eligibility, inference permissions, quota and billing are account-specific. No developer-provided key was entered during hosted acceptance. Live smokes remain a release gate. Provider terms apply to all confirmed content. [Hosted acceptance](phase-4c/hosted-acceptance.md#provider-catalog-and-live-limits) |
| Credential capture outside application code | Browser extensions, debugging tools and ingress capture can expose in-memory credentials. Public rollout requires HTTPS and review of proxy, telemetry and browser policy. |
| Revocation and transport ordering | Both grants are checked under the admission lock and again before transport and artifact persistence. A remote provider may process an already sent request after a revoke or cancellation. |
| Private AI and database deployment | Hosted `0004` passed record preservation, forced RLS and the effective browser grant checks. The synthetic runtime continues to use the accepted owner login and TLS/recovery limits. [Hosted acceptance](phase-4c/hosted-acceptance.md) |

## Phase 5 release risks

| Risk | Remaining check |
|---|---|
| Hosted owner and upstream TLS | Restricted runtime and TLS passed locally. Apply `0005`, provision the hosted non-owner login, enable SSL enforcement and verify both actual connection legs before launch. [Database and TLS](../docs/deployment.md#database-and-tls) |
| Public email | The built-in Supabase sender cannot reach non-team users. Verify current custom SMTP configuration and confirm real registration and recovery with a controlled inbox. [Authentication and email](../docs/deployment.md#authentication-and-email) |
| Free hosting and optional providers | Confirm Vercel and event eligibility. Render Free cold starts and PDF latency need a public smoke. Keep BYOK disabled until the operator verifies live provider access. [Hosting compatibility](../docs/deployment.md#architecture-and-hosting) |

## Phase 6B.3 hosted workflow risk

| Risk | Severity | Disposition |
|---|---|---|
| RSK-30 Hosted initial proposal rejects dated commitments | High | Resolved for the designated synthetic fixture on R3: the operator-deployed UTC correction successfully proposed V1 with the exact original deadlines and hash, and both parties activated it. [Checkpoint A results](phase-6/two-party-workflow-checkpoint-a.md) · [Local remediation](phase-6/utc-deadline-remediation.md) |
| RSK-31 CLIENT sees Provider submission controls | Medium | R3 observed submission note, evidence and Submit work controls on both pending obligations in the CLIENT view after bilateral activation. The source has PROVIDER checks on the API routes; live wrong-role enforcement was not tested. Checkpoint A remains failed. Preserve active V1, obtain authorization to correct and retest role-appropriate controls and verify remaining obligation amounts before B. [R3 evidence](phase-6/two-party-workflow-checkpoint-a.md#phase-6b3-a-r3-hosted-retest--release-and-public-smoke) |
| RSK-32 Closed agreement permits a new unsettled correction | High | R4 reproduced a completed-agreement payment correction via the actual Go handler on isolated PostgreSQL. HTTP 201 and one persisted `PENDING_CORRECTION_APPROVAL` row contradict the terminal settlement boundary. Restricted-runtime and hosted enforcement remain unverified. Separate security remediation authorization and passing regression are required before release. R4 also confirmed the CLIENT submission API denial and reproduced the UI defect. [R4 investigation](phase-6/execution-control-authorization-remediation.md) |

R5 disposition for RSK-31 and RSK-32 (19 December 2026): both remediated and verified locally. Actual owner and restricted-runtime handlers reject a new completed-agreement correction from either role and serialize correction creation with closure. Frontend role/state controls and resolved-correction closure eligibility pass regression. The full local verification passed; deployed behavior and post-activation amount reconciliation remain pending separately authorized release and hosted retest. Checkpoint A remains failed. [R5 verification evidence](phase-6/targeted-security-execution-remediation.md)
