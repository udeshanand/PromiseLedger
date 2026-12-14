# Agreement workflows
Foundation v1.2 describes a single agreement shared by one CLIENT and one PROVIDER. Either can create the agreement, choose their role and invite the other verified email. Both approve the same immutable version before work becomes active.
## Invitation and approval

The creator shares an expiring `/invites#token=…` link. The recipient signs in with the invited confirmed email and explicitly redeems the link. Only the fragment contains the raw token until the authenticated browser posts it in the redemption body. A consumed invitation cannot add a second membership. A matching authenticated idempotent retry returns the original result.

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
 F->>A: Propose the reviewed draft
 C->>A: Approve exact version and hash
 F->>A: Approve exact version and hash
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
 A->>A: Confirm exact preview and verify ownership and any cloud grants
 A->>L: Schema constrained extraction
 L-->>A: Candidate JSON
 A->>A: Reconstruct source-backed fields and validate citations
 alt Valid candidate
 A-->>U: Editable suggestions
 else Timeout or invalid
 A-->>U: Manual entry fallback
 end
 U->>A: Copy selected values and save the reviewed draft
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
 Active --> Completed: all obligations settled and both close
 Active --> Active: approved amendment
 Completed --> [*]
```
Implemented agreement transitions are shown above. `CANCELLED` and `TERMINATED` are reserved schema states without API workflows. An amendment leaves the active version in force until both members approve its exact hash. Its proposer may withdraw it while open. Payment disputes stay on payment records.
## Obligation states

```mermaid
stateDiagram-v2
 [*] --> Pending
 Pending --> Submitted
 Submitted --> Accepted
 Submitted --> RevisionRequested
 RevisionRequested --> Submitted
 Pending --> Superseded: approved removal before activity
```
Overdue is a computed risk flag. Disputed payments remain historical records. A linked replacement can be approved and then confirmed separately.
## Activity and risk
```mermaid
flowchart TD
 A[Read active baseline] --> B[Read obligations and confirmed payments]
 B --> C{Deadline passed and obligation unmet?}
 C -->|Yes| D[Explain overdue flag]
 C -->|No| E[No overdue flag]
 D --> F[Shared dashboard and report]
 E --> F
```

## AI processing and consent

Manual editing is available throughout. For external processing, both parties independently grant permission for the selected provider and the requester confirms the exact normalized source. The provider receives only that approved excerpt. [Provider consent sequence](ai-governance.md#provider-consent-sequence)

## Creation, amendment, correction and evidence transactions

```mermaid
sequenceDiagram
 participant M as Creator member
 participant A as API
 participant D as Database
 participant C as Counterparty
 M->>A: Create agreement with own CLIENT/PROVIDER role
 A->>D: Create draft and derive opposite vacant role
 M->>A: Invite verified email
 A->>D: Store token digest and expiry
 A-->>M: Return fragment link with the same token on replay
 M-->>C: Share copied invite link
 C->>A: Redeem while authenticated and email verified
 A->>D: Lock agreement then invite and verify vacancy and non-self
 A->>D: Atomically consume invite and add membership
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
 U->>A: Upload evidence as provider or private document as a member
 A->>S: Store private object and immutable metadata/hash
 U->>A: Request download
 A->>A: Check membership and require uploader ownership for private originals
 A->>S: Sign object URL with 60s TTL
 S-->>A: Signed attachment URL
 A-->>U: Authorized URL
 Note over U,S: Issued URL remains usable until expiry
```


```mermaid
stateDiagram-v2
 [*] --> REPORTED
 REPORTED --> CONFIRMED: provider confirms
 REPORTED --> DISPUTED: provider disputes
 [*] --> PENDING_CORRECTION_APPROVAL: new record linked to disputed original
 PENDING_CORRECTION_APPROVAL --> REPORTED: both approve exact replacement
 CONFIRMED --> [*]
```

## Workflow trust boundaries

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
 subgraph DataBoundary[Data services]
  D[(PostgreSQL and release-gated restricted runtime)]
  S[Private object storage]
 end
 subgraph External[External processors]
  X[Consented Gemini/OpenAI]
  O[Local Ollama only in local mode]
 end
 B --> N --> G --> Q
 U --> G
 G --> P
 P -->|Reviewed draft through the editor| G
 Q --> D
 G --> S
 P -->|only after both consents and requester confirmation| X
 P -->|local deployment only| O
```
