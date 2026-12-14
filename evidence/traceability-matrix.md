# Requirements-to-verification traceability

Phase 0 requirements remain the product requirements. Phase 1 implements reusable foundations only; passing utility tests do not mean that a corresponding product workflow is complete.

| Requirement | Verification | Phase 1 implementation/evidence | Status |
|---|---|---|---|
| R01 membership/invitations | T01–T03; real PostgreSQL RLS integration | Agreement-scoped authorization helper and RLS policy; helper unit tests pass. Invitation redemption is not implemented. PostgreSQL RLS test is present but skipped locally without `TEST_DATABASE_URL`. | PARTIAL; live DB blocked |
| R02 manual/import draft | T04 parser and workflow tests | Not implemented in Phase 1. | DEFERRED |
| R03 version/hash | T05, canonical fixtures | JCS+NFC SHA-256 helper and tests pass; version workflow not implemented. | FOUNDATION TESTS PASS; workflow deferred |
| R04 dual activation | T06 concurrent approvals | Version/approval schema constraints and immutable state trigger written; no approval endpoint. | MIGRATION NOT LIVE-VERIFIED; workflow deferred |
| R05 evidence review | T07, upload/download access tests | Private object-store adapter, membership-aware upload/download helper, path/type/size/content validation and unit tests. No route or live Storage project check. | FOUNDATION UNIT TESTS PASS; live Storage blocked |
| R06 payment/correction | T08 + correction/idempotency integration | State/role/currency/total/correction guards written in migration; no payment route. | MIGRATION NOT LIVE-VERIFIED; workflow deferred |
| R07 amendments | T09 concurrency/superseded rows | Version/term/obligation schema constraints only; amendment service not implemented. | DEFERRED |
| R08 overdue risk | T10 boundary-time | Not implemented. | DEFERRED |
| R09 printable report | T11 privacy | Not implemented. | DEFERRED |
| R10 manual/local AI | T04,T12,T24 | AI routes/providers not implemented. Ollama 0.40.19 loopback responds; no model installed, so inference is blocked. | BLOCKED FOR FEASIBILITY |
| R11–R12 P1 features | Future test planning | Remain deferred. | DEFERRED |
| R13 provider choice/request-only keys | T16,T18,T19,T24 | Configuration fields only; no AI provider execution. | DEFERRED TO AI PHASE |
| R14 bilateral consent/artifact privacy | T17,T23 | Not implemented. | DEFERRED TO AI PHASE |
| R15 credential vault | T22 | Not implemented. | P1 DEFERRED |
| R16 hosted/manual | T20,T21 | CI and local config are documented; nothing deployed. | NOT DEPLOYED |
| R17 AI run history | T16,T24 | Not implemented. | DEFERRED TO AI PHASE |
| JWT/API authentication | Invalid, expired, wrong issuer/audience/signature tests | JWT verifier tests pass. Live public Auth/JWKS metadata check returned ES256; no sign-in test account used. | UNIT VERIFIED; user flow blocked |
| User profile isolation | T profile bootstrap/isolation integration | `/api/v1/me` implementation uses verified subject and transaction; database integration requires live PostgreSQL. | CODED; live DB/browser blocked |
| Audit chain | Hash/tamper test and concurrent append integration | JCS event hashing and verify utility tests pass; append uses transaction and agreement-row lock. No database append integration run. | UNIT VERIFIED; DB blocked |
| Idempotency | Replay/conflict/concurrency DB tests | Fingerprint utility test passes; database replay path is implemented but DB tests need PostgreSQL. | PARTIAL; DB blocked |
| CI | Hosted GitHub Actions run | Workflow file added; it has not run on GitHub. | CONFIGURED; NOT RUN |
| Mermaid | Validate/render each Mermaid block | Pinned Mermaid CLI validated and rendered all 22 blocks; details in `phase-1/mermaid-validation.md`. | VERIFIED LOCALLY; CI NOT RUN |

Full Phase 1 command and verification results are in `evidence/phase-1/`.

## Phase 4A evidence

| Requirement | Phase 4A verification |
|---|---|
| R01, R03, R04 | Authenticated agreement scope, unrelated-user rejection, in-flight membership recheck, normal manual save, immutable proposal and exact two-party approval through local PostgreSQL. |
| R02, R10 | Synthetic TXT preview, advisory field citations and manual fallback. PDF and private original import are outside 4A. Real model quality and latency are pending. |
| R13, R16 | Default-off, local development only. Loopback Ollama and a test-only fixture. No hosted provider or credential route. |
| R14, R15, R17 | Consent cutoff decision recorded for later cloud implementation. Persistent credentials, history and artifact sharing remain deferred. |

[Phase 4A commands and outcomes](phase-4/README.md)
