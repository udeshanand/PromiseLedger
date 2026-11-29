# Workflow and sequence diagrams
**Baseline:** Foundation v1.2. Mermaid source and rendering results are recorded in `evidence/phase-1/mermaid-validation.md`.
## Invitation and approval
```mermaid
sequenceDiagram
 participant C as Client
 participant A as API
 participant D as Database
 participant F as Freelancer
 C->>A: Create draft and invite
 A->>D: Store draft and token digest
 A-->>C: Expiring invite link
 C-->>F: Share link
 F->>A: Authenticate and redeem
 A->>D: Verify email, consume token, add membership
 F->>A: Propose version 2
 C->>A: Approve version 2 and hash
 F->>A: Approve version 2 and hash
 A->>D: Lock agreement, verify approvals, activate obligations
 A-->>F: Active agreement
```
## AI extraction
```mermaid
sequenceDiagram
 participant U as User
 participant A as API
 participant P as Parser
 participant L as Selected AI provider
 U->>A: Upload document
 A->>P: Validate and extract bounded text
 P-->>A: Text and source offsets
 A->>A: Check membership, provider and consent
 A->>L: Schema constrained extraction
 L-->>A: Candidate JSON
 A->>A: Validate fields and source quotes
 alt Valid candidate
 A-->>U: Editable suggestions
 else Timeout or invalid
 A-->>U: Manual entry fallback
 end
 U->>A: Save reviewed draft
```
## Delivery and payment
```mermaid
sequenceDiagram
 participant F as Freelancer
 participant A as API
 participant C as Client
 F->>A: Submit evidence
 C->>A: Review and accept submission
 A->>A: Mark obligation accepted
 C->>A: Record payment with reference
 F->>A: Confirm payment
 A->>A: Update confirmed balance and audit
```
## Agreement states
```mermaid
stateDiagram-v2
 [*] --> Draft
 Draft --> Negotiating: invite redeemed
 Negotiating --> Active: both approve same version
 Negotiating --> Cancelled: withdraw before activation
 Active --> Completed: all obligations settled and both close
 Active --> Terminated: mutual termination
 Active --> Active: approved amendment
 Completed --> [*]
 Cancelled --> [*]
 Terminated --> [*]
```
Amendment state is independent: proposed → approved/rejected/withdrawn. Active baseline stays active during review. Dispute is an independent flag/record, not a replacement for agreement state.
## Obligation states
```mermaid
stateDiagram-v2
 [*] --> Pending
 Pending --> Submitted
 Submitted --> Accepted
 Submitted --> RevisionRequested
 RevisionRequested --> Submitted
```
Overdue is computed, not a state. Payment states: reported → confirmed or disputed; disputed → resolved via a new corrective record, never deletion.
## Activity / risk
```mermaid
flowchart TD
 A[Read active baseline] --> B[Read obligations and confirmed payments]
 B --> C{Deadline passed and obligation unmet?}
 C -->|Yes| D[Explain overdue flag]
 C -->|No| E[No overdue flag]
 D --> F[Shared dashboard and report]
 E --> F
```

## BYOK execution sequence
```mermaid
sequenceDiagram
 participant U as Requesting member
 participant A as Go API
 participant D as PostgreSQL
 participant P as Selected cloud provider
 U->>A: AI operation, provider, model, request-only key
 A->>D: Verify membership and bilateral consent
 alt Authorized and consented
 A->>P: HTTPS minimized content with requester key
 P-->>A: Candidate output or error
 A->>A: Validate and discard request key
 A->>D: Store sanitized run metadata
 A-->>U: Private suggestion or manual fallback
 else Not authorized or consent missing
 A-->>U: Deny without provider call
 end
```
## Provider selection activity
```mermaid
flowchart TD
 A[User requests AI] --> B{Selected mode}
 B -->|Disabled| M[Manual workflow]
 B -->|Ollama| L{Local deployment?}
 L -->|Yes| O[Local inference]
 L -->|No| M
 B -->|Cloud| C{Own key and bilateral consent?}
 C -->|No| M
 C -->|Yes| P[Fixed provider endpoint]
 O --> V[Validate suggestion]
 P --> V
 V --> H[Human review]
```
## Optional persistent credential sequence (P1)
```mermaid
sequenceDiagram
 participant U as User
 participant A as Credential service
 participant D as Private database
 U->>A: Opt in and submit key over HTTPS
 A->>A: Validate owner and encrypt with AES-256-GCM
 A->>D: Store ciphertext, nonce, key version and owner
 A-->>U: Masked metadata only
 U->>A: Request AI using own saved credential
 A->>D: Read owner-scoped ciphertext
 A->>A: Decrypt in memory and use fixed provider
 A-->>U: Validated suggestion
 U->>A: Delete credential
 A->>D: Remove credential and disable future use
```

## v1.2 creation, correction and evidence flows
```mermaid
sequenceDiagram
 participant M as Creator member
 participant A as API
 participant D as Database
 participant C as Counterparty
 M->>A: Create agreement with own CLIENT/PROVIDER role
 A->>D: Create draft and derive opposite vacant role
 M->>A: Invite verified email
 A->>D: Store token digest and expiry, then return raw token once
 M-->>C: Share copied invite link
 C->>A: Redeem while authenticated and email verified
 A->>D: Lock invite/agreement, validate vacancy and non-self, then consume + add membership atomically
```

```mermaid
sequenceDiagram
 participant U as Agreement member
 participant A as API
 participant D as Database
 U->>A: Propose amendment with expected revision and active parent
 A->>D: Lock agreement, reject if an open amendment exists, and store the immutable proposal
 U->>A: Approve exact version ID/hash
 A->>D: Record approval and verify both members approved the exact hash
 A->>D: Supersede only pending obligations with no activity, then update pointer/revision/audit atomically
 A-->>U: New active version
```

```mermaid
sequenceDiagram
 participant F as Provider
 participant A as API
 participant C as Client
 participant D as Database
 C->>A: Report payment
 A->>D: Store immutable REPORTED record
 F->>A: Confirm or dispute with idempotency key
 A->>D: Lock obligation, validate currency and confirmed cap, then append audit
 F->>A: Propose correction to disputed record
 A->>D: Create linked immutable replacement pending both approvals
 C->>A: Approve exact replacement amount/currency/hash
 F->>A: Approve exact replacement amount/currency/hash
 A->>D: Set replacement to REPORTED, while original remains DISPUTED
```

```mermaid
sequenceDiagram
 participant U as Member
 participant A as API
 participant S as Private storage
 U->>A: Upload document/evidence
 A->>S: Store private object and immutable metadata/hash
 U->>A: Request download
 A->>A: Recheck current agreement membership/role
 A->>S: Sign object URL with 60s TTL
 S-->>U: Redirect/download URL
 Note over U,S: Issued URL remains usable until expiry
```

```mermaid
sequenceDiagram
 participant M1 as Client member
 participant M2 as Provider member
 participant A as API
 participant D as Database
 M1->>A: Grant provider-specific agreement consent
 A->>D: Record M1 consent
 M2->>A: Independently grant same provider consent
 A->>D: Record M2 consent
 M1->>A: Select provider and inspect proposed payload
 M1->>A: Explicitly confirm external processing
 A->>D: Recheck membership and both active consents
 A->>A: Dispatch minimized payload
 M2->>A: Revoke consent
 A->>D: Record revocation and deny future dispatches
 Note over A,D: Data already transmitted cannot be recalled
```

```mermaid
stateDiagram-v2
 [*] --> REPORTED
 REPORTED --> CONFIRMED: provider confirms
 REPORTED --> DISPUTED: provider disputes
 DISPUTED --> PENDING_CORRECTION_APPROVAL: create linked replacement
 PENDING_CORRECTION_APPROVAL --> REPORTED: both approve exact replacement
 CONFIRMED --> [*]
```

```mermaid
flowchart LR
 subgraph Untrusted[User-controlled boundary]
  B[Browsers]
  U[Uploaded files and imported text]
 end
 subgraph PromiseLedger[Application trust boundary]
  N[Next.js UI]
  G[Go API: auth, membership, validation]
  Q[Deterministic domain services]
  P[Parser and AI output validator]
 end
 subgraph DataBoundary[Restricted data services]
  D[(PostgreSQL with restricted role/RLS)]
  S[Private object storage]
 end
 subgraph External[External processors]
  X[Consented Gemini/OpenAI]
  O[Local Ollama only in local mode]
 end
 B --> N --> G --> Q
 U --> G
 G --> P --> Q
 Q --> D
 G --> S
 P -->|only after both consents and requester confirmation| X
 P -->|local deployment only| O
```
