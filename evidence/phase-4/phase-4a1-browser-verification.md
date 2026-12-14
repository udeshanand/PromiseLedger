# Phase 4A.1 authenticated browser verification

**2026-12-10 · PHASE 4A COMPLETE — READY FOR 4B**

Verified with Microsoft Edge 158.0.4370.61 and Playwright Core 1.61.1. The Client, Provider and unrelated user used three independent browser contexts and signed in through the normal password form. Each context was checked at **1440 × 1000** and **390 × 844**. The [run results](phase-4a1-browser-results.json) and the [desktop](phase-4a1-browser-desktop.png) and [narrow](phase-4a1-browser-narrow.png) panel captures are from the successful run.

## Isolated setup

- Pulled `supabase/gotrue:v2.196.0` at digest `sha256:c0c25187a6b835e65a6f6e6c6b39d090e832d40e6de5186f2c038e0411944232`. The existing local PostgreSQL 17.12 container hosted separate synthetic Auth and ledger databases. Auth used its own login role, random signing key and auto-confirmed synthetic email accounts. A temporary loopback wrapper exposed the real Auth service at `/auth/v1` and served the ordinary PromiseLedger Go handler. The Go API verified each Auth-issued JWT and applied normal membership rules. [Supabase Auth self-hosting configuration](https://supabase.com/docs/guides/self-hosting/auth/config) · [Auth v2.196.0](https://github.com/supabase/auth/tree/v2.196.0)
- Auth, the enabled and disabled Go instances, and the development and production-mode Next.js instances listened on loopback. The browser runner allowed application requests only to those local endpoints. The production-mode build used the same local Auth and ledger API. Hosted services, existing environment files and product source were untouched.
- The first Auth migration required the standard `postgres` role, which the test cluster lacked. Added it as a no-login role. Signup then exposed a missing Auth schema search path. Applied the role-scoped `auth, public` path before migrating a fresh isolated Auth database, which passed health, signup and real password sign-in. An intermediate browser run expected logout to land only on the home page. The protected agreement correctly redirected to login, and the verification runner was corrected to check both valid destinations.
- The browser checkpoint began at HEAD `85380e65c770a6883212b2955b78aa98fa93d716` and index fingerprint `1ac0f1193ff0b46e723cc17be5929f41f98f7f8b`. Its sorted, 160-file worktree fingerprint inventory had SHA-256 `f4873f2846e8f9360c02ccc89bc17544b001eb367b024f04c74bf77eb14c197c`.

## Browser results

| Check | Observed result |
|---|---|
| Context and membership | A created two drafts through the dashboard. B redeemed the email-bound invitation for each in a separate context. The signed-in outsider saw neither draft in their dashboard and could not open the tested agreement. |
| Development-only panel | The draft panel appeared for both authorized members in the development build. The authenticated production build rendered the draft editor with the AI panel absent at both widths. Signed-out visits to the agreement redirected to login. |
| Authorized extraction | A and B each previewed and explicitly confirmed live Ollama extraction at both widths. Each preview made zero calls to Ollama. The runtime recorded one chat dispatch per confirmed run, and all four requests returned HTTP 200. |
| Outsider denial | Status, preview and run each returned 404 at both widths using the outsider's real local session. The denied run carried a current, unconsumed member preview ID. All six denied requests produced zero chat dispatches. |
| Exact source and rendering | The normalized preview and its SHA-256 matched the synthetic excerpt. Each response and citation bound the exact source ID and digest, and all 16 citations matched their Unicode scalar ranges and the rendered quotes. The review marker displayed. The result showed ₹225.50 and the UTC deadline of 2027-02-12 13:00. The accent, rupee sign and emoji rendered, and literal `<strong>` and `<em>` strings created no corresponding DOM elements. |
| Responsive layout | Viewport and document scroll widths matched at 1440 and 390 CSS pixels. The panel, source preview and rendered citation text stayed within the viewport with no horizontal clipping in either layout. |
| Selective copy and no automatic write | A copied only the description at 390 px. B copied only the amount at 1440 px. Other fields stayed blank and proposal stayed disabled on the unsaved drafts. All 15 database fingerprints matched before and after the AI and copy sequence. |
| Transient state | Switching agreements and returning cleared the excerpt, preview and suggestions. Signing out of A's context and signing in there as B showed the Provider role on the shared agreement with empty extraction state. |
| Disabled AI and bilateral approval | The browser used the real flag-disabled API instance for A and showed the unavailable message at both widths. A manually saved and proposed, then approved the exact displayed hash. The agreement remained inactive after that approval. B reviewed the same hash in the separate context and approved, activating the agreement and creating one obligation. The manual flow produced zero model dispatches. |

## Runtime and verification record

The browser used locally installed `qwen2.5:3b` on Ollama 0.40.19, with cloud features disabled. The first cold browser attempt returned `503 ai_timeout` at the existing deadline. The subsequent browser runs used a source-free preload of that model before opening the matrix. No application deadline changed. In the successful run, click-to-response times for the four real extractions were **7,136 ms**, **4,527 ms**, **4,709 ms** and **4,411 ms**. These browser observations are separate from the [labelled and natural-language benchmark](phase-4a1-live-verification.md#preliminary-extraction-benchmark).

Ran the browser matrix with `node backend/.phase4a1-browser/browser.cjs` using the temporary verification runner. The final command exited 0. `npm run build` passed with local Auth and API endpoints and served the authenticated production check. The earlier Phase 4A.1 Go and frontend regression results remain in the [live checkpoint report](phase-4a1-live-verification.md#commands-and-regression-results). This checkpoint changed evidence and status documentation only. The temporary runners were removed from the checkout. The test stack was stopped and the synthetic databases were retained in the dedicated local container.

`node scripts/check-secrets.mjs` and `git -c core.safecrlf=false diff --check` passed. HEAD and the index fingerprint matched the starting values. Every pre-existing working-tree file outside the three documentation edits matched its recorded SHA-256.

The 12-second deadline can still interrupt a cold first request on this workstation. Natural-language amount and date extraction remains limited as measured in the benchmark. Phase 3 hosted acceptance is open and hosted AI remains disabled. Phase 4B requires separate authorization. The exact Codex model and reasoning effort were unavailable.
