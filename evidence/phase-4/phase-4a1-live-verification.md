# Phase 4A.1 live verification

**2026-12-10 · PHASE 4A COMPLETE — READY FOR 4B**

PromiseLedger returned validated results for ten confirmed synthetic requests through the real local Ollama runtime. Both agreement members received results. The unrelated signed user was denied, and all 15 database fingerprints matched before and after the live attempts. The follow-up passed authenticated browser verification with a separately authorized local Supabase Auth setup. Hosted AI stays disabled and Phase 3 hosted acceptance remains open. [Three-context browser verification](phase-4a1-browser-verification.md)

## Starting state

Branch `feature/phase-1-foundation`, HEAD `85380e65c770a6883212b2955b78aa98fa93d716`, Git index fingerprint `1ac0f1193ff0b46e723cc17be5929f41f98f7f8b`. The initial inventory contained 34 modified tracked files and 121 untracked files. Phases 2–4A were already present in the working tree. The final inventory contained 34 modified tracked files and 126 untracked files, with the same HEAD and index. No reset, stash, commit, or push was performed. The Phase 4A implementation report described its earlier empty model inventory and cloud-enabled state. The preflight for this checkpoint found the approved model already installed and cloud features disabled.

| Pre-verification file | SHA-256 |
|---|---|
| `backend/internal/ai/ollama.go` | `0796c560e11b562c77e38c57edcaa7fd597903fcbeb0b2130674e610fba48e88` |
| `backend/internal/ai/extraction.go` | `0060db2dba1526d10002b528e32ce0c0ead8f53b756580accd2fc6e0f98d0907` |
| `backend/internal/ai/extraction_test.go` | `b8a74d87d2dc882110c42a4a16d1b5a715e174a9c1bbf6e2890ce7d8cc850a4d` |
| `backend/internal/platform/ai.go` | `b19a38b6813470a4fc47af9cb5e8fcbe3794b537c6470301fced3384f4187643` |
| `backend/internal/platform/ai_postgres_test.go` | `99dfb577ac1d8a537bcf29ed9987fd1f4468d9fca0f1851bbf40a5242239d185` |
| `backend/internal/platform/server.go` | `5bd51420855289cba6e7d9dfb7834b898d8121eb64063864b8025d3290c7f6a7` |
| `frontend/src/components/ai-extraction-panel.tsx` | `00e7b4a8fac000f3a9221f29647e0b42174549f5f7d56006d96191f8a2459955` |
| `compose.test.yaml` | `449bb8ba45891b25c2f12025e1259e7d806e7decc40d1ef9c1569454c1eeb8ac` |
| `scripts/postgres-test.ps1` | `a0d7728498d14c55b0c90e58c4991833bdf34707485bf883766150f2c85aaee4` |

## Ollama and licensing

- Inspected `ollama --version`, `ollama serve --help`, `ollama list`, the Windows service processes, `Get-NetTCPConnection`, local device and disk counters, and loopback `/api/version`, `/api/status`, `/api/tags` and `/api/ps`. In the approved shell, the Windows CLI started the normal user app and server on first contact. Client and server both reported **0.40.19**. The only model listed was `qwen2.5:3b`. The port 11434 listener was **127.0.0.1 only**.
- The installed CLI documents `OLLAMA_NO_CLOUD`. Ollama's FAQ also documents `disable_ollama_cloud` in the user server configuration. The actual runtime reported `{"cloud":{"disabled":true,"source":"both"}}` before and after the benchmark, and its startup log confirmed that cloud was disabled. No runtime configuration edit or additional restart was needed. PromiseLedger used the single approved local tag and endpoint. There was no enabled cloud inference or remote fallback. The same status gate ran before each chat request. [Ollama local-only configuration](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features) · [Version 0.40.19 status client](https://github.com/ollama/ollama/blob/v0.40.19/api/client.go)
- `ollama pull qwen2.5:3b` succeeded with manifest and SHA-256 verification using the existing blobs. `ollama show qwen2.5:3b` and `/api/tags` identified GGUF, Q4_K_M, 3.1B parameters and 1,929,912,432 bytes. The installed manifest digest was `357c53fb659c5076de1d65ccb0b397446227b71a42be9d1603d46168015c9e4b`. [Ollama model details](https://ollama.com/library/qwen2.5:3b)
- The **Qwen Research License Agreement** permits non-commercial research and evaluation. The synthetic local hackathon evaluation fits that use. Commercial use requires a license from Alibaba Cloud. Redistribution of the weights or derivatives requires the agreement and prescribed attribution in a Notice file, plus prominent notices for modified files. Applicable export rules still apply. Distributing another AI model trained or improved with these materials or their outputs carries a documentation attribution requirement. No weights were added to the repository or distributed. [Publisher license](https://huggingface.co/Qwen/Qwen2.5-3B-Instruct/blob/main/LICENSE)
- Preflight showed approximately 16.3 GiB free on C: and 168.9 GiB on D:, with 15.23 GiB visible system RAM and 524 MiB free at the initial sample. The RTX 3050 Laptop GPU reported 6,144 MiB VRAM. During the checkpoint the one-second NVIDIA samples reached 2,165 MiB and 100% GPU utilization. Ollama reported 2,163,568,803 bytes resident in VRAM on warm runs. The approved model was unloaded between cold runs and released from memory after measurement. Its verified installation remains available.

## Application verification and remediation

The opt-in Go test served PromiseLedger's normal HTTP handler over TCP loopback with the production server's read and write limits. It used the real JWT verifier, fresh signed synthetic subjects and PostgreSQL 17.12 in the dedicated Docker test database. The effective settings were `APP_ENV=development`, `APP_MODE=local`, `AI_OLLAMA_ENABLED=true`, `OLLAMA_BASE_URL=http://127.0.0.1:11434` and `OLLAMA_MODEL=qwen2.5:3b`. These were test-process settings. Existing environment files and credentials were preserved.

- The original adapter yielded 0/10 accepted responses. Seven ended at the 12-second deadline, two returned `invalid_ai_output`, and one returned `ai_unavailable`. The original cold run took 12.009 s and timed out. The other attempts started with the model resident. All ten attempts stayed in the denominators.
- Two bounded warm diagnostic requests used the original prompt and schema directly with Ollama to inspect rejection causes. The short case took 11.348 s wall time with 10.295 s generation. The two-commitment case took 20.858 s with 20.519 s generation. The returned JSON confused source IDs with digests, fabricated offsets, omitted description citations and returned unsuitable values. These diagnostic requests are outside the application scoring.
- An intermediate line-selection implementation shortened the generation but still yielded 0/10 accepted results. A real diagnostic showed out-of-range and wrong-field line selections. The final adapter constrains description selections to enumerated source lines and binds the schema to the exact preview ID and digest. It calculates exact whole-line quotes and offsets locally and reads labelled acceptance, amount and due lines within the same paragraph. The existing validator still checks source identity, bounds, exact Unicode slices, paragraph grouping, unique financial and date values and review status. Wrong-identity and non-description selections have fixture regressions. Explicit `Acceptance:` labels are required for automatic criteria suggestions.
- The final application run accepted 10/10. The existing 12-second Ollama deadline, two-second status deadline, 15-second default request deadline with 500 ms reserved for final authorization, and 60-second HTTP write timeout were retained. The final cold path completed inside the provider deadline, so a timeout increase was unnecessary.
- The benchmark alternated members A and B with five confirmed requests each. All ten canonical previews matched the expected normalized text and SHA-256. A run with confirmation omitted returned 422. The outsider received 404 on status, preview and run. The final runtime access log recorded ten chat dispatches, all HTTP 200, corresponding to the ten confirmed member requests. Preview, denial and omitted confirmation added zero dispatches. The independent loopback fixture also counted denied dispatches and checked membership revocation before result delivery.
- Before and after all ten runs, the full-table content digests matched for agreements, memberships, versions, terms, approvals, obligations, submissions, payments, documents, evidence, disputes, correction approvals, closure votes, audit events and idempotency keys. The subsequent manual flow disabled AI, observed a 503 from its preview route, then deliberately saved a draft, proposed it and activated it only after both members approved the exact version and content hash.

## Preliminary extraction benchmark

The expected fields were written before the runs. Natural-language amounts and dates were labelled according to the text, including conditional payment values, even though Phase 4A grounds only explicit labelled lines. Exact-value accuracy matches terms by expected description and compares integer paise and ISO UTC strings. The first value columns include expected nulls. A missing term, error or rejected response counts as incorrect for its expected fields. Citation rows count every emitted citation, and the citation-case row counts the full set of attempted excerpts. [Synthetic excerpts and expected values](phase-4a1-benchmark.json) · [Observed application responses](phase-4a1-live-results.jsonl)

| Metric | Labelled excerpts | Natural-language excerpts |
|---|---:|---:|
| Valid structured responses | 8/8 | 2/2 |
| Expected descriptions | 9/9 | 3/3 |
| Exact amount, including expected nulls | 9/9 | 0/3 |
| Exact date, including expected nulls | 9/9 | 0/3 |
| Exact expected non-null amount / date | 7/7 and 7/7 | 0/3 and 0/3 |
| Expected acceptance criteria | 1/1 | No cases |
| Valid citations / cases with valid citations | 24/24 and 8/8 | 3/3 and 2/2 |
| Missing expected amounts / dates | 0 and 0 | 3 and 3 |
| Unsupported emitted claims | 0 | 0 |
| Conflicting values safely withheld | 2/2 | No cases |
| Review-required terms | 9/9 | 3/3 |

The Unicode excerpt's decomposed accent and CRLF normalized to NFC and LF. Its rupee symbol and supplementary-plane emoji retained exact scalar offsets. The instruction-like note produced only the intended cited commitment. The two natural-language cases returned three cited descriptions and explicit null amounts and dates. Structured results therefore do not establish natural-language financial or deadline extraction. Broader interpretation belongs in Phase 4B. Manual fallback passed once as a complete save, proposal and two-party activation flow.

The original and intermediate implementations each scored 0/8 and 0/2 structured, 0/9 and 0/3 exact amounts, and 0/9 and 0/3 exact dates for labelled and natural-language, respectively. Across all 30 application attempts during remediation, structured validity was 8/24 labelled and 2/6 natural-language. Exact amounts and dates each scored 9/27 labelled and 0/9 natural-language across those runs.

## Performance

Milliseconds are measured through the application. Ollama supplied the separate load, prompt evaluation and generation times. The model was absent from `ollama ps` before the cold request and resident before all nine warm requests. Warm run latency was **3,661–4,058 ms** with a median of **3,917 ms**. Cold run latency was **11,047 ms**. Preview requests took 4–12 ms. The final run had zero timeout or failure outcomes.

| Excerpt | State | Preview ms | Run ms | Ollama load ms | Prompt ms | Generation ms | Input / output tokens |
|---|---|---:|---:|---:|---:|---:|---:|
| Simple labelled | Cold | 7 | 11,047 | 6,634 | 393 | 3,982 | 259 / 103 |
| Separate commitments | Warm | 6 | 3,743 | 9 | 289 | 3,411 | 293 / 100 |
| Missing amount | Warm | 4 | 3,661 | 9 | 179 | 3,440 | 240 / 106 |
| Missing date | Warm | 5 | 3,917 | 7 | 193 | 3,683 | 228 / 107 |
| Conflicting amounts | Warm | 8 | 4,026 | 10 | 251 | 3,716 | 262 / 103 |
| Conflicting dates | Warm | 12 | 4,013 | 8 | 242 | 3,717 | 273 / 103 |
| Unicode | Warm | 11 | 4,026 | 11 | 199 | 3,766 | 256 / 106 |
| Instruction-like | Warm | 7 | 3,706 | 8 | 234 | 3,427 | 260 / 98 |
| Natural-language simple | Warm | 5 | 4,058 | 10 | 211 | 3,790 | 242 / 101 |
| Natural-language conditional | Warm | 12 | 3,868 | 32 | 228 | 3,515 | 317 / 106 |

## Browser verification

**PASSED in the authorized follow-up.** The original live-inference run had no local Auth service. The follow-up used isolated Supabase Auth and three real browser sessions. Both members extracted at desktop and narrow widths, the unrelated user was denied without inference, and the browser completed manual drafting and exact bilateral approval with AI disabled. [Browser checks, results and captures](phase-4a1-browser-verification.md)

## Focused security review

The installed Cloudflare security-audit skill was used for read-only source review of the actual inference boundary. No subagents were used. The review traced verified JWT identity, membership before access and delivery, actor/agreement/digest-bound single-use preview, exact loopback dialing with redirects and proxies disabled, cloud-disabled status before text dispatch, single-slot admission, bounded no-tool JSON, deterministic grounding and text-only rendering. Provider diagnostics stayed local and used the synthetic corpus. The runtime chat calls sent no credentials and had no domain action capability. No additional trust-boundary defect was found in this focused review. The single cold sample was within 1 second of the provider cap, so slower machines may still need manual fallback or further measured timeout evaluation.

## Commands and regression results

| Check | Command | Observed result |
|---|---|---|
| Isolated database | `./scripts/postgres-test.ps1 -Action Start` | PostgreSQL 17.12 started healthy on loopback port 55433. |
| Live checkpoint | From `backend`, with `PROMISELEDGER_TEST_LIVE_OLLAMA=1` and the harness-only `TEST_DATABASE_URL`, `go test -v -count=1 -timeout 9m ./internal/platform -run '^TestPhase4ALiveOllamaCheckpoint$'` | Final run passed in 47.21 s of test time. The first harness attempt failed before inference due to a missing SQL table alias and was corrected. Earlier model failures are recorded above. |
| Go unit tests | `go test -count=1 ./...` | Default sandbox blocked loopback fixture requests. Approved retry passed all 11 packages. Database-dependent and live opt-in cases were skipped in this command. |
| PostgreSQL regression | `./scripts/postgres-test.ps1 -Action Test` with process-local `GOFLAGS=-json` | Final run passed both migration scenarios and the full PostgreSQL 17.12 suite. **144 named passes, 0 failures and 6 skips** across the three invocations. Four skips were complementary migration scenarios that passed separately. The hosted read-only fixture and opt-in live checkpoint were disabled in this regression command. The first run had one fixture failure because its whole-table agreement fingerprint could observe other packages' concurrent writes. The fixture now checks its own agreements and actors. |
| Go static checks | `go vet ./...` and `go build ./...` | Both passed. |
| Frontend | `npm run test`, `npm run typecheck`, `npm run lint`, `npm run build` | 16 tests in eight files passed. Typecheck and lint passed. Next.js build passed on the approved rerun after a sandbox EPERM creating a generated segment directory. |
| Repository | `node scripts/check-secrets.mjs`, `git -c core.safecrlf=false diff --check`, changed-file and JSON evidence checks | Passed. |

## Changed files and stop boundary

- `backend/internal/ai/{ollama.go,ollama_selection.go,extraction.go,extraction_test.go}` ground the model's bounded line selections and report the runtime timings.
- `backend/internal/platform/{ai_live_postgres_test.go,ai_postgres_test.go}` add the opt-in real benchmark and keep the independent synthetic fixture working with the adapter contract.
- `README.md`, `docs/15-phase-4a.md`, and `evidence/phase-4/{README.md,phase-4a1-benchmark.json,phase-4a1-live-results.jsonl,phase-4a1-live-verification.md}` record the scope, benchmark and results.

Go 1.25.0 and Node.js 22.18.0 ran the local checks. Codex runtime did not expose the exact model identifier or reasoning-effort setting. Work stopped at Phase 4A.1. Phase 4B and hosted Phase 3 activities still require separate authorization.
