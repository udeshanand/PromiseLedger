# Phase 4B acceptance and H2A closure verification

**H2A ACCEPTED FOR SYNTHETIC HACKATHON MVP — WITH EXPLICIT RECOVERY AND SSL LIMITATIONS** · Developer decision, 2026-12-12.

The developer accepted the original verified encrypted application backup for the current synthetic data. Original-profile recovery passed all 18 prior restoration assertions. Independent recovery is deferred and a second custodian is unnecessary for this scope. Managed backups and PITR are unavailable. The developer accepted temporarily disabled SSL enforcement, the observed pooler-to-database `ssl=false` and the existing owner runtime. Hosted migrations require client-to-pooler `verify-full`. SSL enforcement and persistent runtime TLS verification remain public deployment gates. The historical assessment below describes the earlier checkpoint. [Current cutover evidence](../hosted-integration/hosted-supabase-migration-and-e2e.md)

**2026-12-12 · H2A PARTIALLY COMPLETE — OPERATOR ACTION REQUIRED**

The starting branch was `feature/phase-1-foundation` at `85380e6` with pending Phase 2–4B implementation, evidence and the Phase 3-only bundle. This assessment preserved those changes. It used Foundation v1.2, ADR-18, earlier H1/H2A evidence and the existing approved preflight. Ponytail guided reuse of the preflight and connection path. Security-audit guidance was applied to the focused source review. Authorized read-only hosted checks ran separately. The exact model variant and reasoning effort were unavailable.

## Operator follow-up and current results

The developer manually confirmed the Dashboard Project Reference ID and Session Pooler parameters match the configured backend. The port is 5432 and the database is `postgres`. The persistent backend URL includes `sslmode=require`, a client option absent from the Dashboard connection parameters. Managed backups and PITR are unavailable. SSL enforcement is disabled. The developer changed no settings. These are operator observations. No automated Dashboard login or inspection occurred. The developer did not independently supply a CA fingerprint.

| Check | Latest evidence |
|---|---|
| Client certificate and hostname | The official CA file rehashed to `700723581420dd1ac98fd7e9ac529f0ef210eadcaf87fc868a3ad7d114c2f3b7`. The earlier verified root DER fingerprint is `807025ad50d4ed219d2c9c7d299c004f824eb00cf7f65afef607d07b72e6cafa`. psql and the actual Go pgx path passed `verify-full` as recorded below. The fresh approved hosted preflight used the same verified hostname and CA. |
| Supavisor backend TLS | The last observed `pg_stat_ssl.ssl=false` is consistent with the developer's confirmed disabled enforcement. The upstream TLS requirement remains a pre-deployment limitation. The developer may explicitly accept it for this synthetic MVP or authorize a separate change and retest. |
| Original recovery | The original implementation was recovered from locally available 2026-12-10 execution records after a search of scripts, evidence and private working files yielded only documentation and the previous reconstruction. The earlier failed reconstruction omitted the original associated data. The exact reader verified the ciphertext hash and AES-GCM tag, listed the authenticated custom archive, and restored with 18 read-only assertions on Docker PostgreSQL 17.12. The container used no network, ports or persistent volume and was removed. |
| Independent recovery | Pending the developer-controlled offline identity. No additional key material was created or exported. A second custodian is optional. With the recovered reader and successful original restore, the authorized fresh dump was unnecessary. |
| Hosted preflight | `pwsh -NoProfile -ExecutionPolicy Bypass -File private/h2a-tls.ps1 -RunPreflight` reran the exact target checker, approved SQL and supplemental SELECTs in one bounded read-only transaction that rolled back. The sole `0001_foundation` checksum matched. `0002`, `0003` and their checked artifacts were absent. The 17 tables, 17 policies, seven triggers, 49 valid/ready indexes and 148 validated constraints matched the scoped Phase 2 baseline. Effective application/browser roles and default grants, six aggregate checkpoints and quiet snapshot matched. The Phase 3-only bundle SHA-256 stayed `8badd2db1229bd9ff943002a5703be5972a7f754d1fff8fb2f8de3c9785d187a`. Backup independence is the outstanding preflight requirement. |

The original-format reader uses a six-byte `PLH2A1` header, 12-byte nonce, 109,640-byte AES-256-GCM ciphertext and 16-byte trailing tag. Associated data is the ASCII string `PromiseLedger public application schema H2A`. The key is 32 bytes, protected by Windows DPAPI `CurrentUser` with null optional entropy. The preserved archive SHA-256 is `dfc16dff3e20b18b71fda1b8b1c3857264918f0eefb3d3b704970548e892860c`. The restore command was `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/h2a-recovery.ps1 -Archive <private-archive-path> -DpapiBlob <private-blob-path>`. The first attempt authenticated the archive and stopped during Docker initialization due to PowerShell's child-task output entering the byte stream. After suppressing task return values, `pg_restore --list`, `pg_restore --no-owner --no-acl --clean --if-exists --exit-on-error --single-transaction` and all 18 snapshot checks passed. The recovered data and key stayed out of files in the repository and command output.

Independent recovery requires the developer to create or select an `age` identity retained on encrypted offline storage, wrap the existing key using only the public recipient on the source profile, and restore on a different user profile or machine. Return only the sanitized result and hashes described in the runbook. The scoped backup excludes Supabase Auth identities, Storage object bytes, managed settings and custom-role passwords. Repeat the quiet-window preflight after the independent drill. Keep H2B on hold until that gate closes and any synthetic-MVP enforcement exception is accepted. H2B execution requires separate authorization. [Operator runbook](operator-backup-recovery.md) · [TLS deployment preparation](../../docs/deployment.md#verified-tls-for-postgresql-clients)

Changed in this follow-up were this record, `hosted-migration-readiness.md`, `operator-backup-recovery.md`, the consolidated backlog, risk and decision logs, `model-usage-log.md`, `docs/10-deployment.md` and `scripts/h2a-recovery.ps1`. No application feature, hosted data or configuration, migration SQL, bundle, persistent environment file, or original recovery artifact changed.

The final recovery helper passed its original-profile restore rerun. `age` was not present in the checked tool inventory, and no owner-held recipient or equivalent was provided in this run. Wrapping and independent restoration therefore remain unverified. `node scripts/check-secrets.mjs` and `git diff --check` exited 0. Changed-file whitespace and configured-secret checks passed, the new evidence links resolved, and PowerShell syntax validated.

## Phase 4B developer acceptance

**PHASE 4B ACCEPTED FOR LOCAL HACKATHON MVP — WITH EXPLICIT LIMITATIONS**

On 2026-12-12 the developer accepted the original private-input Phase 4B for the isolated synthetic local environment under ADR-21. The acceptance uses these previously recorded remediation results.

| Check | Recorded result |
|---|---|
| Dependencies | Go 1.26.12 reported zero vulnerabilities on Windows and Linux. npm audit reported zero vulnerabilities. |
| Backend | 164 named passing test events across three PostgreSQL harness invocations, zero failures and seven skip events. The two separately targeted migration cases passed. |
| Frontend | 16 tests passed, with zero failures or skips. |
| Authenticated browser | Desktop and mobile scenarios passed with synthetic participants and isolated Auth and Storage fixtures. |
| Live Ollama | The first brief returned an empty draft and failed. The unchanged retry passed. The initial failure and model-quality limit remain recorded. |
| Hosted acceptance | Hosted Phase 4B database and Supabase Storage acceptance remain pending. Hosted Phase 3 acceptance and Phase 4C have separate gates. |

[Remediation commands and results, including the first Ollama failure](../phase-4/phase-4b-security-remediation.md) · [Phase 4B scope](../../docs/ai-governance.md#private-source-import)

## H2A blocker inventory

This inventory and the verification details below preserve the earlier checkpoint before the operator follow-up above.

| Gate | Owner | Result |
|---|---|---|
| Dashboard target and managed recovery | Project owner | **Open.** The configured development target matches internally. The Dashboard organization, project, plan, backups, usable restore points and PITR still require owner inspection. |
| Dashboard SSL enforcement and pooler-to-database TLS | Project owner, then engineering | **Open.** Both authenticated clients observed backend `ssl=false`. Confirm the Dashboard setting and recheck the backend TLS leg. A Dashboard change needs separate authorization. |
| Client-to-pooler `verify-full` | Engineering | **Passed for the tested invocation.** libpq and the application's Go pgx path verified the configured hostname with the official Supabase CA. The persistent configuration still specifies ADR-18's `require`. |
| Independent AES-256-GCM key recovery | Developer and recovery custodian, then engineering | **Open.** Ciphertext hash matched and the DPAPI blob is present. No approved independent key source was available. The prior original-profile restore remains historical evidence. A fresh check using inferred envelope framing failed authentication. |
| Hosted read-only preflight | Engineering | **Catalog rerun passed.** Recovery readiness, Dashboard attestation and the provider-internal TLS leg remain open. Repeat the preflight in the approved quiet window once the outstanding gates are resolved. |

## Supabase Dashboard operator steps

1. Sign in to the [Supabase Dashboard](https://supabase.com/dashboard/projects) with the authorized project-owner account. Select the correct organization, open the synthetic PromiseLedger development project, and go to **Project Settings → General → Project Settings → Reference ID**. Compare it privately with the subdomain of the backend `SUPABASE_URL`, the frontend project origin and the suffix of the configured pooler login. Return whether the organization, project and reference matched. [Supabase project reference](https://supabase.com/docs/guides/graphql)
2. Open **Database → Backups**. Confirm the plan in the project or organization billing view. In the daily backups list or managed restore view, record the backup type, newest usable managed restore timestamp in UTC and displayed retention. In **Point in Time**, record active, inactive, unavailable or inaccessible. If active, record the earliest and latest selectable times in UTC. Report an empty list, lack of entitlement or insufficient access explicitly. Inspect only. [Supabase backups, restoration and PITR](https://supabase.com/docs/guides/platform/backups) · [Restore-to-new-project eligibility](https://supabase.com/docs/guides/platform/clone-project)
3. Open **Database → Settings → SSL Configuration**. Record **Enforce SSL on incoming connections** as on or off. If using the Dashboard CA source, select **Download Certificate** for the server root certificate, save it outside Git, and report its source and SHA-256. If enforcement is off, return that result for a separately authorized decision. If enforcement is on while the backend still reports `ssl=false`, confirm the target and ask Supabase to reconcile the discrepancy. [Supabase SSL enforcement](https://supabase.com/docs/guides/platform/ssl-enforcement) · [Supabase pooler TLS behavior](https://supabase.com/kb/troubleshooting/pg_stat_ssl-shows-ssl-false-when-connecting-via-the-connection-pooler-59edc3)
4. Open **Connect → Session pooler → View parameters**. Privately compare host, port, database and username. The configured endpoint is `aws-0-ap-south-1.pooler.supabase.com:5432`, database `postgres` and login `postgres.<project-ref>`. Return the connection type and match result. Keep raw project references, passwords, tokens, complete URIs, unredacted screenshots and recovery material out of chat and evidence. [Supabase Connect panel and psql](https://supabase.com/docs/guides/database/psql) · [View parameters guidance](https://supabase.com/docs/guides/database/pgadmin)

The earlier H1/H2A Dashboard inspection stopped at sign-in. There is no authenticated Dashboard evidence for this assessment. Provider documentation establishes the locations and supported options. Plan, actual restore points, toggle state and the displayed Connect values require the operator's attestation.

## TLS diagnostics and verification

- The configured shared Supavisor Session Pooler endpoint is `aws-0-ap-south-1.pooler.supabase.com:5432`. The expected certificate hostname is the same DNS name. Its verified leaf SAN matched through `*.pooler.supabase.com`. The observed three-certificate chain was leaf → **Supabase Intermediate 2021 CA** → self-signed **Supabase Root 2021 CA**. Root certificate DER SHA-256 was `807025ad50d4ed219d2c9c7d299c004f824eb00cf7f65afef607d07b72e6cafa`.
- Supabase publishes a CA it supports for the shared pooler. The PEM was downloaded over HTTPS directly from the link in official docs and had file SHA-256 `700723581420dd1ac98fd7e9ac529f0ef210eadcaf87fc868a3ad7d114c2f3b7`. An explicit process-scoped CA path supplied trust. No trust store or persistent environment change was needed. [Supabase CA reference](https://supabase.com/docs/guides/integrations/build-a-supabase-oauth-integration/database-token-access-for-trusted-partners#step-4-connect) · [Official public CA download](https://supabase-downloads.s3-ap-southeast-1.amazonaws.com/prod/ssl/prod-ca-2021.crt)
- Go's default Windows platform trust rejected the chain as an unknown authority. The PostgreSQL 18.1 libpq `sslrootcert=system` control also rejected it at chain verification. The default libpq per-user CA path on Windows is `%APPDATA%\postgresql\root.crt`. Supply the trusted provider file explicitly with `PGSSLROOTCERT` or `sslrootcert` and keep `sslmode=verify-full`. pgx v5.13.0 parses these settings in `database.NewPool`, loads the PEM into an explicit trust pool and configures the expected TLS hostname. [PostgreSQL 18 libpq trust](https://www.postgresql.org/docs/18/libpq-ssl.html) · [Actual application pool](../../backend/internal/database/connection_and_migrations.go)
- **PostgreSQL 18.1 libpq.** Authenticated TLS 1.3 with `TLS_AES_256_GCM_SHA384`. The read-only query verified the database and session roles and rolled back. A credential-free control used `h2a-wrong-host.invalid` as the expected name and sent TCP to the same listener. libpq rejected the hostname.
- **Go 1.26.12 / pgx v5.13.0.** The credential-free PostgreSQL TLS handshake verified the explicit CA and correct name under TLS 1.3 and rejected a wrong name in a live handshake and against the verified leaf. The actual `database.NewPool` and Ping passed, the acquired socket carried a verified chain, and the read-only query verified the database and session roles and rolled back. The first app-pool invocation rejected the harness configuration. The successful retry cleared ambient `PG*` settings and explicitly set `sslcertmode=disable` for the password-authenticated test. This option controls client-certificate presentation. Server certificate and hostname verification stayed enabled.
- **Pooler to PostgreSQL.** Both checked sessions returned `pg_stat_ssl.ssl=false` for the backend, consistent with H1. Supavisor terminates the client TLS connection and opens a separate upstream connection. Supabase documents that the upstream can fall back to plaintext without enforcement, and that enforcement governs both legs for the shared pooler. The client passed strict TLS, while the PostgreSQL view shows that the observed backend leg lacked TLS. The Dashboard setting and any other internal network controls were unverified. [Supabase explanation of the two connections](https://supabase.com/kb/troubleshooting/pg_stat_ssl-shows-ssl-false-when-connecting-via-the-connection-pooler-59edc3) · [SSL enforcement](https://supabase.com/docs/guides/platform/ssl-enforcement)

## Backup verification and independent recovery

The retained `PLH2A1` ciphertext is 109,674 bytes and matched its recorded SHA-256 `dfc16dff3e20b18b71fda1b8b1c3857264918f0eefb3d3b704970548e892860c`. The Git-ignored DPAPI CurrentUser blob was present and unwrapped in memory to 32 bytes. Prior H2A evidence recorded authenticated decryption to a 109,640-byte PostgreSQL custom archive and a restore on isolated PostgreSQL 17.12. A fresh reconstruction of the reader failed to authenticate the archive using the candidate nonce/tag/payload layouts and associated data tested. The exact ciphertext hash still matches. This failed attempt leaves the compatibility check unresolved. Recover the original reader or confirm its exact offsets and associated data before wrapping recovery material. No new restore was attempted, and no independent key source was available to test. [Original encrypted backup and isolated restore](hosted-migration-readiness.md#recovery-scope-and-local-restoration)

Proposed procedure, pending explicit developer approval for any creation or export of recovery material.

1. Preserve the existing encrypted archive and DPAPI blob in their separate locations. Assign an offline recovery custodian with access to the archive from a different machine or Windows profile. Use the original reader to confirm a successful authentication on the source profile and retain the non-secret reader version and envelope specification for the drill.
2. If approved, use an operator-controlled offline `age` recipient. Verify the recipient public key with the custodian. The source-profile process unwraps the existing 32-byte key in memory and writes it directly to binary child-process stdin of `age -r <approved-public-recipient> -o <new-offline-wrapped-key-path>`. Write only the wrapped key to a new file outside Git. Keep the private recovery identity and its unlock method securely offline and separate from the wrapped key and ciphertext. Limit access to the custodian and record custody, digest and recovery instructions without keys or private paths. Keep the AES key away from the clipboard, terminal, command arguments, environment and plaintext files. Clear key buffers and dispose cryptographic objects after use.
3. On an offline machine or separate profile without the original DPAPI blob, pipe `age -d -i <offline-identity> <offline-wrapped-key>` into the decoder via binary stdin. Require the original SHA-256, authenticated GCM tag, `PGDMP` magic and 109,640-byte plaintext length. Send authenticated archive bytes directly via binary stdin to `pg_restore --list` and `pg_restore --no-owner --no-acl --exit-on-error --dbname=<disposable-local-pg17>`. Prepare a fresh isolated PG17 database for the archive's `public` schema and prerequisite fixture roles. Keep the database isolated from hosted services.
4. Check the restored public schema, one-row Foundation ledger and checksum, aggregate record counts, indexes/constraints, RLS policies and representative agreement/version/obligation links against the earlier restore. Record matching results, tool versions, exit codes, the ciphertext digest and proof that the original DPAPI profile and blob were unavailable to the drill. Keep record contents and detailed diagnostics private.

This backup covers the scoped `public` application schema, data and migration ledger. Supabase Auth accounts, Storage object bytes, managed settings and custom-role passwords are excluded. The restore used `--no-acl` and the prior rehearsal simulated hosted grants separately. Complete Supabase recovery needs separate procedures for those services and configuration.

## Read-only hosted preflight and bundle review

The approved target checker matched the configured Session Pooler host, port, database and login suffix to the configured Supabase project origin. The Dashboard's independent comparison is pending. The approved `scripts/hosted-migration-checks.sql` and supplemental catalog SELECTs ran inside a bounded repeatable-read, read-only transaction that rolled back.

| Check | Result |
|---|---|
| Migration ledger | One row, `0001_foundation`, with SHA-256 `96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901`, matching the local file. |
| Pending migrations | Neither `0002` nor `0003` was present in the ledger. Closure table, evidence obligation index/column, Phase 4B tables and Phase 4B document columns, policy and constraint were absent. |
| Catalog drift | The 17 public table names including the ledger, 17 policy names and seven enabled user trigger names matched Foundation. All 49 indexes were valid and ready with all explicitly named Foundation indexes present. All 148 constraints were validated. Table owner and RLS flags matched H1. Full definition equivalence was outside the scoped check. |
| Roles and grants | The `postgres` owner is LOGIN and BYPASSRLS without superuser. `promiseledger_app` remains NOLOGIN and NOBYPASSRLS. The owner has a direct membership without inheriting the role's privileges (`pg_has_role(..., 'USAGE') = false`), consistent with H1's effective inheritance result. An initial supplemental check conflated membership with inheritance and was corrected. `anon` and `authenticated` retain no effective public-table or column grants. The `postgres` public default ACL still includes MAINTAIN, REFERENCES, TRIGGER and TRUNCATE for these roles and `service_role`. |
| Activity and aggregates | Six sampled aggregate counts matched H1. The last transaction/lock snapshot was quiet. Application record contents were excluded from the evidence. |
| Backup readiness | Ciphertext digest matched. Independent decryption and restore remain blocked. |

Bundle SHA-256 at the start and end of this assessment was `8badd2db1229bd9ff943002a5703be5972a7f754d1fff8fb2f8de3c9785d187a`. The prior rehearsal recorded the included migration's SHA-256 and bundle behavior, with no bundle hash for historical byte comparison. Source review matched the documented preconditions and postconditions. The bundle verifies `0001`, loads only `0002_phase3_closure_votes.sql` (SHA-256 `a5e5d572fb0023c71c8f1a75cecad9623f26de8aed49dcc89e6f2aab1e156b11`) and retains the transactional grant correction. [Phase 3-only bundle](../../scripts/phase3-hosted-bundle.sql) · [Prior rehearsal](hosted-migration-readiness.md#phase-3-only-bundle-and-privilege-rehearsal)

## Commands and outcomes

Temporary wrapper invocations are recorded below. The wrappers loaded only the needed configured values from the ignored local file. The password was scoped to the connection process. Raw configuration, addresses other than the regional pooler DNS address, credentials, and record contents were omitted.

| Invocation | Outcome |
|---|---|
| `git status --short --branch` and `git log -18 --oneline` | Inventoried pre-existing work and history. |
| `Get-FileHash scripts/phase3-hosted-bundle.sql, backend/internal/database/migrations/0001_foundation.sql, backend/internal/database/migrations/0002_phase3_closure_votes.sql -Algorithm SHA256` | Captured bundle and migration hashes. |
| `curl.exe --fail --silent --show-error --proto '=https' --tlsv1.2 --max-time 20 --output private/h2a-supabase-prod-ca-2021.crt https://supabase-downloads.s3-ap-southeast-1.amazonaws.com/prod/ssl/prod-ca-2021.crt` | Sandbox DNS failed. Approved retry downloaded the official PEM. `Get-FileHash -LiteralPath private/h2a-supabase-prod-ca-2021.crt -Algorithm SHA256` measured the digest. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/h2a-tls.ps1` | Existing `scripts/phase3-hosted-target-check.ps1` passed, with no network call. Execution policy was process-scoped. |
| `& $patched -C backend build -o ../private/h2a-tls.exe ./private/h2a-tls.go` | Built with cached Go 1.26.12, `GOPROXY=off` and `GOSUMDB=off`. The launcher could not verify the toolchain module with checksum lookup disabled, so the cached patched executable was selected directly. A diagnostic recompile corrected a reference to an unexported pgx error field. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/h2a-tls.ps1 -RunTls` | Sandbox DNS failed. Approved attempts verified libpq and the certificate controls. The final retry also passed through the application's pool. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/h2a-recovery-check.ps1` | Ciphertext digest matched and DPAPI unwrapped in memory. Inferred-framing checks did not reproduce the earlier AES-GCM authentication. No restore was attempted. |
| `pwsh -NoProfile -ExecutionPolicy Bypass -File private/h2a-tls.ps1 -RunPreflight` | Target and approved SQL checks completed. Follow-up separated role membership from privilege inheritance. The last run matched the scoped baseline. |
| `node scripts/check-secrets.mjs` and `git diff --check` | Both exited 0. Git reported LF-to-CRLF conversion notices. All nine changed documents passed a separate whitespace and configured-secret check, and assessment links and anchors resolved. |

The TLS query both clients ran was:

~~~sql
SELECT current_setting('transaction_read_only'),
       current_database() = 'postgres' AND current_user = 'postgres' AND session_user = 'postgres',
       (SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid());
~~~

The positive libpq check used `psql -X -w -qAt -v ON_ERROR_STOP=1 -c '\conninfo' -c 'BEGIN READ ONLY; SET LOCAL statement_timeout = 5000;' -c $query -c 'ROLLBACK;'`. The preflight used:

~~~powershell
& $psql -X -w -qAt -v ON_ERROR_STOP=1 `
  -c 'BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY; SET LOCAL statement_timeout = 10000; SET LOCAL lock_timeout = 3000;' `
  -f scripts/hosted-migration-checks.sql -f private/h2a-catalog.sql -c 'ROLLBACK;'
~~~

For a repeat run, use `PGHOST=<verified-session-pooler-host>`, `PGPORT=5432`, `PGDATABASE=postgres`, `PGUSER=postgres.<project-ref>`, `PGSSLMODE=verify-full` and `PGSSLROOTCERT=<trusted-Supabase-CA-path>` in a dedicated process. Supply the password through the approved secret mechanism. For pgx, use the verified target with `sslmode=verify-full&sslrootcert=<URL-encoded-CA-path>`. Run the existing target checker using expected values from the independently confirmed Connect panel.

## Changed files and remaining actions

- Acceptance and delivery in `README.md`, `docs/08-delivery.md` and `evidence/phase-4/README.md`.
- Gates, risks and decisions in `evidence/final-verification-backlog.md`, `evidence/risk-register.md` and `evidence/decision-log.md`.
- H2A and run metadata in `evidence/phase-3/hosted-migration-readiness.md`, this assessment and `evidence/model-usage-log.md`.
- Diagnostic helpers, the built probe and public CA remain in Git-ignored paths for replay. The application source, migration SQL, original encrypted archive, DPAPI blob, persistent environment files and Git refs were preserved. No hosted DDL, data writes, Auth or Storage operations, deployment, H2B or Phase 4C work occurred.

The earlier checkpoint requested Dashboard findings, the original reader and independent recovery evidence. The current results and remaining operator steps are recorded in the [operator follow-up](#operator-follow-up-and-current-results).
