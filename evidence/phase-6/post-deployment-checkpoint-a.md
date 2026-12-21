# Phase 6B.3-A-R7 hosted Checkpoint A re-verification

**21 December 2026 · CHECKPOINT A HOSTED VERIFICATION PASSED — CHECKPOINT B AUTHORIZATION PENDING**

The operator confirmed that PR #5 had been merged and deployed to both production services, and authorized release identity, public smoke and read-only use of the two existing isolated member profiles. The original hosted observations were made on 19 December 2026. Verification resumed on 21 December for the remaining deployment confirmation and a fresh public smoke. The existing A-PRIMARY fixture is preserved for the separately authorized execution checkpoint.

## Release identity

| Item | Observed result |
|---|---|
| Remote main before R7 fetch | `38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b` |
| [Merged PR #5](https://github.com/udeshanand/PromiseLedger/pull/5) | Merged 19 December 2026, 07:46:59 UTC |
| Approved candidate head | `289529f9d1bb642e4ce1f305d7d46158d925424d` |
| [Merged main](https://github.com/udeshanand/PromiseLedger/commit/6a3198bb9176e8e1a6bd27d5816e9987b664389a) | `6a3198bb9176e8e1a6bd27d5816e9987b664389a` |
| Merged tree | `57ed82f730a486fc19b51ba7f6446fb1419e6cbe`, identical to the approved candidate tree |
| [Post-merge Foundation CI](https://github.com/udeshanand/PromiseLedger/actions/runs/50461594288) | Success on the exact merged SHA, all 23 steps successful |
| Render production | Independently inspected authenticated Deploys listing, `Live`, last successfully deployed commit link resolves to the exact merged SHA, branch `main`, Docker Free service, `https://promiseledger-api.onrender.com` |
| Vercel production | Operator confirmed Current/Ready Production deployment for `https://promise-ledger-phi.vercel.app`, `main`, `6a3198b` (merged SHA above), Node.js 22.x on 21 December. Direct authenticated dashboard origin approval was declined. The successful GitHub Vercel status for the exact SHA corroborates build completion. |
| Remote main at resumption | `git ls-remote origin refs/heads/main` returned the same merged SHA on 21 December. |

`git fetch origin main` advanced the remote tracking ref. `git rev-parse origin/main` and `git rev-parse 'origin/main^{tree}'` confirmed the SHA/tree pair; comparison of the candidate and merged tree had no differences. The deployment definitions, CA-compatible Dockerfile, migrations and protected SQL retain the R6-reviewed contents. The original dirty checkout and investigation evidence were preserved. No code, commit, push or deployment was made in R7.

### Runtime configuration

Render's read-only settings showed Singapore, Docker, Free, branch `main`, root `backend/`, Dockerfile `Dockerfile`, build context `.`, and health path `/health/ready`. The live release was manually deployed. Vercel Node.js 22.x is operator-confirmed. The public frontend used the expected backend HTTPS origin for authenticated requests. Both original approved Auth sessions restored and the exact origin was accepted by the backend. The approved production configuration (cloud mode, restricted database role with explicit CA and `verify-full`, asymmetric JWT verification, manual-first mode, Ollama and BYOK disabled) is documented in the [deployment runbook](../../docs/deployment.md). The merged startup implementation requires the configured restricted runtime and verified TLS connection in production, and readiness performs a database ping. No environment-variable values, private runtime logs or database connection/session metadata were inspected. The earlier [controlled cutover](controlled-database-cutover.md) and [hosted integration](hosted-integration-acceptance.md) remain the source for the database and provider configuration evidence. No inference was exercised in R7.

## Production integration smoke, 19 December

PowerShell `Invoke-WebRequest` over HTTPS used the existing production endpoints without authorization headers for the signed-out smoke. The initial sandbox DNS restriction was resolved using an approved network-enabled attempt.

| Check | Observed |
|---|---|
| API `GET /health/live` | 200, `ok` |
| API `GET /health/ready` | 200, `ready` |
| API `GET /api/v1/me`, signed out | 401, `unauthenticated` |
| API `OPTIONS /api/v1/me` from the production frontend | 204, exact `https://promise-ledger-phi.vercel.app` CORS origin; Authorization, Content-Type, Idempotency-Key and X-Request-ID allowed |
| Health request from an unapproved origin | 403, no allow-origin header |
| Vercel frontend `/` | 200 over HTTPS, PromiseLedger |
| CLIENT authenticated access | Dashboard reported authenticated profile retrieved from Go API; agreement and authenticated printable report loaded; reload retained the CLIENT session |
| PROVIDER authenticated access | Separate Chrome Incognito profile; observed `/me` and agreements GET 200 after reload, then detail, versions and obligations GET 200; session and agreement restored |

The user reopened the existing isolated PROVIDER session when it was initially unavailable. No account or authentication configuration was changed.

### Resumption smoke, 21 December 2026

The first public requests after resumption at approximately 06:35 UTC encountered Render's HTTP 502 Bad Gateway response. A bounded retry initially still returned 502 for liveness, then readiness recovered to 200 `ready` and signed-out `/api/v1/me` returned 401 `unauthenticated`. The final liveness/CORS check returned 200 `ok`, production preflight returned 204 with the exact approved origin and headers, another origin returned 403 without an allow-origin header, and the production frontend returned 200 with the expected API origin in its Content-Security-Policy. The transient availability issue recovered without any operator or configuration action. Render Free advertises idle spin-down, but the cause of the observed 502 was not independently determined. Before B, require fresh readiness and session restoration.

## A-PRIMARY read-only fixture reconciliation, 19 December

The existing synthetic agreement was `Business Website Development — Hosted Acceptance Test`, `ACTIVE`, revision 5, INR. Both isolated profiles displayed the correct agreement-specific party role. The CLIENT's authenticated printable report showed V1 `INITIAL` / `ACTIVE`, the full immutable hash and two distinct approval actors; the PROVIDER's authenticated versions response independently showed the same active version/hash and approvals. Recomputed the SHA-256 of the original schema-1 canonical terms using the previously accepted exact UTC instants, original terms and the privately compared fixture/version identifiers. It matched the active report hash. The two original approvals bind that version; both activity timelines displayed the approval events. Raw IDs and the hash have been omitted from the evidence record in keeping with the existing redaction policy.

| Individual obligation | CLIENT independent report and detail UI | PROVIDER independent authenticated obligations response and UI |
|---|---|---|
| DELIVERABLE-1 | INR 8,000.00 (800000 paise), 31 Dec 2026 12:00 UTC, PENDING | 800000 paise, `2026-12-31T12:00:00Z`, PENDING |
| DELIVERABLE-2 | INR 12,000.00 (1200000 paise), 15 Jan 2027 12:00 UTC, PENDING | 1200000 paise, `2027-01-15T12:00:00Z`, PENDING |
| Total obligation amount | 2000000 paise | 2000000 paise |
| Obligation count | 2 | 2 |
| Submissions | 0 | 0, both `submissions: []` |
| Payments | 0 | 0, both `payments: []` |
| Confirmed amount | INR 0.00 | 0 paise for each |
| Provider-only controls | No Submit work, submission note or evidence upload controls on either obligation | Two eligible Submit work forms, each with a note field and evidence input |
| Review controls | No premature Accept or Request revision | No premature Accept or Request revision |
| Historical information | Activity and printable report accessible, including V1 and bilateral approvals | Activity and version history accessible; versions response independently matched the report |

The CLIENT printable report queries persisted obligation values; the detail UI renders UTC deadlines to minute precision. Raw seconds, exact amount and empty arrays were independently visible from the PROVIDER API response. The CLIENT raw obligation endpoint response/status was not separately captured. The canonical original V1 hash comparison confirmed the underlying approved exact UTC terms. No evidence file was selected, no submission or payment was initiated, and no agreement-domain state transition occurred.

## Verification boundaries

- The R5 local terminal-state, race, owner and restricted-runtime regression and the R6 assembled-release checks remain the mutation-enforcement evidence. R7 was read-only and did not attempt hosted terminal-state correction, wrong-role writes or approval replay. The original A-PRIMARY activation and the historical R3 UI failure remain preserved.
- Direct Vercel dashboard access was declined; source/production alias and runtime identity were supplied by the operator, with independent GitHub exact-commit status and production behavior as supporting observations. Secret values and database TLS/session metadata were outside this verification. No service configuration, account, deployment, private data or agreement record was changed.
- Exact model variant and reasoning effort were unavailable. The runtime identifies the GPT-6 family. Reused Git, PowerShell, authenticated read-only GitHub metadata, Codex in-app browser and isolated Chrome Incognito with scoped Network response observations. No local suites were rerun because R6 verified this exact tree and the post-merge CI passed.

All scoped Checkpoint A fixture and UI-control assertions passed. Release identity is established with direct GitHub/Render observations and the operator's explicit Vercel confirmation. The final public smoke passed after the transient 502. No release-blocking defect remains within R7 scope. Preserve A-PRIMARY and stop at the authorization boundary for B.

## Checkpoint B procedure (authorization pending)

Scope is matrix 06–08 and the applicable role controls from 12 in the [approved acceptance plan](two-party-workflow-acceptance-plan.md). The operator's designated fixture amount supersedes the example amounts. Begin only with explicit B authorization and a healthy approved release.

1. Restore both isolated profiles and confirm A-PRIMARY remains `ACTIVE` revision 5, V1 hash unchanged, both obligations PENDING and all execution/payment counts zero. Keep `DELIVERABLE-2` untouched.
2. PROVIDER prepares a small deterministic synthetic file, records locally its size and SHA-256, uploads it only for `DELIVERABLE-1`, and submits revision 1. Verify `SUBMITTED` and correct evidence association. Both members download and compare the digest; issue a separate signed URL, leave it unused for more than the 60-second lifetime, then verify first use fails. Keep signed links private and record only elapsed time/status.
3. CLIENT requests changes with a synthetic reason; PROVIDER submits revision 2; CLIENT accepts the current revision. Verify `SUBMITTED` → `REVISION_REQUESTED` → `SUBMITTED` → `ACCEPTED` and preserved revision history/evidence in both profiles. Verify the role-appropriate controls at each state.
4. CLIENT reports exactly 800000 INR paise using a synthetic payment reference. Verify one `REPORTED` record and zero confirmed amount. PROVIDER confirms it once; verify one confirmed record, 800000 confirmed paise on `DELIVERABLE-1`, and zero on the untouched `DELIVERABLE-2` independently after reload. The agreement stays ACTIVE and its original approved version/hash stays unchanged.
5. Stop on any integrity, authorization, transition, history, security or service mismatch. Record a redacted timeline and observed statuses. The separate nonmember Storage fixture, private workspace, amendment, closure and live terminal-state mutation checks remain gated. Stop after B and preserve the reserved second obligation for C.
