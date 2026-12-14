# Next.js frontend foundation

## Requirements

- Node.js 22.18+ (the lockfile is validated with Node 22.18.0) and npm 10+.
- A development Supabase project for actual registration/login and callback testing.
- Go API reachable at `NEXT_PUBLIC_API_URL` for protected profile retrieval.

## Environment

Copy `.env.example` to `.env.local`. Browser code accepts only:

- `NEXT_PUBLIC_SUPABASE_URL`
- `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`
- `NEXT_PUBLIC_API_URL`

The public key is designed for browser use. Keep service role keys, database passwords and Storage backend keys out of `NEXT_PUBLIC_` variables. Supabase Auth manages its own browser session. The private AI workspace holds a cloud provider key only in its masked input for the current workspace. Enter live keys directly in that field after BYOK has been enabled for the authorized synthetic environment. [Phase 4C operator procedure](../docs/16-phase-4c-byok.md#configuration-and-operator-verification)

Configure the Supabase Auth URL allowlist with `http://localhost:3000/auth/callback` for local development. Public signup and recovery require the exact deployed callback URL and verified delivery through the configured sender. The production-like fixture checks do not establish live email delivery. [Production setup](../docs/17-production-deployment.md#authentication-and-email)

## PowerShell commands

From the repository root:

```powershell
.\scripts\dev.ps1 -Target frontend -Action install
.\scripts\dev.ps1 -Target frontend -Action dev
.\scripts\dev.ps1 -Target frontend -Action lint
.\scripts\dev.ps1 -Target frontend -Action typecheck
.\scripts\dev.ps1 -Target frontend -Action test
```

The production build requires the three public variables from [production.env.example](production.env.example) with exact HTTPS origins and a public Supabase key. Set them in the process or deployment environment before `npm run build`. CI uses non-routable synthetic origins for its build check.

Run `dev` in a separate terminal from the backend. The landing page and authentication shell render without Supabase configuration, but authentication and dashboard profile retrieval require the configured services. The dashboard does not fabricate operational metrics; unavailable product workflows are explicitly labeled.

## Implemented routes

- `/`: public synthetic-demo landing page.
- `/register`, `/login`: Supabase password-auth forms.
- `/auth/callback`: PKCE callback exchange and error state.
- `/auth/recover`: sends a password reset request through Supabase. The verified recovery callback handles the password update.
- `/dashboard`: session-protected client shell that fetches `GET /api/v1/me` with the access token.

The agreement execution panel implements obligations and deterministic UTC overdue display, provider submission/evidence, client review, payment confirmation/corrections, bilateral amendments and closure, activity pagination, and printable HTML reports using the backend API. Real browser execution of those workflows remains pending. See `../evidence/phase-3/README.md` for verification limits.
