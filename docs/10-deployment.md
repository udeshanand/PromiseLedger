# Deployment architecture and runbook
**Baseline:** Foundation v1.2. The synthetic Supabase development project is in use. Vercel and Render describe the planned public deployment.

Use the [Phase 5 production runbook](17-production-deployment.md) for the current configuration, authorized operator sequence and rollback. This document retains the Foundation architecture and historical development cutover.
## Local architecture
```mermaid
flowchart LR
 B[Browser] --> N[Next.js localhost 3000]
 N --> G[Go localhost 8080]
 G --> O[Ollama localhost 11434]
 G --> S[Supabase Postgres Auth Storage]
```
## Hosted architecture and trust boundaries
```mermaid
flowchart TD
 subgraph Users
 C[Client browser]
 F[Freelancer browser]
 end
 C -->|HTTPS| N[Vercel Next.js]
 F -->|HTTPS| N
 N -->|HTTPS bearer JWT| G[Render Go API]
 N -->|HTTPS| A[Supabase Auth]
 G -->|JWKS HTTPS| A
 G -->|TLS| D[(Supabase PostgreSQL)]
 G -->|HTTPS| S[Private Supabase Storage]
 G -->|HTTPS requester key and consent| P[Gemini or OpenAI]
```
Cloud backend never accesses laptop Ollama. Manual workflows work without AI. Render may sleep; risk is calculated on reads. No durable state on Render filesystem. Vercel Hobby is intended for eligible personal non-commercial use; verify demo eligibility. Free quotas and availability may change.

Phase 0 official-source review on 2026-11-29: Render documents that free web services spin down after 15 minutes idle, may take about a minute to start, and have ephemeral filesystems; do not rely on local service storage. Supabase currently lists Free projects as pausing after one week inactivity and lists 500 MB database and 1 GB file storage; verify live plan limits at provisioning. Vercel Hobby is restricted to personal/non-commercial use in current official terms/docs. Hackathon eligibility for that plan is not established; use an eligible plan or obtain event/provider clarification before a public demo. These facts can change.

Phase 1 rechecked official hosting materials on 2026-11-30: the same Vercel Hobby non-commercial restriction is present in the current terms; Render Free web services sleep after 15 minutes without inbound traffic, need about a minute to start, use ephemeral storage, and have monthly usage limits; Supabase Free currently lists 500 MB database, 1 GB file storage and pausing after one inactive week. These are time-sensitive product limits, not a deployment or eligibility approval. Sources and exact consequence are recorded in `docs/12-phase-1.md`.

Local mode is not offline: Next.js, Go and Ollama run locally, but Supabase Auth/Postgres/Storage remain hosted. Ollama is loopback/server-side only and disabled in cloud. Signed storage links expire in 60 seconds; an issued link remains usable until expiration.
## Environment contract
Frontend public variables: NEXT_PUBLIC_API_URL, NEXT_PUBLIC_SUPABASE_URL, NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY. Backend: APP_ENV, APP_MODE, PORT, DATABASE_URL, SUPABASE_URL, SUPABASE_JWT_AUDIENCE, CORS_ALLOWED_ORIGINS, AI_BYOK_ENABLED, AI_OLLAMA_ENABLED, OLLAMA_BASE_URL (local only), OLLAMA_MODEL, AI_TIMEOUT_SECONDS, AI_CREDENTIAL_MASTER_KEY (P1 only). Storage server credentials if required, never exposed to browser. Use provider secret settings and .env.example placeholders. Database TLS is required; certificate verification is a production hardening gate under ADR-18. Configure exact auth redirect URLs and allowed frontend origins. Bind Go to hosting PORT and expose /api/v1/health. No wildcard CORS.

ADR-18 originally permitted `sslmode=require` and an owner runtime for the synthetic MVP. The cutover uses `verify-full` for migrations and local runtime connections. The migration command requires `MIGRATION_DATABASE_URL` plus independently verified expected host, port, database and user. API startup leaves migration execution to the operator. Before production, verify TLS in the actual runtime, use distinct migration and restricted runtime credentials, and verify RLS enforcement. [Hosted preflight](../evidence/phase-3/hosted-migration-readiness.md)

### Verified TLS for PostgreSQL clients

Use the exact Session Pooler DNS name from **Connect**, port 5432. The local Go pgx runtime and migration tools use `verify-full` with an explicit trusted CA. Verify the persisted CA configuration under the actual service account before public deployment. [Official Supabase CA](https://supabase.com/docs/guides/integrations/build-a-supabase-oauth-integration/database-token-access-for-trusted-partners#step-4-connect)

| Client | Configuration |
|---|---|
| Local Go backend | Give the runtime account read access to the CA outside Git. Supply the existing `DATABASE_URL` via the local secret mechanism, with query options `sslmode=verify-full&sslrootcert=<URL-encoded-absolute-CA-path>`. Set the CA path for the actual runtime account. |
| Render Go backend | Add the same CA PEM as a service file named `supabase-ca.crt` and use `sslmode=verify-full&sslrootcert=%2Fetc%2Fsecrets%2Fsupabase-ca.crt` in the protected backend `DATABASE_URL`. Keep database settings out of the Vercel frontend environment. [Render service files](https://render.com/docs/configure-environment-variables#secret-files) |
| Migration preflight and execution tools | Use a separate process-scoped `MIGRATION_DATABASE_URL` with `verify-full` and the explicit CA. Take expected fields from the confirmed Connect panel and run the target checker. For `psql` use `PGSSLMODE=verify-full`, `PGSSLROOTCERT` and the approved password channel. The completed hosted cutover used the reviewed Phase 3 and Phase 4B bundles in separate transactions. [Commands and ledger](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md) |
| Backup and restore | For any authorized hosted dump, use the same target guard and libpq CA/hostname settings as `psql`. Pipe the custom dump into authenticated encryption. The recovery drill restores to a network-isolated local PostgreSQL container using its Unix socket. [Operator backup and recovery](../evidence/phase-3/operator-backup-recovery.md) |

The developer accepted disabled SSL enforcement temporarily for the synthetic MVP. Client-to-pooler verification passed. PostgreSQL reported `pg_stat_ssl.ssl=false` on the pooler-to-database leg. Enable SSL enforcement and verify persistent runtime TLS on the actual public runtime before release. [H2A TLS evidence](../evidence/phase-3/h2a-closure-verification.md#tls-diagnostics-and-verification)

For separately authorized activation, first verify that local and hosted backends, migration tooling and backup tooling can establish `verify-full` connections. Schedule a restart/reconnect window. In the confirmed project open **Database → Settings → SSL Configuration → Enforce SSL on incoming connections**, enable it, and reconnect every pooler client. Confirm psql `\conninfo`, repeat the pgx Ping and read-only identity checks, require `ssl=true` from `pg_stat_ssl` for the new PostgreSQL backend, and rerun the target checker and read-only migration preflight. Check application readiness from the affected runtime and confirm no certificate or hostname validation errors. Keep H2B or rollout on hold if these checks fail. No change was made during H2A. [Supabase SSL enforcement](https://supabase.com/docs/guides/platform/ssl-enforcement) · [Pooler backend TLS behavior](https://supabase.com/kb/troubleshooting/pg_stat_ssl-shows-ssl-false-when-connecting-via-the-connection-pooler-59edc3)
## CI/CD sequence
```mermaid
sequenceDiagram
 participant D as Developer
 participant H as GitHub
 participant C as CI
 participant R as Render
 participant V as Vercel
 D->>H: Push reviewed commit
 H->>C: Run tests and build
 C-->>D: Report actual results
 D->>D: Authorize release and migration
 D->>R: Deploy approved backend revision
 D->>V: Deploy approved frontend revision
 D->>R: HTTPS health and API smoke test
 D->>V: Two-party browser smoke test
```
## Release procedure

Phase 4C BYOK defaults to disabled. The synthetic hosted development database has the approved migration `0004`. Phase 5 prepared the production private workspace, restricted runtime and a manual-first launch with BYOK off. Complete the hosted role cutover, TLS, HTTPS/CORS and Auth checks before public activation. Verify live providers before enabling optional public BYOK. Ollama remains disabled in the cloud runtime. [Phase 5 release checklist](17-production-deployment.md#phase-6-checklist-and-rollback)

For a separately authorized Render release, use Go 1.26.12 or a newer supported release and verify `go version` in the build. `backend/go.mod` sets the minimum, and GitHub Actions uses that file to select its toolchain.
1. Verify free-tier eligibility, quotas and provider availability; create demo Supabase project, private bucket and auth configuration.
2. Apply reviewed migrations with backup/recovery plan; seed synthetic fixtures and demo users securely.
3. Deploy Go service on Render with secrets, health endpoint and cloud mode; verify TLS, JWT and database access.
4. Deploy Next.js on Vercel with actual backend HTTPS URL; configure exact CORS and auth redirects; disable automatic release of unverified changes or require approved deployment.
5. Test two browser sessions, unauthorized third account, invite, dual approval, payment, report, manual mode, provider consent and AI fallback. Verify restart persistence and cold-start behavior.
6. Record actual frontend URL, release commit, test results and known limitations. Roll back application to last verified revision if necessary; migrations require compatible rollback/forward fix.
7. Provide clean-clone local instructions including Ollama model pull and Windows prerequisites. Keep demo available through judging, subject to free-tier limits. No fake keepalive traffic. Scheduled reconciliation optional; never required for correct risk display.
