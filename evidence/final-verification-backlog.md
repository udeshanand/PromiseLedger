# Consolidated final verification backlog — updated 2026-12-21

## Phase 6B.3-R8 local amendment remediation — 2026-12-21

- **R8 IMPLEMENTED — LOCAL REMEDIATION VERIFIED — COMMIT AUTHORIZATION PENDING.** Actual PostgreSQL HTTP handlers reproduced C's missing V2 before remediation and verified both member reads, immutable history, exact approvals and unchanged denied-request snapshots afterward. Full Go, restricted-runtime, frontend, typecheck and production build passed. Hosted RSK-33 remains open. Preserve A-PRIMARY ACTIVE revision 10 and its existing V2. Resume C from the previously persisted proposal after separately authorized commit/release and independent hosted verification. Matrix 13 remains required before closure. [R8 remediation](phase-6/amendment-read-contract-remediation.md)

## Phase 6B.3-C/D/terminal — 2026-12-21

- **FAILED — REMEDIATION REQUIRED.** The authorized PROVIDER proposed V2 with the approved seven-day second-deadline extension. Both reports show V1 ACTIVE and V2 PROPOSED with matching hashes and preserved history, but both member views omit V2 comparison and approval controls. Source inspection identified the member versions query's `INITIAL` filter. Preserve A-PRIMARY ACTIVE revision 10; correct the member read contract under separate authorization and resume from the existing proposal. D and terminal mutation checks are NOT RUN. The operator requires matrix 13 to be separately authorized and completed before closure. [Combined acceptance report](phase-6/two-party-workflow-checkpoint-c-d-terminal.md)

## Phase 6B.3-B hosted execution and payment — 2026-12-21

- The operator authorized B. Fresh public readiness and both isolated authenticated sessions passed. DELIVERABLE-1 progressed through first submission with synthetic evidence, revision request, second submission with distinct evidence and CLIENT acceptance. Both members downloaded the first file and matched its SHA-256; the corrected file's CLIENT copy matched independently. Both pre-confirmation reports showed one reported 800000-paise payment and zero confirmed amount. PROVIDER confirmed once and both refreshed final reports matched exactly, including 800000 confirmed paise, preserved original V1 hash, two revisions/evidence files, one confirmed payment and zero closure votes. The agreement remains ACTIVE revision 9 and DELIVERABLE-2 remains untouched, PENDING, 1200000 paise. [Checkpoint B evidence](phase-6/two-party-workflow-checkpoint-b.md)
- **Checkpoint B hosted verification passed; Checkpoint C authorization pending.** The first explicit navigation of a distinct, previously unused 60-second signed URL at 101 seconds after issuance returned structured status code 400 `InvalidJWT` for expiry and no file contents. Do not repeat the completed business operations. Checkpoint C remains separately gated. Broader outsider Storage, wrong-role mutation, approval replay, private workspace and hosted terminal-state mutation coverage remain open. [Acceptance matrix](phase-6/two-party-workflow-acceptance-plan.md)

## Phase 6B.3-A-R7 hosted Checkpoint A — 2026-12-21

- **Checkpoint A hosted verification passed; Checkpoint B authorization pending.** PR #5 merged at `6a3198bb9176e8e1a6bd27d5816e9987b664389a`, matching the approved tree `57ed82f730a486fc19b51ba7f6446fb1419e6cbe`; post-merge Foundation CI passed. Render live deployment metadata and explicit operator-confirmed Vercel production metadata identify that merged release. The 19 December isolated CLIENT and PROVIDER views reconciled A-PRIMARY ACTIVE revision 5, the original approved version/hash and bilateral approvals, exactly two pending obligations, 2000000 paise total at the original UTC deadlines, zero submissions/payments/confirmed amount and the corrected role-specific controls. A 21 December transient Render 502 recovered on bounded retry; final public health, authentication rejection, HTTPS and exact CORS smoke passed. [R7 evidence and executable B procedure](phase-6/post-deployment-checkpoint-a.md)
- Preserve A-PRIMARY. Begin only with separate B authorization, after a fresh readiness and both-session check. Run matrix 06–08 for DELIVERABLE-1 at 800000 paise; keep DELIVERABLE-2 untouched. The R5 local security evidence remains the terminal-state enforcement evidence. Live terminal-state mutation, wrong-role API writes, approval replay, broader isolation and Storage/private-workspace coverage remain unverified in this read-only retest. [Acceptance matrix](phase-6/two-party-workflow-acceptance-plan.md)

## Phase 6B.3-A-R6 release preparation — 2026-12-19

- R5 local results are accepted. Prepare the reviewed source/evidence candidate from the verified main baseline and monitor CI on its dedicated draft PR. Merge, deployment and read-only hosted checkpoint A re-verification remain separately gated. [Release preparation](phase-6/security-execution-release-preparation.md)

## Phase 6B.3-A-R5 local remediation — 2026-12-19

- The operator authorized targeted backend terminal-state and frontend execution-control correction. The local PostgreSQL owner and restricted runtime verified new correction denial for both roles after bilateral closure, exact idempotent replay with unchanged stored history, and both final-closure/correction race outcomes. Frontend role and state regressions, production build and full local Go/migration suites passed. Review and authorize the release separately, then reverify the preserved ACTIVE revision 5 fixture with the read-only amount, deadline, membership and role-control procedure. Checkpoint A remains failed until hosted re-verification; B remains gated. [R5 remediation evidence](phase-6/targeted-security-execution-remediation.md)

## Phase 6B.3-A-R4 execution-control investigation — 2026-12-19

- The pending CLIENT submission form was reproduced locally. An isolated authenticated CLIENT submission returned 403 with no persisted submission, linkage, state or audit change; the corresponding PROVIDER submission and CLIENT revision/acceptance workflow succeeded. A separate completed-agreement payment correction returned 201 and persisted a pending correction record, contradicting bilateral closure settlement. R4 stopped at the security authorization gate before production source edits. Authorize the targeted backend state remediation and completion of UI corrections before release. The original active fixture is preserved; read-only hosted amount reconciliation and role-control verification remain pending. [R4 audit and regression results](phase-6/execution-control-authorization-remediation.md)

## Phase 5 production deployment preparation — 2026-12-14

- Obtain authorization for hosted `0005` and `promiseledger_runtime`, confirm effective grants, and verify the official CA and TLS on the active hosted runtime after the operator enables SSL enforcement.
- Confirm final Render and Vercel settings and eligibility, Supabase asymmetric signing, exact Auth redirects and a working SMTP sender. Verify signup, confirmation and recovery with a non-team controlled inbox and the actual production URLs.
- Exercise the manual-first synthetic agreement through the public URL, including access denials, signed Storage expiry and a cold and warmed PDF upload. Use live provider checks before enabling optional public BYOK. [Phase 6 execution order](../docs/deployment.md#phase-6-checklist-and-rollback)

## Phase 4C hosted checkpoint — 2026-12-14

- Hosted migration `0004` and independent postchecks passed. All 21 original application table fingerprints, 23 policy definitions and three prior ledger entries matched. Hosted browser-role privileges and direct Data API denials were verified. [Phase 4C hosted acceptance](phase-4c/hosted-acceptance.md)
- The controlled hosted browser and database run passed both provider fixture paths, bilateral consent, source and run privacy, selective sharing, manual approval and the local Ollama control. [Hosted BYOK results](phase-4c/hosted-acceptance.md#hosted-byok-integration)
- Live Gemini and OpenAI metadata, extraction and cited drafting remain open until the owner can enter a key directly into the masked loopback app. Account eligibility, quota, billing and live provider responses remain unverified.
- Live provider smokes gate optional public BYOK activation. Manual-first public deployment has its own HTTPS, database, email, and data-handling checks.

## Hosted cutover checkpoint — 2026-12-12

- H2A is accepted with original-profile recovery, unavailable managed backups and PITR, and temporarily disabled SSL enforcement. Independent recovery and a second custodian are deferred for the synthetic MVP. Both reviewed hosted migrations passed.
- The controlled hosted run exercised three preconfirmed Auth accounts, app-mediated private Storage, agreements and execution, local-only Phase 4B and restart persistence. The older tables below retain earlier verification gaps and acceptance decisions. [Actual hosted results](hosted-integration/hosted-supabase-migration-and-e2e.md)
- Before public deployment, verify persistent TLS in the actual runtime, enable SSL enforcement, verify registration inbox delivery and redirects, and complete least-privilege, retention, recovery and deployment gates. The later Phase 4C authorization is recorded above.

This backlog separates passed local checks, required hosted MVP gates and deferred production hardening without changing historical evidence. Phase 2 is **COMPLETE FOR HACKATHON MVP — WITH EXPLICIT VERIFICATION LIMITATIONS** by the developer's acceptance decision dated 2026-12-01. The open items do not reverse that MVP decision or certify production readiness. Use synthetic data and authorized development systems only. Do not include credentials, JWTs, invite tokens, personal data or real agreements in evidence.

## Phase 3 mandatory local verification — passed

Official local PostgreSQL 17.12 fresh and Phase 2 upgrade migration rehearsals passed. The complete counted Go suite had 105 passed named test events, 0 failed and 3 skipped; the two migration skips passed separately and the hosted read-only fixture was intentionally disabled. Evidence/payment-history amendment preservation, rejected activation rollback, report reconciliation/privacy, financial and closure races, evidence association and pagination passed. See `phase-3/docker-postgres-verification.md`. No local Phase 3 MVP matrix case remains open.

## Phase 3 mandatory hosted MVP verification

| Gate | Evidence still needed |
|---|---|
| Hosted PostgreSQL preflight and migration | Dashboard project and Session Pooler match are developer-confirmed. Managed backups and PITR are unavailable. The original archive authenticated and restored to isolated PostgreSQL 17.12. The verified-TLS preflight matched Phase 2. The reviewed bundle remains scoped to `0002`, and both `0002` and `0003` are unapplied. Complete independent recovery with the developer's offline identity and repeat the preflight. Disabled upstream SSL enforcement requires explicit synthetic-MVP acceptance or a separately authorized change. H2B requires separate authorization. [H2A closure and operator actions](phase-3/h2a-closure-verification.md#operator-follow-up-and-current-results) |
| Agreement-level private Storage | H1 confirmed the expected bucket is private, the server key works for metadata, and RLS is enabled without browser policies. H2 must verify real synthetic upload/download, unrelated-user and cross-agreement denial, 60-second signed URL expiry, metadata, report privacy and scoped cleanup. [Storage preflight](phase-3/hosted-migration-readiness.md#supabase-auth-and-storage) |
| Authenticated two-party lifecycle | H1 confirmed Auth and compatible JWKS service availability. H2 must exercise synthetic sign-in and agreement activation, submission/revision/acceptance, payment dispute/correction, amendment, bilateral closure, refresh persistence, unrelated-user denial and browser report review. [Browser acceptance plan](phase-3/hosted-migration-readiness.md#verify-the-synthetic-browser-workflow-and-private-storage) |

## Deferred consolidated Phase 2 end-to-end verification

| Item | Evidence still needed |
|---|---|
| Persisted version comparison with differing content | In the authenticated application, create/use a synthetic agreement with at least two persisted versions; compare changed, added, removed and unchanged terms against stored content; verify authorized participant access and unrelated-user denial. The focused UI regression test is useful implementation evidence but does not establish persisted live behavior. |
| Invitation redemption idempotency replay | Capture initial and same-key/same-payload authenticated HTTP responses and response equivalence; capture changed-payload conflict if applicable; verify no duplicate membership, invitation, audit or related business event. |
| Approval idempotency replay | Capture initial and same-key/same-payload authenticated HTTP responses and response equivalence; capture changed-payload conflict if applicable; verify no duplicate approval, obligation activation or audit event. |
| Independent live database side-effect counts | Read-only counts for relevant agreement, invitation, membership, version, approval, obligation and audit rows before/after applicable replays, using authorized DB access. Preserve prior successful activation database evidence; do not alter existing approved agreements. |
| Client approval direct HTTP status | Capture the actual response status for the Client's approval of the exact version/hash during a fresh synthetic two-party flow. Existing UI and persistence evidence remains accepted for MVP; the status itself was not captured. |
| Live environment connectivity | Restore and verify authenticated application/API/database connectivity with the approved development environment. Prior bounded attempt recorded unavailable DB connectivity, unavailable authenticated session, missing `psql`/test URL and a local API bind conflict. Do not expose or copy credentials into evidence. |

## Production security and operational hardening

These remain explicit pre-production limitations, even though they do not block the synthetic hackathon MVP acceptance:

- **Registration email delivery and inbox verification:** test with a controlled inbox and verify confirmation, redirect and recovery flows before relying on self-registration.
- **Strict TLS server identity verification:** replace MVP `sslmode=require` with certificate and hostname verification (`verify-full`) and managed CA trust.
- **Restricted database runtime credentials:** stop using an owner/bypass-RLS runtime role; use a least-privilege runtime role and verify RLS, transaction-local actor scoping, and write privileges against the hosted database.
- **Production security audit:** conduct a scoped independent review and resolve findings before real customer data.
- **Restricted-role closure grant:** the synthetic NOLOGIN role rehearsal found `promiseledger_app` lacks direct `closure_votes` SELECT. The approved MVP uses an owner runtime; add a reviewed forward grant migration and verify hosted RLS before any restricted-runtime switch.
- **Backend authorization as the effective boundary:** while the current runtime DB role bypasses RLS, Go membership/role checks are the effective access control. Revalidate every object and operation and remove the bypass before production.
- **Privacy and retention review:** define retention, deletion, and shared-record/account-deletion behavior before onboarding real customers; keep demo content synthetic.
- **Audit integrity:** establish and test trusted external checkpoints because a privileged database operator can rewrite the application hash chain.
- **Signed download residual:** issued 60-second URLs remain usable until expiry after access revocation; document and retain the accepted exposure window or change the design before production.

## Other tracked release and feasibility checks

These are existing project risks, not new Phase 2 requirements:

- Verify official hackathon rules, event eligibility and cutoff; confirm hosting-plan eligibility before release (risk register RSK-04/05).
- Run authorized hosted CI and verify the intended HTTPS deployment only when separately approved (RSK-14 and delivery checklist); no successful hosted CI/deployment is claimed.
- Benchmark an available local Ollama model on synthetic fixtures and record actual model/hardware/results before claiming inference capability; the prior environment had no installed model and no inference result (RSK-02).
- Measure Render cold-start behavior and retain bounded request behavior for the synchronous API (RSK-10).
- Reassess the aggressive delivery schedule and scope before release; preserve security gates (RSK-06/15).

## Phase boundary

Phase 3 was authorized on 2026-12-03 and implementation is complete. Phase 3 MVP acceptance is not yet granted. The following new gates are open and do not change Phase 2 acceptance or the historical deferred list above:

| Phase 3 item | Evidence still needed |
|---|---|
| Migration and DB-backed workflows | Local PG17.12 fresh/upgrade migrations passed; full suite 105 named pass events, 0 failed, 3 skipped (two separately passed migration tests and one deliberately disabled hosted fixture). No mandatory local case remains. Hosted preflight/migration, Storage and browser gates are separate. |
| Agreement-level evidence authorization | Against authorized development Supabase Storage, upload/download synthetic evidence for a member; verify unrelated member and cross-agreement denial, 60-second signed URL, file metadata restrictions, private bucket, and cleanup. A private bucket or mocked Storage helper is not proof of isolation. |
| Two-party browser lifecycle | Verify synthetic submission/revision/acceptance, payment confirmation/dispute/correction, amendment activation, bilateral closure, activity/report, refresh persistence and unrelated-user rejection. No connected app browser tab or authenticated Phase 3 session was available. |
| Upload crash reconciliation | Deferred operational hardening for synthetic MVP: document a bounded process to enumerate and clean unreferenced private staged objects before real customer use; never delete referenced evidence. |
| Post-closure and HTML report review | Verify state restrictions and report disclosure against live authorized participants; confirm only intended actor/resource data appears and no operational metadata is exposed. |

Stage H1 authorization covered read-only hosted inspection. Stage H2 requires separate authorization for migration and synthetic hosted acceptance. Hosted AI, deployment and release remain separate gates. See [Phase 2 follow-up](phase-2/acceptance-follow-up.md), [Phase 3 evidence](phase-3/README.md), [risk register](risk-register.md), and [decision log](decision-log.md).

## Phase 4B verification additions — 2026-12-10

- The original private-input Phase 4B is authorized for isolated local development. Phase 4C consent and OpenAI, Phase 4D Gemini and P1 credential persistence remain separate.
- Remediate the Go toolchain security findings before acceptance. The Go 1.25.0 scan reported 48 reachable standard-library advisory findings. npm reported one low transitive advisory. The pinned Python parser had zero published advisories in its PyPI release metadata.
- The local tests used a private Storage API fixture. The existing Phase 3 hosted migration, object expiry/isolation and authenticated lifecycle gates require separate authorization and evidence.
- A cold local Ollama request can still exceed the 12-second deadline. Natural-language amount and date extraction remains limited. PDF import supports static text-based documents. OCR, encrypted PDFs and interactive PDFs are unsupported.
- See actual commands, browser captures and limitations in the [Phase 4B evidence](phase-4/phase-4b-verification.md).

## Phase 4B local acceptance — 2026-12-12

- Closed the local dependency gate with Go 1.26.12 and lint-only `minimatch` 11.0.12. Both Go source targets reported zero findings. npm audit reported zero advisories. Local PostgreSQL migrations and regressions, builds, live Ollama and authenticated desktop/mobile checks passed. The first live brief produced an empty draft and passed on the unchanged retry. [Phase 4B security remediation](phase-4/phase-4b-security-remediation.md)
- The developer recorded **PHASE 4B ACCEPTED FOR LOCAL HACKATHON MVP — WITH EXPLICIT LIMITATIONS**. The backend recorded 164 named passing events across three harness runs and the frontend passed 16 tests. Authenticated desktop/mobile checks passed. Hosted Phase 3 acceptance and Phase 4B database and Storage acceptance remain pending. Phase 4C requires separate authorization. [Acceptance record](phase-3/h2a-closure-verification.md#phase-4b-developer-acceptance)
