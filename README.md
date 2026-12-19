# PromiseLedger

Freelance projects often scatter the agreed scope, delivery evidence and payment commitments across messages and files. PromiseLedger gives the client and provider one shared agreement and an auditable record of what each party approved, delivered and confirmed.

## What it does

- Create an agreement in either party role, invite the other party by confirmed email, and approve the same immutable version and content hash.
- Track obligations, evidence, revisions, payment records and corrections. Both parties approve amendments and vote on closure. The dashboard derives overdue flags from deadlines, reviews and confirmed payments.
- Review an activity timeline and download a printable HTML report with browser PDF export.
- Draft manually or use optional AI suggestions from a private TXT/PDF excerpt or requirements brief. Local Ollama is development-only. Gemini and OpenAI use requester-owned keys, provider-specific bilateral consent and exact dispatch confirmation. Users choose what to share and what to copy into the agreement.

## Try the synthetic two-party demo

1. Sign in to two approved synthetic accounts in separate browser profiles. As CLIENT, create an agreement for a sample catalogue, set a deliverable and invite the PROVIDER using the copied link.
2. In the second profile, sign in with the invited confirmed email and join. Review or revise the draft, propose it, then approve the same version from both profiles.
3. As PROVIDER, attach synthetic evidence and submit the work. As CLIENT, accept it and record the agreed payment. As PROVIDER, confirm receipt. Open the activity and report as either party.
4. To try an access denial, open the agreement as an unrelated synthetic account. To try AI, use the [local setup](docs/development.md#local-ai-and-pdf-setup) and review suggestions before copying them.

Use synthetic agreements and evidence. The app records payment confirmations and does not move money or offer escrow. Real-customer use remains gated on privacy and retention review.

## Architecture and local setup

A Next.js and TypeScript frontend calls a Go modular-monolith REST API. Supabase provides Auth, PostgreSQL and private Storage. The API checks membership and party roles, applies deterministic state transitions and appends audit events in the same transactions as shared writes.

Follow the [development setup](docs/development.md) for Go 1.26.12+, Node.js 22.18+, PowerShell commands, environment templates and the approved synthetic Supabase connection. Local development still uses hosted Supabase. Docker PostgreSQL is available for isolated database regression and migration rehearsal.

## Testing

From `backend/`, run `go test ./...`, `go vet ./...` and `go build ./...`. Integration tests require a disposable `TEST_DATABASE_URL` and skip when the dedicated test connection is absent. From `frontend/`, run `npm ci`, `npm run lint`, `npm run typecheck` and `npm run test`. Set the public HTTPS build variables before `npm run build`. For diagrams and repository scanning, use `npm run validate --prefix tools/mermaid` after installing its pinned dependencies, and `node scripts/check-secrets.mjs`. [Exact commands and safety boundaries](docs/development.md)

## Deployment status

The operator confirmed the synthetic hosted Render and Vercel services at revision `38ab3706c35fa4443b6fcb3dc0ff6719fdd3e82b`. R3 verified UTC proposal and bilateral agreement activation, then checkpoint A stopped on a role-control defect. R5 corrected the frontend execution controls and backend terminal payment-correction authorization locally. The release candidate awaits separate merge and deployment authorization, followed by read-only hosted checkpoint A verification. Checkpoint B stays gated. The approved manual-first provider configuration remains in force. Real-user privacy, independent recovery, TLS and SMTP verification, live provider and broader evidence-publication gates remain documented in the verification records. [R3 hosted evidence](evidence/phase-6/two-party-workflow-checkpoint-a.md) · [R5 local remediation](evidence/phase-6/targeted-security-execution-remediation.md) · [Deployment gates](docs/deployment.md#phase-6-checklist-and-rollback)

## Documentation

| Document | Contents |
|---|---|
| [Product requirements](docs/product-requirements.md) | Scope, acceptance criteria and exclusions |
| [Architecture](docs/architecture.md) | Components, transaction boundaries and ADRs |
| [Database design](docs/database-design.md) | Schema, migrations, ERDs and invariants |
| [API reference](docs/api-reference.md) | Registered routes and request contracts |
| [Workflows](docs/workflows.md) | Agreement lifecycle and sequence diagrams |
| [AI governance](docs/ai-governance.md) | Grounding, consent, private history and sharing |
| [Security](docs/security.md) | Authorization, Storage and release verification |
| [Development](docs/development.md) | Setup, tests and builds |
| [Deployment](docs/deployment.md) | Operator checklist, configuration and rollback |
| [Hackathon evidence index](evidence/README.md) | Development chronology, decisions, results and limits |
