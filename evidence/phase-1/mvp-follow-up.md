# Phase 1 hackathon MVP verification — 2026-11-30

**Result: PARTIALLY COMPLETE.** ADR-18 records the user-approved single-project infrastructure exception. No Phase 2 workflow, commit, push or deployment occurred. This report supersedes earlier Phase 1 connection/migration status; those earlier reports remain historical evidence.

## Inventory and decision

Read root `AGENTS.md` (no nested tracked instructions), README, Foundation v1.2 architecture/data/API/security/delivery/deployment docs, ADR/decision log, prior Phase 1 reports, migration runner and SQL, configuration, environment templates, tests, CI and recent Git history. The working tree already held uncommitted sign-out and Storage-header fixes plus prior evidence; those changes were preserved. The user explicitly approved a single dedicated non-production Supabase project, Session Pooler port 5432, `sslmode=require` for the synthetic hackathon MVP, optional migration/test URLs, and deferral of separate CA/runtime/test infrastructure. ADR-18 records the security consequence. No real customer data is authorized.

The ignored `backend/.env` had a correctly URL-encoded Session Pooler connection and the required variable names. Only its `DATABASE_URL` TLS query mode was changed from `verify-full` to `require`, without displaying or overwriting other values. The ignored `frontend/.env` supplied the three public variables; the development helper now reads `.env.local` when present and otherwise `.env`. Modern `sb_secret_` and `sb_publishable_` prefixes were verified without exposing values. `MIGRATION_DATABASE_URL` and `TEST_DATABASE_URL` remain absent and are optional for normal startup. No Docker service was needed.

## Database preflight, migration and catalog

Read-only pgx connection using in-memory `sslmode=require` succeeded through the configured Session Pooler. `SELECT 1` succeeded. Before migration, `public` contained **zero tables**, no `schema_migrations` ledger, no `promiseledger_app` role and no function-name collision with the foundation migration. The connected login had `CREATE` on `public` and role-creation capability. The user had previously confirmed this is the dedicated non-production project; the migration contains no `DROP`, `TRUNCATE` or unrelated-table operation. The explicit `scripts/dev.ps1 -Target backend -Action migrate` first failed to connect inside the sandbox, then succeeded on approved unsandboxed retry using the configured `DATABASE_URL` fallback. Normal API startup did not run migrations.

The read-only post-migration catalog check returned:

| Check | Observed |
|---|---:|
| PromiseLedger domain tables | 16 of 16 |
| Public tables including migration ledger | 17; no unrecognized public tables |
| `schema_migrations` rows | 1 |
| Embedded migration SHA-256 matches ledger | Yes |
| Domain tables with RLS enabled | 16 of 16 |
| Public RLS policies | 17 |
| Domain constraints | 147 |
| Domain indexes | 48 |
| Non-internal domain triggers | 7 |
| Audit event hash and idempotency fingerprint columns | Both present |
| `anon` / `authenticated` direct `agreements` SELECT | Both false |

These are **structural catalog checks**, not proof that each constraint, trigger or policy behaves correctly under concurrency. Seven database integration tests explicitly skipped because `TEST_DATABASE_URL` is unset. They call `RunMigrations`, write persistent synthetic fixtures, and switch roles; they must never run against the existing Supabase project. A disposable database is deferred under ADR-18. No rollback, payment guard, idempotency replay, audit concurrency or runtime RLS behavior test passed.

## Auth, API, browser and Storage

- A read-only HTTPS Auth health request using the configured `sb_publishable_` key returned **200**. Prior JWKS metadata advertised ES256. Backend JWT signature, issuer, audience, expiry and subject unit tests passed. A real registration, verification, login, PKCE callback, authenticated `/api/v1/me`, session restoration/refresh and logout were **not run** because the developer has no controlled test inbox. This is the remaining mandatory functional acceptance blocker.
- The backend started with the configured PostgreSQL connection. Live `GET /health/live` returned **200**, `GET /health/ready` **200**, and unauthenticated `GET /api/v1/me` **401**. The current profile route queries only the verified JWT subject; agreement membership/role helpers are unit tested, but agreement routes are outside Phase 1 and no live cross-agreement test exists.
- Next dev started. `GET /`, `/login`, `/register`, `/dashboard` and `/auth/callback` each returned **200** as page responses. Browser navigation to `/login` showed labelled email/password fields. Browser navigation to `/dashboard` on the configured `localhost` origin redirected an unauthenticated visitor to `/login`. An initial `127.0.0.1` attempt was blocked by Next's development-origin policy; it was not counted as a product failure. No authenticated browser journey was observed.
- The configured Storage bucket returned **200** to a backend-only `sb_secret_` metadata lookup and reported `public=false`. A uniquely named synthetic text object uploaded through the Go Storage adapter; a 2-second signed URL returned **200** immediately and **400** after four seconds. Exact-object cleanup through the Storage API returned **200**. No private user file or agreement data was used. Because no test identity/agreement exists, membership-controlled upload, cross-agreement denial and application HTTP evidence routes remain unverified. The existing adapter unit tests cover server-controlled paths, type/size/content checks and authorization stubs.

## Security boundary and limitations

The remote URL uses `sslmode=require`: traffic is encrypted, but the certificate and hostname are not verified. `disable`, `allow`, `prefer` and unspecified TLS modes are rejected for remote URLs by config validation. `verify-ca` and `verify-full` remain supported. The current Supabase `postgres` login is not a superuser but has `BYPASSRLS`, role creation and database creation capability. Thus table RLS and app-role audit/approval privilege limits **do not constrain this backend connection**, even though their schema objects exist. `WithActor` does not restore RLS for an owner/bypass login. The Go API must make the final membership/role decision on every route. Only `/api/v1/me` is currently implemented as an authenticated route; its live authenticated behavior remains untested. This is a synthetic-demo exception, not production readiness.

The browser has only the publishable key; the backend secret key and PostgreSQL password remain in ignored backend environment settings. Modern Storage secret keys are sent on `apikey`, not as bearer JWTs. JWT verification uses the signed user access token and trusted JWKS separately. Exact CORS origins, private bucket, 60-second application signing limit, canonical hashing, audit and idempotency code remain. Source review found no confirmed exploitable defect in the implemented Phase 1 HTTP routes, but no production security audit or full live authorization test was performed.

## Commands and outcomes

| Command/check | Actual result |
|---|---|
| `go fmt ./...` (`backend/`) | Exit 0 |
| `go test ./...` (`backend/`) | Exit 0; non-database packages passed; seven PostgreSQL integration cases skipped |
| `go test -v ./internal/database` (`backend/`) | Exit 0; exactly seven skips, not passes |
| `go vet ./...` and `go build ./...` (`backend/`) | Both exit 0 |
| `npm run lint`, `npm run typecheck`, `npm run test` (`frontend/`) | All exit 0; Vitest 3 files / 5 tests passed |
| `npm run build` (`frontend/`) | First attempt failed with transient `.next` `EPERM`; retry exit 0, seven static pages generated |
| `scripts/dev.ps1 -Target frontend -Action typecheck` | Exit 0 using existing `frontend/.env` fallback |
| Explicit `scripts/dev.ps1 -Target backend -Action migrate` | Sandbox connection failure (exit 1); approved unsandboxed retry exit 0, migration applied |
| Read-only pre/post migration pgx probes | Connection and SQL succeeded outside sandbox; catalog results above |
| Backend HTTP smoke | `/health/live` 200, `/health/ready` 200, unauthenticated `/api/v1/me` 401 |
| Frontend HTTP/browser smoke | Five page GETs 200; unauthenticated dashboard browser redirect to `/login` |
| Synthetic Storage probe | Upload success, 2-second sign success, GET 200 then 400 after expiry, cleanup HTTP 200 |
| `node scripts/check-secrets.mjs` and `git diff --check` | Both exit 0 at final check |

No Go unit-test total is inferred beyond package output. Hosted GitHub CI did not run. Real-account browser E2E, database integration/concurrency tests and cross-agreement Storage authorization are **NOT RUN/BLOCKED**, not passed.

## Files, skills and agents

This MVP pass changed `README.md`, `backend/.env.example`, `backend/README.md`, `backend/cmd/api/main.go`, `backend/internal/config/config.go`, `backend/internal/config/config_test.go`, `docs/02-architecture.md`, `docs/10-deployment.md`, `docs/12-phase-1.md`, `docs/13-local-development.md`, `evidence/decision-log.md`, `evidence/risk-register.md`, `evidence/phase-1/README.md`, `scripts/dev.ps1`, and this report. It also changed only the TLS query mode in ignored `backend/.env`. The pre-existing uncommitted Storage and frontend sign-out fixes/reports remain in the worktree. No commit was made. Temporary database and Storage probe source files were removed; synthetic Storage cleanup returned 200.

The installed `ponytail` skill was read and used to keep the config and helper changes in existing paths with focused tests. The repository `security-audit` skill was read and used in focused source-review mode; its reviewer did not run live probes under that skill's strict sandbox rule. The explicitly authorized connection, migration and Storage checks were run separately by the lead. `frontend-design` and `ui-ux-pro-max` were not used in this pass because no frontend interface changed. Subagents: backend owned configuration/tests, security independently reviewed trust boundaries, and QA ran local checks and browser smoke without database mutation. The lead owned migration preflight/execution, live catalog and Storage probes, ADR and acceptance decision. Actual model/effort metadata were not exposed; they remain UNKNOWN.

## Acceptance decision and next action

Functional MVP foundation now has a running API/UI, live PostgreSQL connection, applied migration, verified catalog, Auth service connectivity, private Storage infrastructure check, and passing local checks. **Phase 1 is not complete** because a controlled identity is unavailable for real Auth, authenticated profile retrieval and protected dashboard/session lifecycle. Seven destructive database cases are explicitly deferred to a disposable database; this is a documented production-hardening limit under ADR-18. The owner-runtime and `sslmode=require` risks above remain accepted only for the synthetic hackathon MVP.

Next action: provide a controlled synthetic Supabase test identity with access to its verification inbox; then run registration through logout and authenticated `/api/v1/me` in a browser. Stop at the Phase 1 boundary until that acceptance gate is verified. Phase 2 remains unauthorized.
