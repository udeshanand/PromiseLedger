# Codex evidence pack plan

**Historical record.** Status, commands and decisions reflect the original phase. Current contracts are linked from the [evidence index](../README.md).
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
## Traceability
The expanded requirement-to-verification matrix is maintained in `evidence/traceability-matrix.md`. Phase 1 checks and blockers are recorded under `evidence/phase-1/`; that evidence does not claim full product workflow coverage.
## Submission narrative
Show real two-party flow, AI extraction with source evidence, fallback, unauthorized access denial, actual CI result and model-effort tradeoff. No fabricated scoring prediction. Public repository must contain AGENTS.md, commit history and evidence index. Verify official form and rules before submission.

## v1.1 evidence extensions
R13→T16,T18,T19,T24; R14→T17,T23; R15→T22; R16→T20,T21; R17→T16,T24. Capture provider adapter decision, consent denial, real Ollama benchmark, cloud connectivity if key available, sanitized error tests, hosted HTTPS smoke test, deployment logs and CI run links. Record cold start observations and actual release URL only after deployment. Never capture credentials in screenshots or transcripts. All new requirements remain NOT STARTED.

Phase 0 history is under `evidence/phase-0/`; Phase 1 work is under `evidence/phase-1/`. Record unavailable model/effort as UNKNOWN; do not infer hidden runtime metadata. Record commands and actual outcomes. The Phase 1 public Auth metadata check is read-only and is not user-authentication or database connectivity evidence. No migration, CI, Storage, browser or inference result is claimed unless directly observed.
