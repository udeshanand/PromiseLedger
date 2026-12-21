# Phase 6B.3 combined hosted acceptance — Checkpoint C, D and terminal security

**21 December 2026 · FAILED — REMEDIATION REQUIRED**

The operator authorized the combined C/D/terminal run using the existing A-PRIMARY CLIENT and PROVIDER sessions. The operator approved extending DELIVERABLE-2 to `2027-01-22T12:00:00Z`, with its 1200000 paise amount and all other terms preserved. The operator also directed that A-PRIMARY remain ACTIVE after C until matrix item 13 (private workspace) is separately authorized. Checkpoints A and B remain passed within their recorded scope. C stopped on a mandatory visibility and approval-control failure. D and terminal-state tests are NOT RUN.

## Release and preflight

- Approved release `6a3198bb9176e8e1a6bd27d5816e9987b664389a`, tree `57ed82f730a486fc19b51ba7f6446fb1419e6cbe`. `git rev-parse '6a3198bb^{tree}'` matched. Deployment identity is carried forward from [R7 exact-release verification](post-deployment-checkpoint-a.md) and B; no dashboard inspection or independent new deployment metadata check occurred.
- One public PowerShell `Invoke-WebRequest` preflight was attempted in the sandbox, which returned DNS errors. The authorized network-enabled retry returned liveness 200, readiness 200, signed-out `/api/v1/me` 401, production-origin preflight 204 with the exact Vercel origin, and frontend HTTPS 200.
- Existing Edge CLIENT and Chrome Incognito PROVIDER profiles showed the same A-PRIMARY, ACTIVE revision 9, completed first obligation and confirmed ₹8,000 payment, pending second obligation, original UTC deadlines and correct role-specific submission controls. Both synthetic evidence associations remained visible. The demo notice was present. No new authentication or account operations were needed.

## Checkpoint C — assertion results

| Assertion | Result | Observed evidence |
|---|---|---|
| Authorized PROVIDER amendment creation | PASS | At 09:24 UTC PROVIDER proposed the amendment once. The editor showed 800000 and 1200000 paise, original first deadline, and the approved new second deadline. Success message and one new `amendment.proposed` event appeared. Fresh reports and both detail views establish persisted revision 10. Mutation transport status was not captured. |
| Member visibility and exact persisted comparison | **FAIL** | After proposal and independent reloads, both roles still displayed `Propose amendment`, lacked the proposed amendment, change comparison, exact-amendment approval, and withdrawal controls. Both reports separately show V2 AMENDMENT PROPOSED. |
| Active baseline unchanged at proposal | PASS | V1 INITIAL ACTIVE remains the active version. DELIVERABLE-2 remains PENDING at 15 January 2027 12:00 UTC, and no second-obligation execution history appeared. |
| Unilateral approval leaves V1 active | NOT RUN | Required approval control unavailable. |
| Bilateral approval activates once; eligible pending obligation updated | NOT RUN | Gate stopped before approval. |
| Version identity and immutable hash | PARTIAL | Both reports contain two distinct identical-across-profiles SHA-256 values and the same active V1. Exact V2 persisted term comparison, canonical recalculation and post-approval immutability are unverified. |
| Original execution, payment, evidence and approvals preserved | PASS at proposal | Both reports agree on two original V1 approval events and two historical first-obligation revisions (revision requested, then accepted), file associations of 152 and 154 bytes, and one confirmed 800000-paise record. Post-activation history is NOT RUN. |
| Unauthorized, stale, duplicate mutations rejected without state change | NOT RUN | No negative mutation or repeat proposal made after mandatory failure. |
| Both member reports consistent | PASS at proposal | Fresh printable report document text matched exactly in memory, including both version hashes, obligations, payment, evidence and activity. No unredacted report retained. |

### Defect and remediation scope

**RSK-33 — persisted amendment invisible to lifecycle controls.** The deployed source at the approved SHA explains the observed mismatch: `backend/internal/platform/agreement_lifecycle.go` function `readVersions` restricts the member versions query to `change_type='INITIAL'`. The execution panel in `frontend/src/components/agreement-execution-panel.tsx` consumes `/agreements/{id}/versions` to resolve the active and open proposed versions; therefore V2 never reaches its proposal comparison or approval controls. The report uses an independent history query and shows the amendment. The UI also wrongly offers another proposal while V2 exists. No duplicate proposal was attempted, so server-side duplicate rejection has not been established here.

The required remediation is to expose authorized amendment versions and their exact terms, parent, hash and approvals through the member read contract used by execution, while retaining existing initial-negotiation mutation restrictions and member authorization. Add focused actual-handler and frontend integration regression coverage for initial and amendment version visibility, exact bilateral approval, existing open amendment controls, amended active-version resolution and immutable history. Verify the corrected release against the existing V2 proposal before any new mutation. Source changes and release actions require separate authorization.

## Initial and final state

| Item | Initial | Final observed |
|---|---|---|
| Agreement | ACTIVE revision 9 | ACTIVE revision 10 |
| V1 | INITIAL ACTIVE | INITIAL ACTIVE |
| V2 | Absent | AMENDMENT PROPOSED, one proposal event |
| DELIVERABLE-1 | Accepted, two submissions/evidence associations | Same, ₹8,000 confirmed |
| DELIVERABLE-2 | Pending, 1200000 paise, `2027-01-15T12:00:00Z` | Same effective terms; proposed editor deadline `2027-01-22T12:00:00Z` awaits exact persisted-term review |
| Closure | Zero votes | Zero votes |

The privately compared full report hashes matched between CLIENT and PROVIDER. Abbreviated V1 hash `d7c9cbce61dd…48a1f9bb`, V2 hash `9e7fb7d28efb…2c090779`. V1 is still effective, and the proposed V2 hash is distinct. Exact V2 approval and activation remain unverified.

| Financial reconciliation | Agreed paise | Confirmed paise | Remaining paise |
|---|---:|---:|---:|
| DELIVERABLE-1 | 800000 | 800000 | 0 |
| DELIVERABLE-2 | 1200000 | 0 | 1200000 |
| Total | 2000000 | 800000 | 1200000 |

One confirmed simulated payment remains, with no payment mutation in C. No money moved.

## Checkpoint D and hosted terminal-state verification

Gate C failed. All completion, second payment, premature closure API rejection, unilateral and bilateral closure, final report/print preview and exact-once closure assertions are **NOT RUN**. All terminal-state backend mutation denials, wrong-role API submission, terminal UI controls, persisted-state equality, terminal historical reads and repeated closure denials are **NOT RUN**. At the active baseline, CLIENT lacked submission controls, PROVIDER saw the eligible second-obligation form, and both showed a disabled closure control. These are active-state UI observations only. No negative mutation was attempted. R5 local security evidence remains applicable as local evidence; hosted RSK-32 stays open.

## Remaining risks, submission requirements and stop boundary

- Preserve A-PRIMARY revision 10 and its single proposed V2. Resume C from review and approval after the authorized fix and release. Do not create another proposal. Before D closure, comply with the operator's instruction to complete separately authorized matrix 13 on A-PRIMARY while active.
- Remaining live wrong-role, stale and duplicate mutation coverage, closure and terminal-state security, nonmember Storage, private AI import/isolation and conditional sharing remain tracked in the [verification backlog](../final-verification-backlog.md). Live Gemini/OpenAI BYOK and repository-publication/real-user gates remain separate. The second independent signup callback, full-service recovery and privacy/retention review retain their documented limitations.
- Final hackathon readiness requires resolving C/D and terminal checks, reviewing the evidence and traceability against the acceptance matrix, confirming official eligibility/cutoff and submission form, preparing the synthetic two-party demonstration and AI/manual-fallback narrative and reviewing public repository material under the publication hold. [Evidence pack plan](../planning/evidence-pack-plan.md)
- One accessibility diagnostic returned historical expired signed-link tab titles from the prior B session before output filtering was tightened. Subsequent output excluded signed links and raw account identifiers; no URL or credential was saved in the repository. The links were previously expired and concerned synthetic evidence only.

Model family GPT-6; exact variant and reasoning effort unavailable. Tools: Git, PowerShell, computer-use skill (`@oai/sky`), Edge and Chrome Incognito. No local suite was rerun, no inference was called. No code, migrations, settings, dashboard, logs, commit, push, deployment or submission changes were made. Documentation changes in this run: this report, README, evidence index, verification backlog, risk register, model usage log and acceptance-plan status. Existing unrelated dirty files were preserved.
