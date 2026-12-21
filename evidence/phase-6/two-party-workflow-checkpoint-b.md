# Phase 6B.3-B hosted execution and payment acceptance

**21 December 2026 · CHECKPOINT B HOSTED VERIFICATION PASSED — CHECKPOINT C AUTHORIZATION PENDING**

The operator accepted the [R7 Checkpoint A result](post-deployment-checkpoint-a.md) and authorized its prepared B procedure. The approved scope covers matrix 06–08, applicable role-specific controls from 12, and only DELIVERABLE-1 on the existing synthetic A-PRIMARY fixture. All payment references and evidence are simulated. The agreement continues to be shared with its original two members.

## Release and starting state

- Approved production release `6a3198bb9176e8e1a6bd27d5816e9987b664389a`, tree `57ed82f730a486fc19b51ba7f6446fb1419e6cbe`, as verified in R7 with successful post-merge CI and operator-confirmed Vercel metadata. The local remote tracking ref and tree still match.
- Fresh unauthenticated public PowerShell HTTPS smoke returned 200 on `/health/live` and `/health/ready`, 401 on `/api/v1/me`, and the exact production frontend CORS origin. The first terminal attempt was blocked at DNS by the sandbox; the approved network-enabled retry passed.
- The operator reopened the designated CLIENT account in Edge and PROVIDER account in Chrome Incognito because the in-app browser control was unavailable. Both dashboards retrieved the authenticated profile from the Go API and showed the same active agreement in the independent, expected party roles.
- Both detail views showed ACTIVE, agreement revision 5, two pending obligations and original minute-precise UTC deadlines. The PROVIDER's authenticated report independently returned V1 INITIAL ACTIVE, the original two approval events, 8000.00 and 12000.00 INR, zero confirmed amounts, no submissions, no payments and zero closure votes. The original hash was held for comparison and is omitted from this record. CLIENT lacked submission controls; PROVIDER saw both initial forms. No hosted account operation was performed by Codex.

## 06 · Evidence upload and download — PASS

The synthetic text files were generated locally with UTF-8 (without BOM) and LF line endings. They are excluded by the existing `uploads/` ignore rule.

| Fixture | Bytes | SHA-256 |
|---|---:|---|
| `checkpoint-b-deliverable-1-revision-1.txt` | 152 | `c440cd703cf3fc70b8654ffa3653a70a1eac719f668f376e870f0b01e17a420f` |
| `checkpoint-b-deliverable-1-revision-2.txt` | 154 | `023ae19a0af1f7a5361c117b34e786167abca6bff82aac2a04d00f06cc9bec6b` |

- PROVIDER selected the first file on the DELIVERABLE-1 form and submitted revision 1. The submit operation persisted once; the UI reported `Submission recorded.` The accepted final report links the correct first file to revision 1 as `text/plain, 152 bytes`. Both CLIENT and PROVIDER opened the signed download through the actual production application and saved the returned plaintext bytes independently. PowerShell `Get-FileHash -Algorithm SHA256` confirmed both saved files matched the original exact digest and byte count. The CLIENT Network panel showed signing preflight 204 and authenticated GET 200.
- PROVIDER attached the second file during the authorized revision-2 resubmission. The CLIENT opened it before accepting the work, saved the returned bytes and independently verified the 154-byte SHA-256 match. The final reports preserve two distinct file associations and sizes. Historical revision-one content was also retrieved successfully after payment settlement.
- The separate signed-URL expiry check requires a distinct freshly issued link kept unused until after 60 seconds. The actual UI opens the signed link immediately. The browser's built-in replay initially used cross-origin `credentials: include` and failed preflight; the ordinary application GET returned 200. A browser self-XSS paste warning prevented automated text entry in the replay editor. The operator manually changed the generated credential option to `same-origin`. The next replay failed on the copied browser-specific `cache-control` request header. After removing the generated browser-added headers by ordinary editor selection, the exact authenticated read-only signing GET completed HTTP 200 in the Network panel, initiated by the Console with no application download callback or object navigation. Its response body was unavailable in the Network accessibility editor. The operator was asked to read the returned response object locally without requesting or opening the signed object. No signed URL is persisted in this report. One transient signed URL was inadvertently included in a computer-use window-title/focus diagnostic during the early download; it was scoped to the synthetic object and short-lived. Subsequent diagnostics redacted signed URLs before output.
- On resumption, public Render liveness and readiness were 200 with the exact production CORS origin. A stale browser fetch failed; a normal page reload restored CLIENT revision 9 and the confirmed record. A temporary debugger breakpoint on the deployed `window.open(t.url, ...)` statement then paused immediately after the authenticated signing response. The first paused test waited 88 seconds; the browser suppressed its delayed popup, so that attempt did not establish Storage rejection. No popup or browser security settings were changed.
- A second fresh signing operation paused at the same pre-navigation statement. The local response declared `expires_in_seconds: 60`. The signed token's publicly encoded issuance and expiry claims were compared in memory (60-second difference, newly issued, expected private Storage path), with no signed URL in any browser tab. The breakpoint remained paused past expiry; the exact distinct URL was first navigated to explicitly in a new tab **101 seconds after issuance (41 seconds after expiry)**. Storage returned structured status code `400`, `InvalidJWT`, with message `"exp" claim timestamp check failed`. No synthetic evidence content was returned. The response body supplied the status code; the HTTP transport status was not separately captured. The expiry assertion passed without relying on a cached download or previously used link. The temporary breakpoint and result tab were removed, the original application resumed, DevTools closed and the in-memory URL cleared. CLIENT still showed ACTIVE revision 9, first obligation complete with confirmed payment, and second obligation pending.

## 07 · Submission, revision and review — PASS

| UTC, 21 December | Actor | Observed transition / result |
|---|---|---|
| 06:46 | PROVIDER | DELIVERABLE-1 PENDING → SUBMITTED, revision 1 and one evidence association |
| 06:52 | CLIENT | SUBMITTED → REVISION_REQUESTED; exact synthetic reason retained |
| 06:54 | PROVIDER | REVISION_REQUESTED → SUBMITTED, revision 2 and second evidence association; revision 1 retained |
| 06:55 | CLIENT | SUBMITTED → ACCEPTED, revision 2 accepted; revision 1 review and both evidence files remain visible |

The revision reason was `Synthetic review: please clarify the responsive homepage preview and attach updated delivery evidence.` Both isolated profiles observed the shared history. The PROVIDER had no CLIENT review controls, and CLIENT could review only the current undecided revision. After acceptance the review actions disappeared and CLIENT's report-payment form became eligible for DELIVERABLE-1. DELIVERABLE-2 stayed pending with its original date and no execution history. Direct wrong-role API mutations were not attempted; this row verifies observed role-specific UI and legitimate operations.

## 08 · Simulated payment report and confirmation — PASS

| UTC, 21 December | Actor | Observed result |
|---|---|---|
| 06:55 | CLIENT | One reported payment for 800000 INR paise with synthetic reference `SYNTHETIC-CHECKPOINT-B-DELIVERABLE-1-NO-MONEY-TRANSFER` |
| Before confirmation | Both independently opened authenticated reports | One `REPORTED` record, approved first amount 8000.00 INR, confirmed 0.00 INR; second amount 12000.00 INR, confirmed 0.00 INR; same V1 hash |
| 06:57 | PROVIDER | Confirmed once through the role-appropriate control; same payment record now CONFIRMED |
| After reload | CLIENT and PROVIDER | Independent fresh printable report bodies matched exactly; one confirmed payment for 800000 paise, original terms, both submissions, both evidence associations and approval history retained |

CLIENT had no Confirm or Dispute control for the reported payment. PROVIDER had Confirm and Dispute controls and no payment reporting form; Confirm was selected once. Both showed one payment-reported and one payment-confirmed audit event for the same record, and the controls disappeared once confirmed. DELIVERABLE-1's fully paid report-payment control also disappeared. No actual financial transaction occurred.

## Final reconciliation

| Obligation | Contract amount (paise) | UTC deadline | Persisted state | Confirmed (paise) | Submissions / evidence / payments |
|---|---:|---|---|---:|---|
| DELIVERABLE-1 | 800000 | 2026-12-31T12:00:00Z | ACCEPTED (UI Complete) | 800000 | 2 / 2 / 1 confirmed |
| DELIVERABLE-2 | 1200000 | 2027-01-15T12:00:00Z | PENDING | 0 | 0 / 0 / 0 |
| Total | 2000000 | | | 800000 | 2 / 2 / 1 |

After reload, both member views displayed ACTIVE agreement revision 9, matching historical version and role-specific state. The fresh reports' active hash matched the pre-execution report exactly and retained the original approval events and zero closure votes. The second untouched obligation is preserved for the next separately authorized amendment checkpoint. The original full UTC instants and approved hash were verified in R7; this run rechecked the rendered UTC deadlines and original hash. Neither an amendment nor closure vote was initiated. No unrelated fixture, database, configuration, service-log or deployment activity was performed.

## Verification boundaries and next gate

The exact application mutation response codes were not captured; each recorded operation was verified through the actual UI success state, independently refreshed member history and report reconciliation. The scoped read-only evidence GET status was captured. The broader matrix 12 wrong-role mutation and outsider/Storage fixture checks, private-workspace and hosted terminal-state mutation checks remain deferred. All scoped B assertions, including the signed-link first-use expiry test, passed. Stop at B; no C amendment or additional writes are authorized.

Model family GPT-6, exact variant and reasoning effort unavailable. Tools used Git, PowerShell, `@oai/sky` computer-use skill with Edge and Chrome Incognito, and the scoped DevTools Network interface. No local suites or inference were run. The R7 release identity and post-merge CI remain the release evidence.
