# Phase 5.1D final release verification

**2026-12-14 · PHASE 5.1D LOCALLY VERIFIED — EXPLICIT RELEASE GATES REMAIN**

## Candidate and scope

- Branch `feature/phase-1-foundation`. Approved comparison commit `d186f8cf3edf52ae6f78647b6faea83bffe2d534`. Release candidate commit `29546002eee477cc19e4b2bc8f6fa40c4814bec2`, Git tree `d2d90201330ccbbd35dce6673d046cd64dcfe2c6`.
- Verified the exact 197-file candidate tree before committing it. Compared the candidate commit tree with the tested tree before recording this evidence. The baseline has 202 tracked files and nine existing commits. The candidate has nine active guides and 43 approved renames (36 backend, seven frontend). [Approved cleanup and filename map](repository-cleanup.md#source-filename-mapping)
- Verified all 43 old paths disappear and all mapped paths exist without case collisions. Comparing the candidate application source with the baseline after reversing module and embed paths found only the two approved unused-helper removals. Checked protected deployment inputs and the preserved revision-qualified evidence citations. Old filenames remain in historical inventories and original command evidence.

## Test inventory and results

| Check | Observed result |
|---|---|
| Go discovery and build selection | `go list -json ./...` matched all 11 packages and their source, embedded, ignored and test file selections on Windows and Linux after applying the filename map. `go test -p 2 -list ^Test -json ./...` found the same 79 top-level tests across 11 packages in the baseline and candidate. |
| Windows Go format, dependencies, static analysis and build | `gofmt -l .` produced no filenames on the LF export. `go mod verify`, `go vet -p 2 ./...` and `go build -p 2 ./...` passed using Go 1.26.12. |
| Fresh and populated upgrade migrations | Ran `go test -json -count=1 -p 2 -timeout 6m -run 'TestFreshDatabaseMigrationSequence\|TestPhase2DataSurvivesPhase3Upgrade' ./internal/database` twice, first with `TEST_MIGRATION_SCENARIO=fresh`, then with `upgrade`. Each intended scenario passed and the other selector skipped. The test database used the pinned Docker PostgreSQL 17.12 Debian image, with verified loopback-only endpoints and synthetic data. |
| Full Go regression with disposable PostgreSQL | `go test -json -count=1 -p 2 -timeout 6m ./...` produced 209 pass events, zero failures and six skips. Fresh, upgrade and full together matched all 219 named Phase 5 result events exactly, including 211 pass events and eight skips. Four skip events were fresh/upgrade selectors exercised separately. The remaining skips were the historical hosted read-only fixture, two live local Ollama tests, and the restricted-role test exercised separately. |
| Restricted-role integration | Applied the repository runtime-role SQL only to the disposable PostgreSQL database after confirming its five ledger entries. The same database ran 23 focused `./internal/platform` pass events and zero skips or failures, covering agreements, execution, private workspace, cloud consent and administrative denial. The Phase 5 run had 22. The extra event is the existing `TestAgreementMembershipOnIsolatedPostgres`, which this selector included. No prior result event was lost. |
| Frontend inventory and Windows build | Clean `npm ci --no-audit --fund=false` installations. Both full `npm run test -- --reporter=json --outputFile <local-result>` runs produced the same 22 passing cases across 10 files after mapping renamed paths. The earlier focused run omitted the two tests in `src/components/auth-form.test.tsx` for normalizing and submitting credentials and for validating inputs before invoking Auth. Both passed. `npm run lint`, `npm run typecheck` and `npm run build` passed with synthetic CI values. The local browser build also passed with HTTPS fixture origins. |
| Native Linux Git checkout | Docker’s Linux engine read the candidate Git tree, checked out 197 files with Linux Git on overlayfs and reported a clean index/worktree comparison. Native Linux Go formatting, module verification, vet, build and tests passed. The Linux Go run omitted the dedicated integration database, PDF interpreter and opt-in providers. Those database and PDF checks ran in separate local rehearsals. Node 22.18.0 installed the lockfile in a separate checkout of the same tree. Frontend lint, TypeScript, all 22 Vitest cases and the production build passed. |
| Go race check | `go test -race -count=1 -p 2 ./...` passed in a Linux container with network disabled. This supplemental run covered the tests enabled without PostgreSQL, the pinned PDF interpreter or provider opt-ins. |
| Mermaid and links | The authorized headless Chromium run of `npm run validate` in `tools/mermaid/` rendered all 21 diagrams. Verified 410 local links and 112 heading anchors across the original 62 Markdown files. The final report adds seven links and five heading-anchor references. All 417 links and 117 heading-anchor references passed across 63 Markdown files. |
| Workspace security and release configuration | `node scripts/check-secrets.mjs`, `git diff --check`, and new-file whitespace checks passed. Checked Render, Vercel, Docker source and Python inputs, all 20 backend and three frontend production variables, migration target settings and the explicit CA path. `govulncheck ./...` reported no vulnerabilities. `npm audit --json` returned zero advisories, and OSV returned zero advisories for `pypdf 7.3.1` at verification time. |

## Production image and local browser rehearsal

Built the unchanged production Dockerfile from the LF candidate checkout. The tested Linux/amd64 image ID was `sha256:14551dfb1de2f069dcfe27f3fb1c0cf56bcd2c01d04b27db13532e354e20f6a0`. It ran as UID/GID 10001 with Python 3.13.18 and pinned `pypdf 7.3.1`. The runtime binary contained the exact `pdf_text_extractor.py` bytes once at SHA-256 `c79a9577d4610c0b66415c9a7762a9c8411eef52ea547e5eb7481c5f4b4737a3`.

The container applied migrations only to a fresh disposable TLS PostgreSQL service. The runtime used the restricted login with a verified synthetic CA and hostname, returned HTTP 200 readiness under 0.1 CPU and 512 MiB with a read-only root, rejected a mismatched hostname, and returned HTTP 200 after restart. The local PostgreSQL connection reported TLS 1.3.

The adapted local Phase 5 browser fixture used Edge 159.0.4402.55, local HTTPS, synthetic Auth, JWKS and Storage, and the rebuilt Go image. It exercised security headers and protected routes, signup and session restoration, logout and PKCE recovery, expired-link handling, invitation email binding, two exact approvals, private evidence and 60-second signed expiry, submissions, payment confirmation and report retrieval. The same browser uploaded a synthetic PDF and the image’s embedded parser produced text. The other agreement member was denied access. The BYOK UI kept its credential input masked, missing bilateral consent was denied, and cloud mode refused Ollama. No live credentials or provider endpoint were used. The disposable services were stopped. [Prior Phase 5 rehearsal](deployment-readiness.md)

All seven SQL files matched the previously approved SHA-256 values before and after regression in the source tree and candidate blobs. A native Linux Git checkout independently matched all seven raw digests. Git `text` remained unset on those paths. [Recorded baseline checksums](release-baseline-capture.md#integrity-and-verification)

## Verification boundaries and release gates

| Environment | Result |
|---|---|
| Local release candidate | Passed the checks above. The release tree is the one recorded in the candidate commit. |
| Hosted synthetic fixture | Historical Phase 4C verification at hosted migration `0004` used deterministic Gemini and OpenAI responses. It was not rerun during 5.1D. [Hosted fixture record](../phase-4c/hosted-acceptance.md#hosted-byok-integration) |
| Native Linux checkout | Candidate verified with Linux Git and Linux toolchains on Docker Desktop’s Linux filesystem. No separate bare-metal Linux or hosted CI run was performed. |
| Live provider verification | Gemini and OpenAI live checks were not run and remain gated. The opt-in live local Ollama cases were skipped in this regression. |
| Public deployment verification | Not performed. Phase 6 still requires separate approval for hosted `0005` and restricted credentials, the official CA and TLS on both actual hosted connection legs, exact HTTPS origins and Auth redirects, asymmetric Auth signing, actual non-team SMTP signup and recovery, and public HTTPS, Storage and regression smoke checks. [Phase 6 operator checklist](../../docs/deployment.md#phase-6-checklist-and-rollback) |

The historical personal-contact publication hold remains open. Active documentation contains no direct email address. The two historical records and existing commits were preserved under the hold. The synthetic recovery exception remains scoped to the original profile and excludes managed backup and PITR guarantees. [Publication hold](release-baseline-capture.md#public-release-hold) · [Open verification backlog](../final-verification-backlog.md)

## Corrections during verification

- The first package comparison dropped the migration subdirectory from baseline embed paths. Correcting the comparator resolved the mismatch. A Windows Git export applied CRLF to Go text files, so formatting and the production image were verified against the LF export. Linux Git then independently checked out the exact tested tree.
- The offline npm cache lacked required metadata. A clean online lockfile install succeeded. The first fixture build through an external dependency junction was rejected by Turbopack. Running in the clean checkout with directly installed dependencies succeeded. The first frontend result collection stopped on Windows console encoding and a scratch junction restriction. UTF-8 output and a separate baseline installation resolved those issues. Linux npm emitted existing ESLint peer-range overrides and a transitive deprecation warning. The lockfile install and lint passed. No runtime code correction was needed.
- The default sandbox blocked Docker and headless Chromium access. The authorized local commands ran with the needed access. The Linux Git check refreshed index stat data before comparing it with the checkout.

Codex identified the GPT-6 family. The exact variant and reasoning effort were unavailable. Verification reused the repository tests and the existing synthetic browser fixture. The candidate and this evidence are local commits. No remote push, merge, hosted configuration change, hosted migration or deployment occurred.
