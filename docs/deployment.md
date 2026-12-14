# Production deployment for the synthetic hackathon demo

Phase 5 prepares the existing Go modular monolith, Next.js frontend, and Supabase datastore. The public rollout is Phase 6 and requires operator approval. The demo uses synthetic agreements. Manual editing is the default for new accounts. The public runtime disables Ollama, keeps BYOK off unless explicitly enabled, and uses no server-funded provider calls. [Phase 5 verification](../evidence/phase-5/deployment-readiness.md)

## Architecture and hosting

### Local development topology

The browser uses local Next.js and Go with hosted Supabase Auth, PostgreSQL and private Storage. Ollama is optional and runs on loopback. [Local setup](development.md)

```mermaid
flowchart LR
 B[Browser] --> N[Next.js localhost 3000]
 N --> G[Go localhost 8080]
 G --> O[Ollama localhost 11434]
 G --> S[Supabase Postgres Auth Storage]
```

### Public target topology

```mermaid
flowchart TD
 subgraph Users
 C[Client browser]
 F[Freelancer browser]
 end
 C -->|HTTPS| N[Vercel Next.js]
 F -->|HTTPS| N
 C -->|HTTPS bearer JWT| G[Render Go API]
 F -->|HTTPS bearer JWT| G
 C -->|HTTPS| A
 F -->|HTTPS| A[Supabase Auth]
 G -->|JWKS HTTPS| A
 G -->|Hostname-verified TLS| DBP[Supabase Session Pooler]
 DBP -->|TLS with SSL enforcement| D[(Supabase PostgreSQL)]
 G -->|HTTPS| S[Private Supabase Storage]
 G -->|Optional HTTPS after explicit BYOK activation| P[Gemini or OpenAI]
```

The Go API computes overdue risk on reads. The public release requires no persistent Render disk or background worker. Historical provider and eligibility observations are in the [Phase 1 implementation report](../evidence/phase-1/implementation-report.md). Confirm plan and event eligibility before release.


| Service | Configuration and practical limit |
|---|---|
| Vercel | Next.js project rooted at `frontend`. Select a supported patched Node.js 22.x release. Use `npm ci` and `npm run build`. Vercel serves HTTPS and runs the dynamic agreement route in its Node runtime. The browser calls Render and Supabase directly over HTTPS, so API bodies and inference deadlines are outside Vercel Function limits. The documented proxy timeout is 120 seconds. Hobby is for eligible personal non-commercial use, and Hobby projects cannot connect to Git organization-owned repositories. Confirm event and repository eligibility or use an already-authorized eligible account. [Node versions](https://vercel.com/docs/functions/runtimes/node-js/node-js-versions) · [Limits](https://vercel.com/docs/limits) · [Fair use](https://vercel.com/docs/limits/fair-use-guidelines) |
| Render | Docker web service rooted at `backend` with `Dockerfile` and readiness path `/health/ready`. Render terminates HTTPS and forwards to the injected `PORT` (default `10000`). Free compute is 0.1 CPU and 512 MB RAM, with 750 free instance hours per workspace per month. After 15 minutes idle, the service spins down and can take about a minute to wake. The local filesystem is ephemeral. The service's HTTP timeout exceeds the API's 15-second request context and 60-second write deadline. Track bandwidth and build minutes in the workspace. [Compute](https://render.com/docs/compute-plans) · [Free instances](https://render.com/docs/free) · [HTTPS/PORT](https://render.com/docs/web-services) · [Timeout](https://render.com/articles/why-does-my-render-app-time-out-after-30-seconds) |
| Supabase | Use the authorized synthetic project for Auth, Postgres and private Storage. Verify current available capacity. Supabase advertises 500 MB database and 1 GB file storage for Free and may pause inactive projects after a week. The app requires neither a persistent Render volume nor a background worker. Use the single private bucket documented under [Private Storage](#private-storage). [Supabase pricing](https://supabase.com/pricing) |

## Environment

Use the placeholder-only [Go template](../backend/production.env.example) and [Next.js template](../frontend/production.env.example). Enter server-side values directly into Render secrets. Do not upload an environment file to Vercel or include secret values in a command, terminal recording, build output, or evidence.

| Where | Setting | Required value or behavior |
|---|---|---|
| Render | `APP_ENV`, `APP_MODE`, `PORT` | `production`, `cloud`, and the platform-provided port. The Go process listens on all container interfaces, handles `SIGTERM` with a 10-second drain and exposes liveness and readiness. |
| Render | `DATABASE_URL` | Owner-independent `promiseledger_runtime.PROJECT_REF` credentials for the confirmed Supabase shared Session Pooler on port 5432. Use the `postgres` database and only the supported TLS query options in the template. Passwords must be URL-encoded. |
| Render | `SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY`, `SUPABASE_JWT_AUDIENCE`, `SUPABASE_JWT_ALLOWED_ALGORITHMS` | Exact HTTPS Auth project URL, public key, `authenticated` audience and `ES256,RS256`. Select a compatible asymmetric project signing key before launch. The API verifies JWKS, issuer, audience, authenticated role and token lifetime. |
| Render | `SUPABASE_STORAGE_BACKEND_KEY`, `SUPABASE_STORAGE_BUCKET` | Server-only Supabase secret or authorized legacy service key, plus the configured private bucket name `promiseledger-private`. Never use the server key in `NEXT_PUBLIC_*`. |
| Render | `CORS_ALLOWED_ORIGINS`, `INVITATION_TOKEN_SECRET` | Exact production Vercel HTTPS origin without a path or trailing slash. Use 32 random bytes encoded as hex for the invitation secret. Preserve it between deploys and rollbacks so previously issued links and replay behavior stay consistent. |
| Render | `AI_PRIVATE_ENABLED`, `AI_PDF_PYTHON`, `AI_OLLAMA_ENABLED`, `AI_BYOK_ENABLED` | Enable the private workspace with `/usr/local/bin/python3`, Ollama `false` and BYOK `false` for the initial public deployment. An explicitly authorized BYOK activation keeps provider-specific bilateral permission and per-request confirmation. |
| Render | `REQUEST_TIMEOUT_SECONDS`, `REQUEST_BODY_LIMIT_BYTES`, `AI_BYOK_TIMEOUT_SECONDS`, `LOG_LEVEL` | Recommended `15`, `1048576`, `12` and `info`. Route-specific upload caps still apply. The production API admits up to 16 API requests and two large uploads at once, with 24 requests per second per process and a 48-request burst. |
| Vercel | `NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` | Exact HTTPS origins and the public publishable or legacy anon key. Next.js embeds these at build time and rejects invalid origins and privileged key formats. Rebuild after changing them. |
| Migration operator only | `MIGRATION_DATABASE_URL`, `MIGRATION_EXPECTED_HOST`, `MIGRATION_EXPECTED_PORT`, `MIGRATION_EXPECTED_DATABASE`, `MIGRATION_EXPECTED_USER` | Separate owner credentials and independently verified target fields. Keep these out of the runtime service and build. |

## Database and TLS

The hosted synthetic development ledger ends at `0004`. The local `0005` migration and role procedure were rehearsed in isolated PostgreSQL and remain separate Phase 6 operator actions. [Hosted ledger](../evidence/phase-4c/hosted-acceptance.md#final-hosted-migration-ledger) · [Local role rehearsal](../evidence/phase-5/deployment-readiness.md#restricted-runtime)

For the prior hosted transactions, keep both [reviewed historical bundles](../evidence/hosted-integration/hosted-supabase-migration-and-e2e.md) and all original embedded SQL bytes. Compare the approved SHA-256 values against local raw files and the hosted ledger before an authorized migration. Run [hosted-migration-checks.sql](../scripts/hosted-migration-checks.sql) read-only before and after, and use the [operator backup and recovery runbook](../evidence/phase-3/operator-backup-recovery.md) for the approved target and archive handling. The Phase 4C cutover added `0004` using the original migration and revoked Supabase default service-role grants on its two new relations in the same transaction. [Checksum manifest](../evidence/phase-5/release-baseline-capture.md#integrity-and-verification) · [Historical exceptions, ADR-18 and ADR-22](architecture.md#adr-18--single-project-hackathon-database-connection-approved-2026-11-30)

### Verified TLS for PostgreSQL clients


1. In the approved project, use **Connect → Session pooler** to independently confirm host, region, port 5432, project ref and database. In **Database → Settings → SSL Configuration**, obtain the official CA for that project. Add it to Render as a secret file named `supabase-ca.crt`. The runtime reads it at `/etc/secrets/supabase-ca.crt`. Use `sslmode=verify-full`, the explicit `sslrootcert` and the pooler hostname, including when the operator uses `psql`. Expect no pgx fallback configuration. [Supabase connection guide](https://supabase.com/docs/guides/database/connecting-to-postgres) · [Render secret files](https://render.com/docs/configure-environment-variables)
2. Obtain separate authorization for the schema and role cutover. Confirm hosted `0001`–`0004` checksums match the Phase 4C ledger. Run the existing migration command from an approved checkout using the scoped migration configuration and `APP_ENV=development`, `APP_MODE=local`, `AI_PRIVATE_ENABLED=false`, `AI_BYOK_ENABLED=false`, `go run ./cmd/api migrate` from `backend`. Review and require `0005_restricted_runtime` along with the original four ledger rows. Save command results without full connection strings. The API performs no migrations on startup. [Phase 4C ledger](../evidence/phase-4c/hosted-acceptance.md#final-hosted-migration-ledger)
3. From the verified owner `psql` connection run `\i scripts/production-runtime-role.sql` from the repository root. Set the password using `\password promiseledger_runtime` inside that connection. The procedure creates an inheriting login for `promiseledger_app` and rolls back if role attributes or effective schema/ownership grants are unsafe. Use `promiseledger_runtime.PROJECT_REF` on the Session Pooler. Confirm the actual database `current_user` and `session_user` are `promiseledger_runtime`. Supabase Connect may show the owner username by default. [Supabase database roles](https://supabase.com/docs/guides/database/postgres/roles)
4. In a maintenance window, approved operator enables **Database → Settings → SSL Configuration → Enforce SSL on incoming connections** and saves the change. Reconnect owner, runtime and any other existing clients. Confirm `\conninfo` reports TLS on the client leg and `SELECT ssl, version FROM pg_stat_ssl WHERE pid=pg_backend_pid();` shows `ssl=true` on the pooler-to-Postgres leg. The Phase 4C hosted observation was `ssl=false` on that leg while client `verify-full` passed. Repeat the actual Render readiness and protected flow checks after activation. [SSL enforcement](https://supabase.com/docs/guides/platform/ssl-enforcement) · [Pooler behavior](https://supabase.com/kb/troubleshooting/pg_stat_ssl-shows-ssl-false-when-connecting-via-the-connection-pooler-59edc3)
5. Before public exposure, check that `anon`, `authenticated` and `service_role` lack effective `EXECUTE` on the three new helper functions and that browser table and column grants remain denied. Under the runtime login, check that RLS is active on application tables, no table is owned by the runtime or its granted role, `public` schema `CREATE` is denied, and an unauthenticated request and unrelated synthetic account cannot retrieve shared or private records. [Role rehearsal and grant inventory](../evidence/phase-5/deployment-readiness.md#restricted-runtime)

For local Go and separately authorized migration or backup tools, put the official project CA outside Git and ensure the actual process account can read it. Use an absolute URL-encoded `sslrootcert` path with `sslmode=verify-full` in each Go DSN. The password-based local example uses `sslcertmode=disable`. For authorized libpq preflight/dump use `PGSSLMODE=verify-full`, `PGSSLROOTCERT` and the approved password channel. Rerun the guarded target check and readiness after reconnecting. [Read-only target checklist](../evidence/phase-3/hosted-migration-readiness.md) · [Operator backup and recovery](../evidence/phase-3/operator-backup-recovery.md)

## Private Storage

Configure `promiseledger-private` as a private Supabase Storage bucket and deny direct reads with public or browser credentials. Give the Go adapter a backend-only signing/upload credential. Agreement evidence requires current membership to download. Private TXT/PDF originals and parsed text require current membership and uploader ownership, even after a suggestion is shared. The API signs authorized attachment URLs for 60 seconds. An issued URL works until expiry. Verify public/direct-browser denial, outsider denial, owner versus counterparty access and signed URL expiry with synthetic objects. [Storage security contract](security.md#private-storage-and-authorization) · [Supabase private buckets](https://supabase.com/docs/guides/storage/buckets/fundamentals)

## Authentication and email

Set the Supabase **Site URL** to the exact public Vercel origin. Add the exact `https://<frontend-host>/auth/callback` to **Redirect URLs** for signup and recovery. Both use the PKCE code exchange, and the link must be opened in the requesting browser. Keep the default secure confirmation and recovery link placeholders or verify equivalents that deliver a PKCE code. Test expired and reused links. Keep email confirmation enabled for email-bound invites. [Password authentication](https://supabase.com/docs/guides/auth/passwords) · [Redirect allowlist](https://supabase.com/docs/guides/auth/redirect-urls)

Supabase's built-in email service sends only to project team addresses and allows two emails per hour per project. The current project's custom SMTP status and live external delivery were unavailable for this phase. Public registration and password recovery for non-team users need a configured SMTP sender and a controlled non-team inbox verification. In **Authentication → SMTP Settings**, enable custom SMTP and use an existing verified sender/domain, server name and TLS submission port supported by the provider, sender address, username and password. In **Authentication → Rate Limits**, confirm the email limit meets the expected demo load. Supabase documents a 30-per-hour default after Dashboard setup and notes that enabling it through the Management API can retain the previous two-per-hour setting. Disable email-provider link tracking for the Auth templates if it rewrites or consumes links. A preconfirmed synthetic account supports the demo login check only. [Supabase SMTP restrictions and setup](https://supabase.com/docs/guides/auth/auth-smtp) · [Auth rate limits](https://supabase.com/docs/guides/auth/rate-limits)

## Build and run

```text
docker build --tag promiseledger:production backend
```

The Docker build verifies Go dependencies and compiles the Go 1.26.12 API. The final Debian slim Python 3.13 image uses UID/GID 10001, contains the system CA bundle and installs the hash-pinned `pypdf` 7.3.1 wheel. The Go process executes the embedded parser using Python's isolated mode without bytecode writes. The parser uses one slot, a four-second deadline, 256 MiB Linux address-space limit, and input, page, decoded-stream and output caps. The runtime uses ephemeral scratch space for upload handling. No operator-provided files are included in the image. [PDF package artifact](https://pypi.org/project/pypdf/7.3.1/) · [Image definition](../backend/Dockerfile)

For Render, create the approved service from `render.yaml` or enter its settings manually. The committed [Render Blueprint](../render.yaml) and [Vercel configuration](../frontend/vercel.json) capture the repository-side settings. Configure the CA secret file before booting the API. Leave its Start Command at the Docker image default. Set `/health/ready` as the HTTP health check. Keep auto-deploy off. For Vercel, select `frontend` as Root Directory, Next.js as the framework, and the approved branch and Node.js major. Set the three production public variables and use the committed build commands. Verify ingress and telemetry exclude authorization headers, body credentials, and signed links before enabling BYOK. Deploy only after the operator has checked the exact origins and the production review is approved. [Render Blueprint reference](https://render.com/docs/blueprint-spec) · [Render health checks](https://render.com/docs/health-checks)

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

## Phase 6 checklist and rollback

1. Confirm organizer rules, free-plan eligibility and the approved Git release revision. Confirm the final public frontend/backend hostnames and an existing SMTP sender with a controlled non-team inbox.
2. Authorize and apply only the pending database migration and restricted role procedure. Configure the official CA and enable and verify both TLS legs in the approved reconnect window.
3. Set Supabase Site URL, exact redirect, asymmetric JWT signing and private Storage. Configure and verify email settings and the sender. Set Render and Vercel variables and deploy the approved revision manually with BYOK off.
4. In the actual public environment, verify readiness, CORS, registration and confirmation, logout, session restoration, forgot-password and recovery, an expired link, two-party agreement/approval, obligation/payment, browser isolation and signed file expiry. Import a synthetic TXT and PDF on the cold and warmed service. Verify the public runtime never offers Ollama.
5. If the owner supplies live provider access via the masked app field and enables BYOK, run minimal synthetic checks for each provider. Otherwise keep BYOK off and use manual mode. The existing live-provider limitation does not block the synthetic manual-first launch.
6. If a release fails, disable BYOK and redeploy the last known compatible frontend and backend on `0005` and the restricted login. Redeploy Vercel after changing public origins. If no compatible previous release exists, take the demo offline and correct the release. Leave the schema ledger, stored data, account records and SSL enforcement intact. Preserve the invitation signing secret and use separately authorized operator action for database changes.

Before releasing, confirm the publication hold in the [baseline capture](../evidence/phase-5/release-baseline-capture.md#public-release-hold) has been resolved by the developer. Record the actual public URLs, approved revision, smoke results, cold-start behavior and restart persistence after an authorized release.
