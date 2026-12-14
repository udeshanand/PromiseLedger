# Hosted Supabase Stage H1 preflight — 2026-12-10

**2026-12-12 cutover.** The developer accepted H2A's synthetic recovery and TLS limits. A fresh read-only preflight passed and migration `0002` committed. Its checksum, Phase 3 objects, closure privileges and all captured preflight table fingerprints passed re-verification. Migration `0003` then committed independently. The sections below retain the original H1/H2A assessment. [Cutover verification and ledger](../hosted-integration/hosted-supabase-migration-and-e2e.md)

**Current H2A assessment, 2026-12-12:** The developer confirmed the Dashboard project, Session Pooler parameters, unavailable managed backups and PITR, and disabled SSL enforcement. Client-to-pooler `verify-full` passed through psql and the application pgx pool. The fresh read-only Phase 2 preflight matched the expected baseline and Phase 3-only bundle digest. The recovered original reader authenticated the archive and restored it to isolated PostgreSQL 17.12. Independent key recovery still needs an owner-controlled identity and a separate-profile restore. The upstream `ssl=false` observation remains a pre-deployment limitation subject to developer acceptance for the synthetic MVP. H2B stays on hold pending independent recovery and requires separate authorization. [Current H2A closure results](h2a-closure-verification.md#operator-follow-up-and-current-results) · [Backup and recovery runbook](operator-backup-recovery.md)

**HOSTED SUPABASE REACHABLE — CONFIGURATION OR MIGRATION BLOCKERS REMAIN.**

The configured synthetic development target authenticated and matches the Phase 2 schema at the catalog checks below. Auth and JWKS endpoints responded, and the expected Storage bucket is private. Phase 3 migration `0002` is pending. Its current SQL inherits table privileges for browser roles on this host. Stage H2 also needs an approved recovery point with restore evidence, a separate migration connection and authorization, and a decision on the observed two-leg TLS posture. Phase 3 remains unaccepted. The [local Phase 3 verification](docker-postgres-verification.md) remains the source for the PostgreSQL 17.12 preservation and workflow rehearsal.

## Environment and target identity

- The ignored `backend/.env` and `frontend/.env` provide matching hosted HTTPS project origins and matching publishable keys. The three frontend public fields contain the project origin, publishable key and local API origin. No privileged value or unexpected public field was found. The privileged Storage credential is server-side and was accepted for a bucket-metadata GET. The local frontend API/CORS configuration is present. The JWT issuer and JWKS URLs are derived from the backend project origin. The configured audience is `authenticated`, the allowed algorithms are ES256 and RS256, and the configured legacy HS256 secret is inactive. The invitation secret passed the format check. The inspected configuration had all three AI flags disabled, including the default for private AI.
- The PostgreSQL URL uses the shared Session Pooler on port 5432. The pooler username's tenant suffix matched the HTTPS project reference. After authentication, `current_database()`, `current_user` and `session_user` each returned `postgres`; the existing Foundation migration checksum independently matched the historical PromiseLedger ledger expectation. The project reference, addresses and credentials are omitted. The PG server returned 17.12 on ARM64 Linux, confirming the previously owner-reported version.
- `MIGRATION_DATABASE_URL` and all four `MIGRATION_EXPECTED_*` fields were absent, as was `TEST_DATABASE_URL` in the backend file. The migration CLI requires an explicit connection with exact target fields and never falls back to the runtime URL. The working tree already contained Phase 4B files, including `0003_phase4b_private_ai.sql`. The current CLI embeds every migration file. Use a reviewed Phase 3-only snapshot for H2. [Database pool and runner](../../backend/internal/database/connection_and_migrations.go) · [Migration target guard](../../backend/cmd/api/main.go)

## PostgreSQL connectivity and TLS

| Check | Stage H1 result |
|---|---|
| DNS and TCP | Sandbox DNS failed with Windows error 11001. Approved network execution resolved two addresses and connected to port 5432. |
| PostgreSQL, pooler and runtime | Authentication, `SELECT 1` and the existing catalog preflight succeeded in a transaction confirmed read-only. An isolated Go probe used repository pgx v5.13.0 and the runtime pool settings. Pool Ping and repeated cached parameterized SELECTs across two read-only transactions passed. The application uses a pool maximum of 10, minimum of 0, 30-minute lifetime, 5-minute idle timeout and 30-second health interval. Session pooling is suitable for the runner's advisory lock design. H1 did not acquire a migration lock. |
| Server settings | UTC, UTF-8, read committed, max connections 60 and search path `"$user", public, extensions`. The runtime default was writable. H1 explicitly used read-only transactions with bounded statement and lock timeouts and rolled them back. |
| Client to pooler TLS | TLS 1.3 with `TLS_AES_256_GCM_SHA384` was observed on the authenticated libpq connection. `sslmode=require` is encryption-only here. A separate credential-free PostgreSQL TLS handshake with system trust and hostname checking failed at certificate-chain verification, OpenSSL code 19. No configured project CA was found. The hostname check did not complete. |
| Pooler to PostgreSQL TLS | `pg_stat_ssl` returned `ssl=false` for the observed PostgreSQL backend connection. Supabase documents separate TLS termination at the pooler. The dashboard's enforcement setting could not be inspected. |

ADR-18 accepts client-side `sslmode=require` with a database owner specifically for the synthetic MVP. For the H2 decision, have the project owner inspect SSL enforcement and validate the approved migration connection with the provider CA and `verify-full`. Record any explicit decision to proceed under the synthetic exception with the observed transport limitations. [ADR-18](../../docs/architecture.md#adr-18--single-project-hackathon-database-connection-approved-2026-11-30) · [Supabase SSL modes](https://supabase.com/docs/guides/platform/ssl-enforcement) · [Pooler TLS behavior](https://supabase.com/kb/troubleshooting/pg_stat_ssl-shows-ssl-false-when-connecting-via-the-connection-pooler-59edc3)

## Schema baseline, migration history and roles

| Migration | Status | SHA-256 or evidence |
|---|---|---|
| `0001_foundation` | Applied 2026-11-30 at 07:31 UTC | Hosted ledger and local file match `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901`. Phase 2 requires no further migration. |
| `0002_phase3_closure_votes` | Pending | No ledger row, closure table, evidence obligation column, Phase 3 indexes or closure trigger. Local SQL SHA-256 is `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11`. |
| `0003_phase4b_private_ai` | Absent from hosted ledger and excluded from H2 | Phase 4B worktree file. |

- `public` has exactly the 16 Foundation domain tables plus `schema_migrations`. Their catalog inventory contains 49 valid and ready indexes, 148 validated constraints, 17 policies and seven enabled user triggers. All explicitly named Foundation indexes and added constraints appeared. Table, policy and trigger name sets matched the Foundation plus ledger. All domain tables enabled RLS, and the ledger had none. Managed schemas included `auth`, `storage`, `extensions`, `graphql`, `graphql_public`, `pgbouncer`, `realtime` and `vault`. No structural drift appeared in the checked Phase 2 catalog inventory. This comparison covered object names, counts and status flags. A full normalized definition diff was outside the check.
- Aggregate counts at the checkpoint were 3 agreements, 4 versions, 2 obligations, 0 evidence records, 0 payments and 20 audit events. Total relation sizes were 32 kB for evidence and 96 kB for obligations. No other open transaction was visible in the point-in-time check. The locks on inspected tables were granted AccessShare locks. Recheck under a quiet window for the FK validation and ordinary index build. Lock duration on hosted PostgreSQL was unmeasured.
- The effective runtime is the `postgres` owner of all domain tables. It is LOGIN and BYPASSRLS, with CONNECT, schema USAGE and CREATE, table SELECT/INSERT/UPDATE/DELETE, and EXECUTE for the membership helpers. RLS was inactive for this runtime. Under ADR-18, Go authenticates callers and enforces agreement membership and party authorization. The runtime does not inherit `promiseledger_app`. Catalog checks establish privileges. No write operation was attempted.
- `anon` and `authenticated` had no effective table or column privileges on the existing public tables. The `postgres` public-schema default ACL would give both roles and `service_role` TRUNCATE, REFERENCES, TRIGGER and MAINTAIN on a new ordinary table. `0002` creates `closure_votes` without explicit revocations. PostgreSQL row policies do not cover table-wide TRUNCATE or REFERENCES. Treat the observed default grants as a migration blocker and revoke the new table's inherited grants in the creation transaction. [Foundation migration](../../backend/internal/database/migrations/0001_foundation.sql) · [Phase 3 migration](../../backend/internal/database/migrations/0002_phase3_closure_votes.sql) · [PostgreSQL row security](https://www.postgresql.org/docs/17/ddl-rowsecurity.html)
- The hosted `promiseledger_app` is NOLOGIN and NOBYPASSRLS. The hosted closure table does not exist, so its SELECT permission is unmeasurable today. The unmodified migration grants it neither SELECT nor INSERT, both required by closure voting. This is a projected blocker for any restricted runtime switch and does not block the observed owner runtime. A restricted-runtime switch also needs actor-scoped report reads and a separate RLS rehearsal. [Closure and report handlers](../../backend/internal/platform/agreement_execution.go) · [Local restricted-role rehearsal](docker-postgres-verification.md)

## Supabase Auth and Storage

| Surface | Verified | Open for H2 |
|---|---|---|
| Auth configuration | Both configured publishable keys returned HTTPS 200 on `GET /auth/v1/health`. `GET /auth/v1/settings` returned 200 with email enabled, signup enabled and email autoconfirm disabled. The public JWKS endpoint returned 200 with one compatible ES256 P-256 signing key. Backend source requires issuer `<project origin>/auth/v1`, audience `authenticated`, approved signature algorithm and expiration, and a UUID subject. The frontend initializes Supabase with the publishable key and sends user access tokens to Go as bearers. | Validate actual issued claims, session refresh and logout, exact callback allowlist where used, and membership/role checks using controlled synthetic identities. No actual user token was requested. |
| Storage metadata and RLS | Privileged `GET /storage/v1/bucket/<configured bucket>` returned 200. SQL metadata corroborated the expected `promiseledger-private` bucket with `public=false` and no bucket-specific size or MIME override. `storage.buckets` and `storage.objects` had RLS enabled and no policies. Browser roles had table-level CRUD grants with RLS in force and no matching policy. `service_role` bypasses RLS. | Exercise authorized access through Go and direct browser-key denial. No object listing, object read, upload, delete or signed URL issuance was performed. |
| Storage adapter | The Go adapter uses a server-only key. Upload and signed-download paths use `apikey` for the configured modern key. Download requires membership and the expected agreement namespace, validates the signed origin/path, and limits the link to 60 seconds. Application uploads enforce a 10 MiB cap and MIME/content validation. | Verify those controls with a synthetic object. The compensation delete path still adds the modern key as a bearer value. Supabase documents `apikey` for this key type. Review and verify cleanup under H2. A live deletion failure was not established in H1. |

[Go JWT verifier](../../backend/internal/auth/jwt.go) · [Frontend Supabase client](../../frontend/src/lib/supabase-browser-client.ts) · [Storage adapter](../../backend/internal/storage/supabase.go) · [Supabase API key headers](https://supabase.com/docs/guides/getting-started/api-keys)

## Blockers before Stage H2

1. Prove recovery. The Supabase Dashboard redirected to sign-in, and the available data-plane credentials do not establish plan, backup, PITR, retention or a restorable checkpoint. No backup or restore was performed. An authorized project owner must verify a usable restore point and isolated restore rehearsal. If managed recovery is unavailable, approve an encrypted logical dump of the required public schema, data and ledger using a separately approved Session Pooler connection. Rehearse restoration into an isolated PG17 database and compare counts, schema and checksums. Check prerequisite roles and schema dependencies. Account and object recovery require separate coverage. [Supabase backup scope and restore](https://supabase.com/docs/guides/platform/backups)
2. Approve the scoped grant correction and migration bundle. Neither `0002` alone nor the current all-file migration command is suitable for the observed target. Obtain and verify separate migration connection settings and agree on the TLS posture before performing any operation with that connection.
3. Obtain explicit H2 authorization for the migration, synthetic account setup, browser workflow and Storage write checks. Keep Phase 4B and all AI execution out of the hosted test.

## Proposed Stage H2 execution plan — pending authorization

### Apply only the Phase 3 migration

1. Prepare a reviewed Phase 3-only snapshot outside the active Phase 4B worktree. Confirm its migration input is the original `0002_phase3_closure_votes.sql` with the exact SHA-256 above. `0001` is verification-only. Exclude `0003` and keep every AI flag disabled. Have the project owner confirm the Dashboard project and the Session Pooler host, port, database, login and approved TLS settings. Supply credentials through the approved process secret mechanism. Compare target fields and project reference before opening the connection.
2. In a maintenance window after the restore checkpoint is proven, stop or pause app writes under the approved operational procedure. Run the existing preflight inside a read-only transaction. Require the one-row Foundation ledger with its exact checksum, no Phase 3 artifacts, unchanged roles/default ACLs, verified target and a quiet lock/transaction snapshot. Capture scoped aggregate row counts privately before DDL.
3. Rehearse and obtain review of a single SQL bundle on disposable PG17 with the observed default table grants. The bundle acquires the same advisory lock key as the Go runner, asserts the exact preconditions, includes only the reviewed `0002` SQL, revokes direct inherited grants before commit, and writes the original migration checksum to the existing ledger. Use a reviewed Phase 3 snapshot as the working directory. Run `psql -X -w -v ON_ERROR_STOP=1 --single-transaction -f $reviewedH2SqlPath` only after approval. The PostgreSQL 18.1 client is installed on this host. The proposed transaction body is below.

```sql
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
SELECT pg_advisory_xact_lock(22601858518828370);

DO $$
BEGIN
  IF current_database() <> 'postgres' OR current_user <> 'postgres'
     OR session_user <> 'postgres'
     OR (SELECT count(*) FROM public.schema_migrations) <> 1
     OR NOT EXISTS (
       SELECT 1 FROM public.schema_migrations
       WHERE version = '0001_foundation'
         AND checksum = '96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901'
     )
     OR to_regclass('public.closure_votes') IS NOT NULL
     OR to_regclass('public.evidence_obligation_idx') IS NOT NULL
     OR EXISTS (
       SELECT 1 FROM information_schema.columns
       WHERE table_schema = 'public' AND table_name = 'evidence' AND column_name = 'obligation_id'
     )
  THEN
    RAISE EXCEPTION 'Stage H2 Phase 2 baseline mismatch';
  END IF;
END $$;

\i backend/internal/database/migrations/0002_phase3_closure_votes.sql

REVOKE ALL PRIVILEGES ON TABLE public.closure_votes FROM PUBLIC, anon, authenticated, service_role;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_roles r
    CROSS JOIN unnest(ARRAY[
      'SELECT','INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER','MAINTAIN'
    ]) AS p(privilege)
    WHERE r.rolname IN ('anon','authenticated','service_role')
      AND has_table_privilege(r.oid, 'public.closure_votes'::regclass, p.privilege)
  ) OR EXISTS (
    SELECT 1 FROM pg_roles r
    WHERE r.rolname IN ('anon','authenticated','service_role')
      AND has_any_column_privilege(r.oid, 'public.closure_votes'::regclass,
                                  'SELECT,INSERT,UPDATE,REFERENCES')
  ) OR NOT has_table_privilege(current_user, 'public.closure_votes'::regclass, 'SELECT')
    OR NOT has_table_privilege(current_user, 'public.closure_votes'::regclass, 'INSERT')
  THEN
    RAISE EXCEPTION 'Stage H2 closure_votes privilege postcondition failed';
  END IF;
END $$;

INSERT INTO public.schema_migrations(version, checksum)
VALUES ('0002_phase3_closure_votes', 'a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11');
```

4. Reopen a read-only connection after commit. Verify exactly `0001` and `0002` with unchanged checksums, the closure PK and two validated composite FKs, forced RLS, member policy, enabled immutability trigger, closure index, nullable evidence obligation column and its validated agreement-scoped FK and partial index. Check the runtime has SELECT and INSERT on closure votes, and that unexpected table/column grants are absent. Verify the pre-migration aggregates match and the new closure table is empty. A mismatch pauses acceptance. [Preflight and postcheck SQL](../../scripts/hosted-migration-checks.sql)

### Verify the synthetic browser workflow and private Storage

1. Use separate browser profiles for controlled synthetic Client, Provider and outsider identities. With H2 authorization, create project-scoped preconfirmed test accounts or reuse confirmed test identities with no shared real data, following ADR-19. Verify sign-in, actual issuer/audience/signature and protected `/me`, refresh, logout and authorization denial with missing/expired sessions. Keep raw tokens and account credentials out of captures. Preconfirmed sign-in leaves inbox delivery deferred.
2. Create a uniquely labelled synthetic agreement in manual mode. Select the agreement-specific role, invite the opposite party, exercise wrong-email and replay outcomes, redeem with the intended party, and confirm two memberships. Propose a version, reject stale/hash-mismatched approval, and verify the two exact approvals activate the immutable version once and create obligations. Reconcile same-key retries with independent scoped counts.
3. Submit evidence-backed work, request revision, resubmit and accept. Report payment in integer minor units, confirm and dispute separate reports, then approve and confirm a linked correction. Verify immutability, totals and replay behavior. Exercise a pending obligation amendment that preserves completed work and keeps the original version active until bilateral approval. Exercise blocked early closure, two version-bound closure votes, and post-closure restrictions. Refresh and reconcile activity and printable report totals without disclosing storage paths, credentials or operational metadata.
4. Upload one allowed synthetic file through the provider path, verify metadata and content digest, and download as each member. Check unauthenticated, unrelated-user, wrong-party and cross-agreement denials using synthetic identifiers. Verify direct Storage access fails from the public and user clients. Independently open the signed link before expiry and verify denial after 60 seconds on an uncached request. Record statuses and elapsed time without the signed link. Verify bounded invalid-type and size checks and review cleanup of failed staged uploads.
5. Track H2-created IDs privately. Revoke unused pending invitations, sign out and retire disposable authentication access as authorized. Remove only explicitly approved, unreferenced H2 uploads or drafts after checking references. Preserve approved versions, referenced objects, payments, closure and audit records. Archive or retain the closed synthetic agreement under the agreed retention policy. Never remove existing fixtures. Review the sanitized run and obtain a separate acceptance decision.

### Rollback and recovery

The failed transaction path rolls back schema changes, revocations and ledger insert together. On a timeout, connection failure or ambiguous commit, stop writers and inspect schema, ACLs and ledger read-only before any retry. After a confirmed commit, prefer a reviewed forward fix for an isolated defect. Invoke the approved recovery point only on the operator's decision after evaluating intervening writes and verifying DB, Auth and Storage recovery scope. Reconcile ledger, counts, authorization and object references and repeat the affected acceptance checks before reopening writes. A logical database dump cannot restore Storage object bytes.

## Verification record and evidence

- Git/PowerShell inventory and history, Foundation docs, source and existing phase evidence reviewed. HEAD was `85380e6` on `feature/phase-1-foundation` with unrelated active edits. No implementation file, migration, environment file or Git ref was changed by H1.
- `Get-FileHash -Algorithm SHA256` checked Foundation, Phase 3 and the preflight script. A temporary Python/libpq harness ran the 15 existing preflight SELECTs in a guarded read-only transaction, then scoped catalog and HTTPS GET checks. The first attempt had sandbox DNS failure. The initial supplemental effective-grant query hit SQLSTATE 42803 and was corrected and rerun. The subsequent full probe exited 0. Catalog output was compared against named objects in the local Foundation SQL.
- Go 1.25.0 built a temporary pgx-only probe with network dependency resolution disabled. The offline settings check passed. The sandboxed Ping failed, and the approved network retry passed Ping and warmed statement reads in separate read-only transactions. Dashboard access stopped at sign-in. Checks did not acquire a migration lock, execute a migration, alter data or privileges, sign a URL, modify Storage or users, contact any AI provider, deploy or start H2.
- `node scripts/check-secrets.mjs` and `git diff --check` passed. A separate check covered both untracked evidence files for whitespace, relative links and anchors, migration checksums, and accidental copies of configured credential values. Application regression suites and browser acceptance were not run in H1.
- Focused security-audit guidance was applied to source boundaries only. Stage H1 infrastructure diagnostics ran separately under the user's authorization. Ponytail guided reuse of the SQL preflight and existing evidence. No subagents. Exact model ID and reasoning effort were unavailable.

**Recommendation:** Keep H2 on hold until recovery is demonstrated, the separately approved Phase 3-only bundle is rehearsed, the exact migration connection and TLS posture are accepted, and the developer grants H2 authorization. [Consolidated verification backlog](../final-verification-backlog.md)

## Stage H2A recovery and rehearsal — 2026-12-10

This section preserves the earlier developer-authorized recovery rehearsal and follow-up. Hosted PostgreSQL was read only. See the [current closure assessment](h2a-closure-verification.md) for the verified client TLS path, hosted catalog rerun and remaining operator gates.

### Recovery scope and local restoration

- Managed backup availability remained unverifiable because the Supabase Dashboard requires sign-in. The explicitly authorized alternative was used. PostgreSQL 18.1 `pg_dump` connected through the configured Session Pooler after rechecking the project reference, `postgres` database, `postgres` role, version 17.12, matching Foundation checksum, one-row ledger and absence of the closure table. It produced a consistent custom-format `public` schema dump with data and ledger. The 109,640-byte archive was encrypted with AES-256-GCM. The 109,674-byte ciphertext has SHA-256 `dfc16dff3e20b18b71fda1b8b1c3857264918f0eefb3d3b704970548e892860c`. The ciphertext is stored outside the Git repository. The separate key was protected using Windows DPAPI CurrentUser, its roundtrip verified, and the raw key file removed. Its protected blob is in a Git-ignored local directory. Paths and key material are omitted from this evidence. Recovery depends on the current Windows user profile, so the operator must arrange separately approved key escrow before treating this as an off-host recovery point.
- Decryption in process memory and `pg_restore --no-owner --no-acl --exit-on-error` succeeded into a new isolated PostgreSQL 17.12 database in the existing test container. The new empty database's default `public` schema had to be removed locally before restoration because the archive creates it. Restored checks matched the hosted snapshot: 17 public tables including the ledger, the exact Foundation checksum, 3 agreements, 4 versions, 2 obligations, 20 audit events, 17 RLS policies, seven enabled user triggers and nine application functions. All public indexes were valid and ready, constraints validated, and representative version/agreement and obligation/agreement joins had no orphan. No managed Auth or Storage schema was exported. The migrations use core `gen_random_uuid()` and public functions, with no direct `auth.*` or `storage.*` SQL dependency. Foundation profiles remain projections of Auth subjects, so this dump cannot recreate Auth identities. The dump also cannot recover Storage object bytes, project settings, custom-role passwords, or managed schemas. `--no-acl` means hosted grants/default ACLs were deliberately simulated for the rehearsal, not restored from backup.
- The first dump attempt accidentally wrote a transient plaintext custom archive into the repository root because `pg_dump --file=-` denotes a file. It was removed immediately before the successful standard-output dump. A later attempt failed at a temporary destination before encryption storage; it left no retained backup. The final encrypted archive was verified by authenticated AES-GCM decryption and restoration. Do not treat the archive as a complete managed-platform recovery point. The local restore is a faithful application-schema and sampled-data rehearsal within the stated exclusions.

### Phase 3-only bundle and privilege rehearsal

- The reviewed [Phase 3 bundle](../../scripts/phase3-hosted-bundle.sql) includes the original `0002_phase3_closure_votes.sql` as an input file, then revokes inherited closure-table privileges from PUBLIC, `anon`, `authenticated` and `service_role` before inserting the original `0002` checksum and committing. It uses the same advisory-lock identifier as the Go migration runner, verifies the Foundation checksum and Phase 2 preconditions, and checks owner privileges and browser table/column grants. `0001` is verified only. `0003` is excluded. The bundle is a documented alternate execution mechanism for this synthetic project and other Supabase environments with the same defaults. A durable forward migration remains necessary before switching to a restricted runtime because `promiseledger_app` still lacks closure SELECT and INSERT. Do not invoke the all-file Go runner on hosted Supabase.
- The restored PG17 baseline was seeded with synthetic `anon`, `authenticated` and `service_role` roles and equivalent creator default table grants observed on hosted. An injected division-by-zero immediately before commit caused complete rollback: the ledger stayed at one row and the closure table stayed absent. The unmodified `0002` file checksum remained `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11`. The bundle then applied once. Local checks found exactly Foundation and Phase 3 ledger entries, forced closure RLS, the member policy, enabled immutable trigger, three validated closure constraints, both intended indexes, nullable evidence obligation column and validated FK. Browser roles had zero effective table and column grants on closure votes. The owner retained SELECT/INSERT. All sampled application counts were unchanged. Re-execution failed the precondition with two ledger rows, leaving the committed state intact. This local simulation does not establish hosted post-migration grant behavior.
- The [target check](../../scripts/phase3-hosted-target-check.ps1) requires explicit `MIGRATION_DATABASE_URL`, all four `MIGRATION_EXPECTED_HOST/PORT/DATABASE/USER` values and `SUPABASE_URL`. It compares the pooler host, port 5432, database, full URL login and project reference before any H2B use. The bundle separately verifies its database and session role. Existing owner credentials can be placed in `MIGRATION_DATABASE_URL` through the approved secret channel without creating another account for the synthetic MVP. The environment files were not edited. The Go runner's target guard remains unchanged and must not be used with the live Phase 4B migration directory. The operator must independently verify the dashboard project and the exact host before execution.
- A synthetic target-check invocation passed, and a mismatched expected database was rejected. The target checker was not supplied live migration credentials in H2A. `go test ./internal/storage`, `node scripts/check-secrets.mjs` and `git diff --check` passed. Hosted post-migration tests and browser acceptance were not run.
- On 2026-12-12 the DPAPI-protected key was decrypted in process memory and authenticated AES-GCM decryption of the retained ciphertext passed again. Its SHA-256, archive header and original 109,640-byte length matched. The encrypted archive and protected key remain in separate locations. This recheck confirms local recoverability under the current Windows user profile.
- The existing runtime PostgreSQL credential was reused only in a temporary process environment under the explicit `MIGRATION_DATABASE_URL` name, with the four exact expected fields derived in memory. The separate target checker passed. No migration connection setting was written to `.env`. The first invocation was blocked by Windows script execution policy; the retry used a process-scoped PowerShell execution-policy override. This validates the configured URL's target fields, not a hosted migration attempt.

### TLS, Storage and remaining H2B gates

- Client-to-pooler TLS 1.3 encryption was observed in H1. A libpq `verify-full` retry in H2A failed at certificate-chain verification because the Supabase CA is absent from this client trust configuration. Hostname validation could not complete. Supabase documents downloading the project database CA from Dashboard Database Settings and configuring `sslrootcert` for `verify-full`. The Dashboard's SSL enforcement setting still requires project-owner inspection. H1's `pg_stat_ssl=false` is the pooler-to-database observation. ADR-18 permits the synthetic MVP's encryption-only client connection, while the residual unverified server identity and upstream encryption need an explicit H2B decision. [Supabase SSL guidance](https://supabase.com/docs/guides/platform/ssl-enforcement)
- The configured modern `sb_secret_` key belongs on the `apikey` header. The local Storage compensation-delete adapter had also sent it as a bearer value. [Storage adapter](../../backend/internal/storage/supabase.go) now omits that bearer header for modern keys and retains the legacy bearer path. A deterministic local HTTP fixture checked both header forms and sanitized failure handling. `go test ./internal/storage` passed. No hosted deletion was attempted. [Supabase API key guidance](https://supabase.com/docs/guides/getting-started/api-keys)
- The hosted owner runtime remains LOGIN/BYPASSRLS under ADR-18. Go membership and party-role enforcement is the active boundary. A restricted runtime needs a reviewed forward grant migration and RLS rehearsal. Production also requires a restricted non-owner login, verified TLS and the broader security/privacy gates.

### H2B authorization and exact execution sequence

The developer must separately authorize a hosted Phase 3 schema and grant change, synthetic account and browser operations, and Storage uploads/deletes. Before that request, retain the encryption key outside the evidence pack with an operator recovery procedure; confirm Dashboard project, backup availability or accepted local recovery scope, SSL enforcement and the migration connection's CA posture; and run the target checker against explicitly configured variables. In a quiet window, re-run the existing hosted preflight in a read-only transaction, require the Foundation checksum and absent Phase 3 artifacts, and confirm scoped counts. After authorization, run only the reviewed SQL bundle through a session-capable pooler connection with `psql -X -w -v ON_ERROR_STOP=1`, passing expected database and user as psql variables. Stop on any precondition failure. Then inspect the two-row ledger, exact checksums, Phase 3 schema, ACLs and count preservation read-only. An ambiguous commit requires a fresh read-only ledger/schema inspection before retry. A committed error requires an approved forward fix or recovery from the verified backup, accounting for intervening writes and separate Auth/Storage recovery. Synthetic browser and private Storage acceptance follow only under their separate authorization.
