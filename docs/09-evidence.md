# Codex evidence pack plan
**Baseline:** Foundation v1.2. Lifecycle labels remain provisional unless verified against official event rules.
User-provided rubric: lifecycle 30, capability fit 25, model discipline 20, working result 15, originality 10. Exact intermediate lifecycle names not verified; provisional mapping Understand, Plan, Build, Test, Debug, Review, Deploy, Automate. Replace with official names once confirmed.
| Stage | Evidence to capture |
|---|---|
| Understand | interview notes, alternatives, problem selection and scope |
| Plan | architecture alternatives, ADRs, acceptance criteria |
| Build | small commits, agent task prompts, reviewed diffs |
| Test | actual commands, logs, failures and test IDs |
| Debug | reproduction, root cause, fix and regression test |
| Review | security review findings, accepted/rejected suggestions |
| Deploy | clean clone, release tag, run instructions and smoke test |
| Automate | CI workflows, repeatable checks and actual run results |
Use low effort for straightforward edits, medium for routine implementation, high for concurrency/security/architecture; choose actual available models and record why. Do not manufacture a bug or evidence. Record human decisions and agent mistakes. Store sanitized excerpts, not secrets or private transcripts.
## Log template
Date | stage | task ID | actual model | actual effort | reason | prompt reference | commit | tool/capability | result | verification | human decision | limitations.
## Traceability starter
R01→T01,T02,T03; R02→T04; R03→T05; R04→T06; R05→T07; R06→T08; R07→T09; R08→T10; R09→T11; R10→T04,T12. Add commit and evidence links during implementation. All status currently NOT STARTED.
## Submission narrative
Show real two-party flow, AI extraction with source evidence, fallback, unauthorized access denial, actual CI result and model-effort tradeoff. No fabricated scoring prediction. Public repository must contain AGENTS.md, commit history and evidence index. Verify official form and rules before submission.

## v1.1 evidence extensions
R13→T16,T18,T19,T24; R14→T17,T23; R15→T22; R16→T20,T21; R17→T16,T24. Capture provider adapter decision, consent denial, real Ollama benchmark, cloud connectivity if key available, sanitized error tests, hosted HTTPS smoke test, deployment logs and CI run links. Record cold start observations and actual release URL only after deployment. Never capture credentials in screenshots or transcripts. All new requirements remain NOT STARTED.

Phase 0 evidence files are under `evidence/`. Record unavailable model/effort as UNKNOWN; this report does not claim access to hidden runtime metadata. Record every command and its actual output/result. No inference, cloud connectivity, deployment, migration, Mermaid rendering or tests are claimed unless directly observed.
