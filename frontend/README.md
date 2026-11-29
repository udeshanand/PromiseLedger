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

The public key is designed for browser use; never put a service-role/secret key, database URL/password, Storage backend key, or other server secret in a `NEXT_PUBLIC_` variable. Supabase Auth stores its own access/refresh session in the browser storage used by the Supabase client; API credentials for future BYOK are not implemented and must not be persisted there.

Configure the Supabase Auth URL allowlist with `http://localhost:3000/auth/callback`. Email-verification behavior and delivery are project-specific. The registration page displays a pending confirmation state when Supabase does not return an active session; no live sign-up or email delivery has been verified by the frontend tests.

## PowerShell commands

From the repository root:

```powershell
.\scripts\dev.ps1 -Target frontend -Action install
.\scripts\dev.ps1 -Target frontend -Action dev
.\scripts\dev.ps1 -Target frontend -Action lint
.\scripts\dev.ps1 -Target frontend -Action typecheck
.\scripts\dev.ps1 -Target frontend -Action test
.\scripts\dev.ps1 -Target frontend -Action build
```

Run `dev` in a separate terminal from the backend. The landing page and authentication shell render without Supabase configuration, but authentication and dashboard profile retrieval require the configured services. The dashboard does not fabricate operational metrics; unavailable product workflows are explicitly labeled.

## Implemented routes

- `/`: public synthetic-demo landing page.
- `/register`, `/login`: Supabase password-auth forms.
- `/auth/callback`: PKCE callback exchange and error state.
- `/dashboard`: session-protected client shell that fetches `GET /api/v1/me` with the access token.

Only the UI shell and client integration are implemented. Real registration, verification email, browser session lifecycle against the selected project, API profile retrieval and logout still require authorized browser verification.
