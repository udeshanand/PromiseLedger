# Deployment architecture and runbook
**Baseline:** Foundation v1.2. Proposed only; no infrastructure provisioned. Free-tier terms are not a guaranteed zero-cost deployment; verify current eligibility and limits before use.
## Local architecture
```mermaid
flowchart LR
 B[Browser] --> N[Next.js localhost 3000]
 N --> G[Go localhost 8080]
 G --> O[Ollama localhost 11434]
 G --> S[Supabase Postgres Auth Storage]
 G --> P[Optional BYOK cloud providers]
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
Frontend public variables: NEXT_PUBLIC_API_URL, NEXT_PUBLIC_SUPABASE_URL, NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY. Backend: APP_ENV, APP_MODE, PORT, DATABASE_URL, SUPABASE_URL, SUPABASE_JWT_AUDIENCE, CORS_ALLOWED_ORIGINS, AI_BYOK_ENABLED, AI_OLLAMA_ENABLED, OLLAMA_BASE_URL (local only), OLLAMA_MODEL, AI_TIMEOUT_SECONDS, AI_CREDENTIAL_MASTER_KEY (P1 only). Storage server credentials if required, never exposed to browser. Use provider secret settings, .env.example placeholders, separate demo/dev credentials. Database TLS with certificate verification; use compatible Supabase pooler if direct connectivity unavailable. Configure exact auth redirect URLs and allowed frontend origins. Bind Go to hosting PORT and expose /api/v1/health. No wildcard CORS.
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
1. Verify free-tier eligibility, quotas and provider availability; create demo Supabase project, private bucket and auth configuration.
2. Apply reviewed migrations with backup/recovery plan; seed synthetic fixtures and demo users securely.
3. Deploy Go service on Render with secrets, health endpoint and cloud mode; verify TLS, JWT and database access.
4. Deploy Next.js on Vercel with actual backend HTTPS URL; configure exact CORS and auth redirects; disable automatic release of unverified changes or require approved deployment.
5. Test two browser sessions, unauthorized third account, invite, dual approval, payment, report, manual mode, provider consent and AI fallback. Verify restart persistence and cold-start behavior.
6. Record actual frontend URL, release commit, test results and known limitations. Roll back application to last verified revision if necessary; migrations require compatible rollback/forward fix.
7. Provide clean-clone local instructions including Ollama model pull and Windows prerequisites. Keep demo available through judging, subject to free-tier limits. No fake keepalive traffic. Scheduled reconciliation optional; never required for correct risk display.
