# Phase 4C hosted acceptance

**2026-12-14 · Synthetic development environment**

**PHASE 4C HOSTED MVP VERIFIED — EXPLICIT LIVE PROVIDER LIMITATIONS**

The developer authorized applying `0004` to the existing Supabase development project and exercising Phase 4C through the loopback Go API and Next.js app. The starting Git revision was `85380e6` with existing Phase 2–4C changes. This pass used ponytail to reuse the migration, backup and testing patterns and applied focused security-audit guidance to the Phase 4C trust boundaries. [Implementation and prior verification](implementation-and-verification.md)

## Migration and recovery checkpoint

| Check | Observed result |
|---|---|
| Target and TLS | The existing target guard matched the approved Session Pooler on port 5432, the project-specific login, the hosted private-AI opt-in and database identity. PostgreSQL 18.1 libpq authenticated using the recorded CA and hostname with `verify-full` and TLS 1.3. PostgreSQL reported `ssl=false` for the upstream pooler leg. SSL enforcement was left as authorized. |
| Focused read-only preflight | Original ledger through `0003`, no `0004` relations or preference column, no competing write lock at the check, 21 application table fingerprints and 23 policy definitions. The server reported a default table ACL for `service_role`. Sandbox DNS initially failed before contact. |
| Current backup | PostgreSQL 18.1 `pg_dump --format=custom --schema=public --no-owner --no-acl` captured the pre-`0004` checkpoint over the same verified TLS. The existing Windows DPAPI CurrentUser key and AES-256-GCM `PLH2A1` framing were reused with a fresh nonce. The dump remained in memory and the encrypted copy is retained outside Git. Authenticated readback matched the dump digest and `pg_restore --list` verified the ledger and private table data entries. Ciphertext was 167,995 bytes with SHA-256 `c62361401dcb0cd4ff4e66032ff56c6311294db28fe8ee54a76e3075697ad4c3`. The first capture gathered the hosted fingerprints but did not retain its receipt after the catalog verifier hit a closed input pipe. The read-only snapshot was refreshed for the retained checkpoint. The same fresh encrypted checkpoint was authenticated locally and the catalog check passed after the verifier accepted early pipe closure only when `pg_restore` exited successfully and returned the expected entries. |
| Migration | The hosted `psql` wrapper reused the existing transactional cutover pattern, shared advisory lock, target and exact prior ledger gates, and bounded lock and statement timeouts. It ran the unedited `0004` SQL, revoked the hosted `service_role` default table grants, checked effective table and column privileges and appended the ledger entry in one transaction. The wrapper exited 0. All four source SHA-256 values match the ledger. |
| Record preservation | A new read-only connection matched all 21 prior application fingerprints, including documents, execution runs, artifacts, sharing projections and preferences, and all three prior ledger timestamps and checksums. The new preference revision was excluded from the old-column projection and checked independently for non-null initialization. The two new tables were empty before the acceptance workflow. |
| RLS and runtime privileges | All 23 prior policy definitions matched. Both new relations had enabled and forced RLS and the four expected membership/actor policy predicates. Older private AI tables retained forced RLS. The preference revision trigger was enabled and both provider constraints were validated. The owner and `promiseledger_app` had effective `SELECT`, `INSERT` and `UPDATE` privileges on the two new relations. The restricted application role lacked `DELETE`, `TRUNCATE`, `REFERENCES`, `TRIGGER` and `MAINTAIN` there. |
| Effective browser privileges | Both `anon` and `authenticated` had no effective table or column privileges on the checked public application tables. `service_role` had none on the two new relations and the checked server-only closure and AI relations. A separate Data API request with a publishable key returned 401 for each of seven private relations. The authenticated-browser equivalent returned 403 for each. |

The backup contains the application schema, rows and ledger. The existing original-profile dependence and exclusions for Auth identities, Storage object bytes, managed settings, ACLs and role passwords still apply. This checkpoint received authenticated catalog verification. The prior H2A restore and its acceptance remain recorded separately. [Backup and recovery runbook](../phase-3/operator-backup-recovery.md) · [Prior hosted cutover](../hosted-integration/hosted-supabase-migration-and-e2e.md)

### Final hosted migration ledger

| Version | Applied UTC | SHA-256 |
|---|---|---|
| `0001_foundation` | 2026-11-30 07:31:14.099998 | `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901` |
| `0002_phase3_closure_votes` | 2026-12-12 10:12:29.478648 | `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11` |
| `0003_phase4b_private_ai` | 2026-12-12 10:15:50.032484 | `92460d79d606aa90a73b3c9d079da881266ea45a98ba94de8fe3eaa90b159971` |
| `0004_phase4c_byok` | 2026-12-14 06:26:33.610305 | `b2e9caf89c1d8c941dfa54afde79d7e6432559d1f64240f50a97f754d06b80d5` |

The record check included four private documents, six private runs, six generated artifacts, two shared projections and two preference rows. The ignored local operator helpers ran `psql -X -w -qAt -v ON_ERROR_STOP=1` through `private/phase4c-acceptance.ps1` using `Preflight`, `CheckBackup` and `Apply`. `Apply` executed `private/phase4c-hosted-bundle.sql` (SHA-256 `ac656f3a4862cb42e6a4ed2576525f1e55fe6c42860cd2a5acee0083af4a7f2c`) and then opened the independent read-only postcheck. The migration file hashes are unchanged.

## Provider catalog and live limits

| Provider | Official identifier verified 2026-12-14 | Live account checks |
|---|---|---|
| Google Gemini | Stable `gemini-3.5-flash-lite`, with structured output and the configured minimal thinking level. [Google model page](https://aistudio.google.com/docs/models/gemini-3.5-flash-lite) · [Google thinking configuration](https://aistudio.google.com/docs/thinking#supported-models) | No developer-provided key was entered in the masked local workspace. Live metadata, extraction, cited drafting, account eligibility and quota are unverified. |
| OpenAI | Snapshot `gpt-5.4-mini-2026-03-17`, with Chat Completions and structured output. [OpenAI model page](https://developers.openai.com/api/docs/models/gpt-5.4-mini) | No developer-provided key was entered in the masked local workspace. Live metadata, extraction, cited drafting, account eligibility and billing are unverified. |

Cloud test requests used synthetic text and local deterministic provider response envelopes. Live account access requires the key owner to enter their key directly into the masked loopback workspace. The run incurred no provider charges and sent no documents to either cloud provider.

## Hosted BYOK integration

Edge 159.0.4402.55 used the local frontend and API with hosted Supabase Auth, PostgreSQL and private Storage. The ignored acceptance harness used three synthetic accounts. The provider overlay substituted the final Go HTTP transport only. The browser, Go API, database, Storage, structured response parsing, source grounding, authorization and writes used their application paths. The fixture checked the provider endpoint, expected authentication header and absence of the dummy key in the provider body or URL. The OpenAI fixture also checked `store:false`.

| Check | Observed result |
|---|---|
| Preferences and credential field | Both parties initially saw manual mode. One selected Gemini while the other remained manual. The other selected OpenAI independently. Both provider model selectors displayed their configured identifier. Each key field was masked, opted out of autocomplete, and cleared on clear and reload. No dummy key appeared in browser storage or cookies. No IndexedDB or Cache Storage entries were present in the test contexts. |
| Gemini fixture | Model metadata returned 204, private TXT extraction returned 201, and cited brief drafting returned 201. Citation offsets and quotations matched the approved source. |
| OpenAI fixture | Model metadata returned 204, private PDF extraction returned 201, and cited brief drafting returned 201. Citation offsets and quotations matched the approved source. |
| Scope and exact confirmation | For each exclusively private document, missing bilateral consent and a one-party grant both returned 403. The parties recorded independent provider-specific grants. Previews showed the exact source and omitted the key from the preview request. Dispatch required the explicit confirmation and a key. Missing confirmation returned 422, revocation returned 403, revoke/regrant made the old confirmation stale at 409, and replay of the successful confirmation returned 409. A scoped SQL check found no run rows after the rejected attempts. |
| Private Storage and history | Owner signed downloads matched the uploaded TXT and PDF bytes. The counterparty and outsider received 404 for parsed text, signed download and unshared artifact access. Only the requester saw each completed run and its provider provenance. An outsider was denied agreement-level documents and history at 404. Signed-out history returned 401. |
| Selected copying and sharing | The requester copied only the description into the unsaved editor. Amount stayed blank. The counterparty received 404 before explicit sharing confirmation, then saw only the selected description and no source quotations. The outsider still received 404. A read-only fingerprint of the synthetic agreement, versions, terms, approvals and obligations matched through inference and sharing. |
| Manual save and bilateral approval | The requester switched to manual mode, saved the reviewed draft and proposed it. A wrong hash returned 409. Both parties approved the same version and hash, and SQL confirmed two distinct approvers, one version and one hash bound to the active version. |
| Credential storage | The scoped SQL scan found no test credential in preferences, consent rows, quota rows, execution runs, artifacts, sharing projections, documents, idempotency metadata or audit events. No application column name matched an API key or credential field. Browser responses, checked API responses, and the local Next.js and Go logs contained neither dummy credential. |
| Legacy rollback control | The unmodified Go binary restarted against hosted Supabase with BYOK disabled. Readiness returned 200, owner history remained available and the cloud connection check returned 503. The installed `qwen2.5:3b` model ran locally with Ollama cloud features disabled and returned a cited draft at 201. The counterparty received 404 for that private result. Final SQL reconciled the five expected provider/operation rows, both approvals and the credential scan. Three synthetic sessions signed out. |

The initial fixture response omitted required provider envelope fields and Go rejected it at 503. After correcting the fixture envelope, one immediate browser preference transition returned 503. The harness then waited for each saved preference before advancing. Both recorded provider selections and workflows passed. The final run logged one superseded consent read with a canceled request context during the provider change. The fresh provider consent read passed. No application error handling or consent rules were changed.

## Consent scope

Cloud processing permission is agreement- and provider-scoped. An exclusively private import still requires both parties' provider grants because the preview and dispatch use the same authorization path for all agreement sources. The consent grant leaves originals, parsed text and run history requester-only. A confirmed run sends only the previewed excerpt. The consent policy was preserved. [Phase 4C contract](../../docs/16-phase-4c-byok.md#credentials-and-consent)

## Regression and security checks

| Command | Observed result |
|---|---|
| `scripts/postgres-test.ps1 -Action Test -Port 55433` with `GOFLAGS=-json` and the isolated PDF interpreter | Docker PostgreSQL 17.12 passed fresh install, populated upgrade and full Go regression. Across all three invocations, 207 named passes, zero failures and seven skip events. Four skips were migration scenario selectors covered in the dedicated runs, one was the optional read-only hosted fixture, and two were opt-in Ollama Go suites. Destructive automated tests were limited to these Docker databases. |
| `go -C backend mod verify`, `go -C backend vet ./...`, `go -C backend build ./...` | Passed on Go 1.26.12. |
| `govulncheck ./...` in `backend` and `npm.cmd audit --json` in `frontend` | Both exited 0. Go reported no vulnerabilities and npm reported zero advisories. |
| `npm.cmd run lint`, `npm.cmd run typecheck`, `npm.cmd run test`, `npm.cmd run build` in `frontend` | Passed. Vitest reported 19 tests across nine files. Next.js 16.4.6 compiled and completed all eight page-generation tasks. |
| `node private/phase4c-hosted-acceptance.cjs` with the temporary Go test overlay, followed by the unmodified Go binary | Passed. Both Go binaries built from the same worktree. The fixture binary provided deterministic provider HTTP responses and reported only a sanitized cancellation diagnostic. The local overlay and browser harness are ignored operator files. |
| `npm.cmd run validate --prefix tools/mermaid` | All 23 diagrams rendered on the approved rerun. The initial sandboxed run could not launch Chromium. |
| `node scripts/check-secrets.mjs`, `git -c core.safecrlf=false diff --check`, `Get-FileHash` on the four migration files | Passed. All four source hashes match the final hosted ledger. |

The focused review covered key handling, provider dispatch, consent admission and revalidation, agreement-scoped ownership, result sharing and database grants. No new critical or high-severity security finding was confirmed in that scope. The synthetic owner runtime, incomplete pooler TLS, and independent recovery are existing deployment risks. The SDK and runtime provide no memory zeroization guarantee, and provider policies govern processing after a live request is sent.

## Deployment gates

Public activation requires separate authorization, live provider smokes, a restricted runtime identity, verified persistent TLS and SSL enforcement on both database connection legs, and verified HTTPS/CORS and ingress/telemetry credential controls. Registration-email delivery, privacy and retention review, independent recovery, and unavailable managed backups and PITR remain recorded limits. [Release runbook](../../docs/10-deployment.md) · [Verification backlog](../final-verification-backlog.md)

When each key owner has authorized access, the remaining verification is one model metadata check, one synthetic extraction and one cited drafting request per provider from the masked loopback workspace. Keep hosted deployment and Phase 5 separately gated. [Operator verification procedure](../../docs/16-phase-4c-byok.md#configuration-and-operator-verification)

This pass updated the README and operating contract, delivery, deployment and local-development guides, the Phase 4C contract, and the evidence index, decision log, risk register, verification backlog and model-usage log. Application source files and original migration files retained their existing working-tree contents. BYOK was enabled only in the test process. The loopback services and isolated test database were stopped after verification, with the test volume preserved. Synthetic hosted verification records were retained. No commit, push, public deployment or SSL setting change was made.
