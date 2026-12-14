# Product requirements

Foundation v1.2 is the approved baseline for the synthetic hackathon MVP. The requirements below describe product scope and acceptance targets. See [the evidence index](../evidence/README.md) for verification status and [deployment](deployment.md) for open public release gates.
## Problem and audience
Freelance engagements scatter scope, payment commitments and delivery evidence across messages and files. Both parties lack a shared record of what was approved. Target small software engagements, not every contract category. Validate with 3–5 real users before expanding.
## Goals
One shared agreement, mutual approval, versioned obligations, delivery review, payment confirmation and neutral discrepancy reporting. Measure time to create an agreement, time to identify an overdue obligation, and extraction accuracy against labelled fixtures. Targets: draft in 5 minutes, identify overdue items in 30 seconds, no unauthorized state transitions in tests. Targets are not measured results.
## Scope and acceptance
| ID | Priority | Requirement / acceptance |
|---|---|---|
| R01 | P0 | Two independent authenticated accounts; invite bound to verified email, expires and is single-use; third account denied. |
| R02 | P0 | Create manual draft or import text-based PDF/TXT; original retained privately; extracted terms editable before approval. |
| R03 | P0 | Either party proposes a revision; compare fields; approvals bind same version; changed content requires fresh approvals. |
| R04 | P0 | Activate only after both approve; create obligations once, transactionally. |
| R05 | P0 | Freelancer submits evidence; client accepts or requests revision with reason; retain submission history. |
| R06 | P0 | Client records payment; freelancer confirms or disputes; pending records not counted as confirmed. |
| R07 | P0 | Both can propose amendments; active baseline remains until mutual approval; completed obligations cannot be silently rewritten. |
| R08 | P0 | Deterministic overdue delivery, review and payment flags; explain rule and source record. |
| R09 | P0 | Shared activity timeline and downloadable printable report with version, approvals, evidence and balances. |
| R10 | P0 | Local Ollama or user-owned Gemini/OpenAI draft/extraction with source citations and manual fallback; no automatic approval. |
| R11 | P1 | Scope comparison, WhatsApp TXT import, in-app reminders and dispute notes. |
| R12 | P2 | GitHub/Drive integrations, duplicate agreement matching, formal e-signatures and payment reconciliation. |
## Exclusions
No escrow, payment movement, legal adjudication, marketplace, live chat, mobile native app, OCR or public document search. No automatic cross-account matching in MVP. No claim of legally certified signatures.
## UX
Dashboard lists memberships; create/import wizard; invite screen; version comparison; shared agreement tabs (overview, obligations, evidence, payments, activity); report view. Loading, empty, forbidden, expired invite and AI unavailable states required. Counterparty can join via copied link without email delivery integration. Both dashboards read the same records.
## Demo
Synthetic INR 50,000 software contract, four milestones. Client invites freelancer; freelancer proposes extension; both approve; submit and accept evidence; record and confirm advance; show overdue payment and unapproved scope request; export report. Use two browser sessions and a third unauthorized account for negative test.

## AI settings and hosted experience
| ID | Priority | Requirement / acceptance |
|---|---|---|
| R13 | P0 | Each user selects disabled, local Ollama (local mode only), Gemini or OpenAI; request-only key; connection test; no counterparty key use. |
| R14 | P0 | Both parties consent to external processing per agreement/provider; requester confirms payload; revocation blocks future calls. AI output private until explicitly shared as a suggestion. |
| R15 | P1 | Opt-in encrypted credential storage, masked metadata, replacement and deletion; no secret retrieval UI. |
| R16 | P0 | Hosted HTTPS demo, two independent sessions, manual mode without credentials, documented local AI release. |
| R17 | P0 | AI execution history with provider/model/status/latency and available token counts; no keys or raw prompts in telemetry. |
Personal mode, provider consent and requester-only history are available in the private workspace when configured. Scope comparison remains P1. No automatic external calls or platform-funded fallback.

## v1.2 accepted clarifications
Either party may create an agreement and selects CLIENT or PROVIDER at creation; the backend derives the counterparty role. Exactly one member per party role and one role per user per agreement. Self-invites, duplicate memberships, role transfer and counterparty replacement are prohibited in P0. Pending invitations may be revoked and reissued.

Payment corrections are linked replacement records, explicitly approved by both parties; prior disputed/superseded records remain immutable and auditable. General dispute notes/management remain P1. All documents/evidence are private; authorized downloads use signed URLs valid for 60 seconds, which remain usable until expiry. P0 reports are downloadable printable HTML with browser-based PDF export; dedicated PDF rendering is optional. Reports exclude credentials, private AI output and unrelated personal data.

Hackathon demo data must be synthetic and users must be told the hosted service is a demonstration. The foundation permits owner deletion of unapproved drafts and archival of completed agreements as policy. The current API implements owner deletion of unreferenced private imports. Approved versions and referenced evidence cannot be unilaterally deleted. See the [retention and deletion policy](security.md#privacy-retention-and-deletion-policy-hackathon) for account deletion and shared-record integrity. Real-customer onboarding is gated on privacy/retention review; no compliance or production-readiness claim is made.
