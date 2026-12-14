# Phase 3 local PostgreSQL verification — updated 2026-12-04

## Completion sprint — 2026-12-04 (current result)

**LOCAL DATABASE VERIFICATION PASSED — HOSTED PREFLIGHT AND MIGRATION APPROVAL PENDING.** The local server returned `17.12 (Debian 17.12-1.pgdg12+1)` from the dedicated `postgres:17.12-bookworm` test container on `127.0.0.1:55433`. The prior PostgreSQL 17 checkpoint and PostgreSQL 18.7 history below remain preserved; their incomplete outcomes describe those earlier runs.

### Mandatory local verification

`scripts/postgres-test.ps1 -Action Test -Port 55433` passed the empty-database 0001→0002 install, the synthetic Phase 2 0001→0002 upgrade, and all Go packages. A counted `go test -json -count=1 -timeout 5m ./...` run with explicit guarded `TEST_DATABASE_URL` recorded **105 passed named test events, 0 failed, 3 skipped, 10 passing packages**. Two skips (`TestFreshDatabaseMigrationSequence`, `TestPhase2DataSurvivesPhase3Upgrade`) are intentional in the main suite and both passed separately in their isolated databases during the harness run. `TestUnrelatedFixtureReadOnlyAgainstMVP` remains disabled because hosted access was forbidden; it is a hosted preflight item, not a missing local test. The ledger still contains 0001 checksum `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901` and 0002 checksum `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11`; replay, constraints, indexes, triggers and RLS catalog checks passed. The upgrade rehearsal preserved the earlier synthetic counts: 2 profiles, 1 agreement, 2 memberships, 1 active version/term, 2 approvals, 1 accepted obligation and 1 audit event.

Four new persisted-state amendment cases passed: evidence and a confirmed INR 25,000 minor-unit payment each survived a removed term without row deletion, term rewrite, or lost association; attempted changes to either historical term returned HTTP 409. Before/after assertions checked the original term ID, description, obligation state, linked evidence/payment row, active version, proposal state, approval count, and audit count. Rejected final approvals left exactly the first approval, original active version, and unchanged audit count. Successful removals retained the historical obligation and activated the new version with exactly one additional approval/audit event. No product change was required.

A new synthetic report lifecycle passed against persisted participants, two versions, revision-requested and accepted submissions, associated evidence metadata, an immutable disputed INR 300.00 payment, its confirmed INR 250.00 correction, amendment activation, two closure votes and activity events. Database assertions established INR 500.00 approved amount, INR 250.00 confirmed aggregate, 2 submissions, 2 payments, 2 versions, 2 votes, accepted obligation, completed agreement, original historical term link and correction relationship. Both participants received the escaped report; an unrelated user received HTTP 404. Distinctive synthetic Storage-path, credential, token and internal-audit sentinels inserted into private metadata did not appear; reportable HTML metacharacters were escaped and report reads did not append audit events. No real Storage object was touched.

The migration command now requires `MIGRATION_DATABASE_URL` plus exact expected host, port, database and user, and never falls back to `DATABASE_URL`. A table-driven unit test covered an exact target, missing configuration and mismatches; a positive CLI run applied both migrations to a separate disposable role-rehearsal database. In that rehearsal, synthetic cluster-wide `anon` and `authenticated` **NOLOGIN** roles existed before applying 0001 and 0002. Both migrations applied; 17 tables had RLS, 18 policies existed, and those browser-role names had zero direct domain-table privileges in this vanilla cluster. `promiseledger_app` had `agreements` SELECT but no `closure_votes` SELECT. The disposable role database and both synthetic roles were then dropped. This is not Supabase-managed role or Auth equivalence. The missing restricted-app-role `closure_votes` grant matters only if switching away from the approved MVP owner runtime; it needs a reviewed forward privilege correction and a hosted-role check before that production-hardening switch. Hosted default privileges may differ, so the preflight must inspect `pg_default_acl` and post-migration actual `anon`/`authenticated` grants.

`go vet ./...`, `go build ./...`, frontend lint/typecheck, 7 frontend files and 12 tests, frontend production build, `node scripts/check-secrets.mjs`, and `git diff --check` all passed. The Windows Go race detector remains unavailable with `CGO_ENABLED=0` and no C compiler; independently synchronized PostgreSQL races already ran and passed, so this is deferred production hardening. No hosted database, Auth, Storage, CI, deployment, or Phase 4 action occurred.

### Mandatory hosted MVP verification

Run the [read-only preflight and postcheck](../../scripts/hosted-migration-checks.sql) with explicit authorization, verify hosted project identity/ledger/checksums/0002 absence, role/default-privilege behavior, table sizes and lock risks, and prove a recoverable backup or scoped logical dump plus isolated restore. Obtain separate migration approval before running the command. After migration, verify actual grants and schema, then exercise synthetic authenticated two-party lifecycle, unrelated-user denial, report review and private Storage upload/download isolation and 60-second signed URL behavior. These gates remain **NOT RUN**, so Phase 3 is still unaccepted.

### Deferred production hardening

Restricted non-owner runtime and hosted RLS enforcement, `promiseledger_app` closure-vote grant correction, TLS `verify-full`, Windows Go race detector, full managed-platform recovery, registration inbox delivery, and staged-object crash reconciliation are tracked separately; none is claimed complete by this local pass.

## Earlier PostgreSQL 17.12 version-alignment checkpoint (preserved)

Hosted Supabase version was reported by the user from an independently executed read-only version query: PostgreSQL 17.12 on `aarch64-unknown-linux-gnu`, GCC 15.2.0, 64-bit. No hosted connection was made by this verification. Docker Hub’s official `postgres:17.12-bookworm` tag was verified and the local image was pulled. Local image ID: `sha256:1eff563f6c868b9b433566e9f3cf6e5c79fbd3b95bf70ec7277d376cdbfc50d7`; Docker resolved `linux/amd64` and the container reported `x86_64`. The test server itself returned **`17.12 (Debian 17.12-1.pgdg12+1)`**. Hosted is ARM64; SQL/transaction behavior was tested locally, but architecture equivalence is not claimed.

Docker CLI 29.2.1 and Docker Compose v5.1.0 were available; daemon connectivity and container execution succeeded after approved local Docker access. The `pg_isready` health check passed, and loopback port 55433 bound successfully. The official tag supports a multi-platform image; the local image ID and actual PostgreSQL server response above are recorded rather than assuming the tag determines runtime version. [Official PostgreSQL image tags](https://hub.docker.com/_/postgres/tags?name=17.12-bookworm)

The CI service and Compose harness now pin `postgres:17.12-bookworm`. The test container is `promiseledger-postgres17-test`, loopback port 55433, role `promiseledger_test`, with credentials in ignored `.test-postgres17.env`; its volume is `promiseledger_postgres17_test` (created 2026-12-03T17:55:47Z). `TEST_DATABASE_URL` was explicitly set by the PowerShell harness and validated by tests. No application or hosted credentials were used. The old PG18 volume `promiseledger_promiseledger_postgres_test` (created 2026-12-03T17:21:00Z) remains separate and intact; it was not mounted, reused, or deleted. Compose reconciliation removed the prior PG18 container when changing the service, so only the PG18 data volume and its historical evidence are retained.

Read-only catalog summary in `promiseledger_test`: 17 domain tables plus the migration ledger; 52 public indexes, all valid; 152 validated constraints and 0 unvalidated constraints; 8 non-internal triggers; 18 public RLS policies; 1 forced-RLS table (`closure_votes`). Extension list was `plpgsql`; `anon` and `authenticated` roles were absent. This records the local vanilla PostgreSQL result and explicitly identifies Supabase-specific role behavior that the local environment does not emulate.

| Verification | PG17.12 result |
|---|---|
| Fresh install: manually apply 0001, runner applies 0002, verify ledger and replay | PASS |
| Existing Phase 2 synthetic upgrade: apply 0001, preserve baseline state and apply 0002 | PASS |
| Migration ledger checksums | 0001 `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901`; 0002 `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11` |
| `go test -json -count=1 -timeout 5m ./...` from `backend/` | 90 passed, 0 failed, 3 skipped, 9 packages |
| Amendment activation/history rollback; closure restriction/voting; cross-payment cap race | PASS; details below |

**Current outcome: LOCAL DATABASE VERIFICATION FAILED — REMEDIATION REQUIRED.** The required local matrix still has unverified cases listed below; this does not accept Phase 3. Hosted backup/recovery, Storage isolation and the authenticated two-party lifecycle are also open. CI was edited locally but not pushed or triggered. No hosted migration, mutation, Storage operation, or deployment occurred.

The following PG18.7 material is retained as historical evidence and is not the primary compatibility result.

## Historical PostgreSQL 18.7 outcome (preserved)

**LOCAL DATABASE VERIFICATION FAILED — REMEDIATION REQUIRED.** The migration paths and the executed local Go tests passed, but the requested Phase 3 database matrix is not complete. Amendment and closure route/concurrency coverage and several obligation, evidence-association, rollback, pagination and financial edge scenarios remain unverified. Hosted Supabase Storage isolation and the authenticated two-party browser lifecycle remain separate acceptance gates. This is not Phase 3 MVP acceptance.

No confirmed Phase 3 product defect was found in the executed scenarios. Initial harness runs exposed PowerShell URL interpolation and fixture-ordering errors; both were test-harness defects and were corrected before the final passing runs. No hosted Supabase migration, business-record mutation, Storage operation, deployment, or Phase 4 work was performed.

## Repository state and decisions

The starting worktree contained extensive uncommitted Phase 1 follow-up and Phase 3 implementation work. All of it was preserved. This verification added the isolated test harness, database URL safety checks, migration scenarios, Phase 3 PostgreSQL handler regression coverage and this evidence. No commit was created. Foundation v1.2 and the existing modular monolith were retained; the authorized test infrastructure required no architecture decision record.

At the time of this historical run, the hosted PostgreSQL major was unknown and GitHub Actions used PostgreSQL 16. The historical run pinned `postgres:18.7-bookworm`; it was later superseded for compatibility planning by the independently reported hosted PostgreSQL 17.12 result above. PostgreSQL 13 remains the source-level minimum inferred from `gen_random_uuid()` being available in core since PostgreSQL 13; it is not the chosen baseline. [PostgreSQL 13 release notes](https://www.postgresql.org/about/news/postgresql-13-released-2077/)

Docker CLI 29.2.1, Docker Compose v5.1.0, Go 1.25.6 and Node.js/npm were available. The Docker daemon initially denied the sandbox pipe; after the approved local daemon access, container execution worked. Port 55432 was available. The test container binds only to `127.0.0.1`; the database name and credentials are dedicated. Local values are in ignored `.test-postgres.env`; the password and connection URL are intentionally omitted from evidence.

## Environment and safety

- Official historical image: `postgres:18.7-bookworm`, resolved image digest `postgres@sha256:e742a2668255221388004f3a42b6150a2103f5054ab3a4a93ae9e4f01e551c35`.
- Server reported `18.7 (Debian 18.7-1.pgdg12+5)`.
- Container: `promiseledger-postgres-test`; loopback host port 55432; named volume `promiseledger_promiseledger_postgres_test`.
- Dedicated role: `promiseledger_test`; databases: `promiseledger_test`, `promiseledger_fresh`, `promiseledger_upgrade`.
- `TEST_DATABASE_URL` is mandatory for execution and validated against the loopback host, explicit port, dedicated login, `sslmode=disable`, and a three-name database allowlist. The tests never fall back to `DATABASE_URL`; the runner clears application/migration URLs and the opt-in hosted read-only fixture variable.
- Integration tests reject a hosted/remote URL, a non-loopback host, a non-test role, an unapproved database name, a missing URL/password/port, or unexpected query parameters.
- `pg_isready` health check passed. The container was left running for repeatable local use; `Stop` preserves its volume and `Reset` removes only this Compose project’s dedicated volume.

Start and run from the repository root:

```powershell
.\scripts\postgres-test.ps1 -Action Start -Port 55432
.\scripts\postgres-test.ps1 -Action Test -Port 55432
.\scripts\postgres-test.ps1 -Action Stop -Port 55432
```

Use `-Action Reset` only when the synthetic test database should be discarded. No `.env` or generated credential file is committed.

## Migration verification

### Fresh install

The script recreated only `promiseledger_fresh`, confirmed it had no public tables, applied migration 0001 and wrote its matching checksum to the ledger, then called the production migration runner to apply 0002. It verified two ledger rows and replayed the runner successfully. Result: **PASS**.

### Phase 2 upgrade

The script recreated only `promiseledger_upgrade`, applied migration 0001, and inserted deterministic synthetic Phase 2 records across profiles, agreement, memberships, approved active version, terms, approvals, accepted obligation and audit history. It captured these baseline counts before migration 0002:

| Table | Before | After |
|---|---:|---:|
| profiles | 2 | 2 |
| agreements | 1 | 1 |
| memberships | 2 | 2 |
| versions | 1 | 1 |
| terms | 1 | 1 |
| approvals | 2 | 2 |
| obligations | 1 | 1 |
| audit_events | 1 | 1 |

The active state and version content hash matched after the upgrade. Result: **PASS**. These are synthetic local counts, not hosted preservation evidence.

### Ledger and schema

The final ledger contained:

| Version | SHA-256 |
|---|---|
| `0001_foundation` | `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901` |
| `0002_phase3_closure_votes` | `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11` |

Migration replay passed. Catalog assertions confirmed all 17 domain tables, the `closure_votes` primary/foreign keys, forced RLS, member policy, immutability trigger, evidence `obligation_id`, composite FK and index. Existing database integration checks also verified foundational RLS, membership uniqueness, constraints, transaction rollback, idempotency and audit behavior. No Supabase Auth/Storage schema dependency or explicit `CREATE EXTENSION` statement was found in the migrations. The foundation migration conditionally handles Supabase `anon` and `authenticated` roles and creates/validates `promiseledger_app` plus project functions/policies.

## Executed verification

| Command/scenario | Result |
|---|---|
| `scripts/postgres-test.ps1 -Action Test -Port 55432` | Fresh and upgrade scenarios passed; all Go packages passed with isolated PostgreSQL. |
| `go test -json -count=1 -timeout 5m ./...` (`backend/`, with `TEST_DATABASE_URL`) | 79 named test pass events, 0 failed; 3 skipped. |
| Skipped: `TestFreshDatabaseMigrationSequence`, `TestPhase2DataSurvivesPhase3Upgrade` | These run separately in the harness against dedicated empty databases; both passed there. |
| Skipped: `TestUnrelatedFixtureReadOnlyAgainstMVP` | Opt-in hosted read-only fixture was deliberately disabled; no hosted database access was authorized. |
| `go vet ./...`; `go build ./...` | Passed. |
| Frontend `npm run lint`; `npm run typecheck`; `npm run test`; `npm run build` | Passed; 7 files / 12 frontend tests passed; all 8 app routes built. |
| `node scripts/check-secrets.mjs` | Passed. |
| `git diff --check` | Passed; Git emitted only existing LF/CRLF working-copy warnings. |
| `go test -race ...` | Not run: Go reported `-race requires cgo`; machine has `CGO_ENABLED=0` and no C compiler. |

## Phase 3 local database coverage

The new synthetic HTTP integration test uses the production handlers, a disposable PostgreSQL database and independently synchronized requests. It verified:

- An unrelated user receives 404 for an agreement obligation list; Client submission and Provider payment reporting receive 403.
- Provider submission, Client revision request, revised submission, Client acceptance, two retained submission revisions and final `ACCEPTED` obligation state.
- Zero minor-unit payment rejection, positive INR minor-unit reporting, Provider dispute, wrong correction hash rejection, exact-hash bilateral correction approval, and immutable disputed original with a linked reported replacement.
- Both correction approvals were synchronized concurrently and completed; two Provider confirmations were separately synchronized, with one HTTP 200 and one HTTP 409. Final confirmed replacement aggregate was 25,000 INR minor units and the synthetic audit event count was 10 across these lifecycle actions.
- Activity route response, report escaping of synthetic `<script>` input, and omission of private Storage metadata fields.

Additional PG17.12 tests verified amendment proposal and synchronized bilateral approval (one success, one stale-revision conflict, then successful retry), activation with an added term, updated pending-obligation mapping, rollback when changed terms would rewrite submission history, proposer-only withdrawal, and duplicate same-party approval rejection. The overdue route returned `OVERDUE`, the active version, and Provider responsibility; outsider access was denied and repeated reads changed no revision, obligation count, or audit count. A valid evidence-to-obligation metadata association persisted while the composite FK rejected a cross-agreement association. Closure was denied for outsider, outstanding obligation, reported payment, disputed payment, pending correction, and pending amendment; after exact-hash correction approval and confirmation, the resolved disputed original no longer blocked closure. Concurrent votes produced one first vote and one stale-revision conflict; duplicate voting was rejected, a fresh-revision second vote atomically completed the agreement, and post-close amendment/payment writes were rejected with three consistent closure audit events. A synchronized pair of confirmations for separate 30,000 INR minor-unit payments against a 50,000 cap produced one confirmation and one conflict; persisted state was 30,000 confirmed, one still reported, with exactly one confirmation audit event. This exposed a confirmed defect: confirmation did not recheck the aggregate cap while serializing on the obligation. The handler now locks the obligation row and checks confirmed total before confirmation; the regression test passed. A second defect was that a corrected disputed original permanently blocked closure; closure eligibility now ignores it only after a linked replacement is confirmed. The regression scenario passed.

Additional coverage verified exact same-key correction approval replay (same response), new-key duplicate approval rejection, and zero correction-approval rows after a wrong-hash attempt. Activity cursor pagination returned 100 events plus a cursor, then the remaining 2 events; unrelated-user access returned 404. The evidence association insert used synthetic metadata only and did not call Storage.

The stale-parent approval test created a second, synthetic exact-hash active baseline using separate valid draft, proposal/approval and activation transactions, then verified the old proposal returned HTTP 409 and inserted no approval for the stale version.

Further synchronized PG17.12 races covered amendment proposal versus closure vote (only one operation wins the shared revision; the agreement was then closed cleanly), payment confirmation versus closure (confirmed payment state and closure votes remained consistent, then bilateral closure completed), and client revision review versus provider resubmission (final obligation state, revision count and audit events matched the winning order). A forced synthetic audit insert failure during payment confirmation returned HTTP 500 and left the payment `REPORTED` with no confirmation audit row, demonstrating transaction rollback. The stale-parent regression also passed. Final full-suite count after these cases: **90 passed, 0 failed, 3 skipped**.

The following remain **NOT RUN / NOT VERIFIED** against PostgreSQL: evidence/payment-history amendment preservation variants; complete report-to-database reconciliation and private-field omission across every report section. Pagination beyond 100 events, invalid cursor rejection, report amount consistency, selected HTML escaping and output privacy checks are covered as listed above. The migrations conditionally handle Supabase roles `anon` and `authenticated`, but those roles are absent in the vanilla local test image, so role-specific branches and privileges were not reproduced. No explicit extension install or `auth.*`/`storage.*` schema dependency is present; Supabase Auth JWT/session behavior, managed grants/role attributes, Storage policies/signed URL expiry, pooler behavior and hosted operational controls cannot be reproduced by this local database. Storage mocks do not verify live Supabase Storage. Browser workflow, hosted CI, deployment and authenticated two-party lifecycle were not run.

## Migration risks and recovery

Migration 0002 adds a nullable column, composite foreign key and ordinary index to `evidence`, and creates `closure_votes` with RLS/policy/trigger. The runner applies each migration and its ledger insert in a transaction under a session advisory lock. The FK validation can scan existing evidence; ordinary index creation and DDL locks can block writes (and some DDL phases can block readers) for the transaction. No hosted row volume, lock duration or Supabase pool impact was measured. Schedule a maintenance window based on approved table-size and lock-time observations. Do not amend 0001 or 0002 after a hosted application; use a reviewed forward migration if the ledger proves 0002 has been applied anywhere.

Before a hosted attempt: verify project identity and exact PostgreSQL version read-only, obtain a recoverable Supabase backup/PITR confirmation and record its restore point, rehearse restore on a separate project, inspect the hosted migration ledger and schema, and have a forward-fix/restore decision owner. PostgreSQL DDL is transactional here, but a successful migration has no automatic downgrade; recovery is restore or a reviewed forward migration, never dropping shared data.

## Remaining acceptance blockers at the earlier checkpoint (historical)

1. Complete remaining DB-backed amendment, closure, financial/evidence/obligation and pagination/report matrix; fix confirmed defects and rerun the full suite.
2. Verify Supabase private Storage upload/download authorization across two agreement memberships and an unrelated account, including 60-second signed URL behavior.
3. Run the authenticated synthetic two-party browser lifecycle and persisted report review.
4. Hosted PostgreSQL 17.12 major is now known from the user-provided read-only query. Confirm actual Supabase role/extension/function behavior and backup/restore readiness through authorized read-only inspection before any migration request.

Phase 4 remains unauthorized.
