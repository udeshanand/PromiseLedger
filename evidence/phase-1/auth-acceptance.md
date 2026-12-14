# Phase 1 authenticated acceptance — 2026-11-30

**Result: PHASE 1 COMPLETE FOR HACKATHON MVP — WITH EXPLICIT LIMITATIONS.** This follow-up supersedes the authentication blocker in [mvp-follow-up.md](mvp-follow-up.md). All account data used here was synthetic; credentials, access tokens, account emails and profile identifiers are omitted. No Phase 2 work, commit, push or deployment occurred.

## Observed browser and API results

| Check | Actual result |
|---|---|
| Invalid password | Supabase login UI rejected it with `Invalid login credentials`. |
| First confirmed account | Developer entered its password through manual browser takeover. Login reached `/dashboard`; the page showed `Account connected` and `Your authenticated profile was retrieved from the Go API.` |
| First session refresh | Dashboard first showed `Restoring your session…`, then the same account's profile identifier and connected state. |
| First logout and route rejection | `Signing out…` resolved to `/login`. A later `/dashboard` visit redirected to `/login` after session loading. |
| Second confirmed account | Developer entered its password through manual browser takeover. Login reached the connected dashboard with a different profile identifier from the first account. Refresh restored that same second profile. Logout returned to `/login`. |
| Invalid bearer token | `GET http://localhost:8080/api/v1/me` with a synthetic invalid token returned HTTP **401**. |
| Authenticated profile API | Both connected dashboard states require the frontend's authenticated `/api/v1/me` request to have `response.ok` and parsed profile JSON; the Go route returns **200** on that path. HTTP 200 was inferred from the observed page state and executed route code, not captured independently from browser network logs. |
| Profile/JWT binding | The Go route derives the profile key from the verified JWT principal and queries `profiles.id` by that key. The two live browser sessions displayed distinct identifiers. A direct browser-side token-payload comparison was not performed; no token was copied to evidence. |
| Sign-out failure path | Existing focused frontend regression test passed. The live service did not produce a sign-out error, so that error branch was not exercised live. |

The dashboard and API were running locally against the configured Supabase Auth and PostgreSQL project. Preconfirmed synthetic accounts allowed the lifecycle test without an email inbox or a change to global email verification.

## Focused regression execution

| Command | Result |
|---|---|
| `npm run test -- src/components/navigation.test.tsx src/components/auth-provider.test.tsx` from `frontend/` | Exit 0; 2 test files, 3 tests passed, 0 failed/skipped. |
| `Invoke-WebRequest` to local `/api/v1/me` with synthetic invalid bearer token | HTTP 401; wrapper command exit 0. |

No authentication or authorization defect was found in this pass, and no source code was changed. Earlier backend/frontend build, database, Storage and local health checks are recorded in [mvp-follow-up.md](mvp-follow-up.md); they were not repeated for this focused follow-up. The installed ponytail skill was read and applied to keep the verification and documentation minimal. The security-audit and frontend design skills were not invoked because no defect or UI change arose. No subagents were used, as requested. Model and effort metadata were not exposed and remain UNKNOWN.

## Explicit limitations

- Registration email delivery and inbox verification were not run; both accounts were preconfirmed by the developer.
- Seven PostgreSQL write, rollback and concurrency integration tests remain skipped without an isolated `TEST_DATABASE_URL`.
- `sslmode=require` encrypts PostgreSQL traffic without server identity verification; the owner runtime connection bypasses RLS. Separate least-privilege runtime and migration credentials and a production security audit are deferred.
- Agreement-level Storage authorization requires later agreement workflows and was not exercised. The prior private-bucket, synthetic upload and signed-URL expiry checks remain valid.
- Hosted CI, deployment and Phase 2 workflows were not run.

**Acceptance:** Mandatory functional Phase 1 MVP authentication, profile, dashboard lifecycle, logout, unauthorized rejection and basic account isolation checks are satisfied within the observed and code-path boundaries above. Production readiness is not claimed.
