# Test and build results

## Passed locally

- Final backend command `gofmt -l .; go test ./...; go vet ./...; go build ./...` exited 0; `gofmt -l .` printed no files. All non-database Go packages passed. The seven database integration tests explicitly skipped because `TEST_DATABASE_URL` is unset.
- Frontend `npm run lint`, `npm run typecheck`, `npm run test`, `npm run build` all exited 0. Vitest reported **2 test files and 4 tests passed**.
- Go unit packages cover configuration, JWT/JWKS, agreement authorization, canonical JCS/NFC, audit hash verification, idempotency fingerprints, health/error/CORS handling, and storage path/validation/authorization behavior using local in-memory transports/fixtures.
- Frontend tests cover auth form rendering/validation and auth provider session restoration/event behavior.
- Mermaid renderer validated and rendered 22 diagrams successfully (separate evidence file).

## Skipped or not run

- Seven PostgreSQL integration tests are explicitly skipped because `TEST_DATABASE_URL` is unset. Therefore migration syntax/application, RLS role behavior, DB constraints, payment triggers/correction approvals, transactional rollback, concurrent membership uniqueness, DB idempotency replay/concurrency/cleanup, and DB audit concurrency are **not verified**.
- No actual browser-driven Supabase registration/login/verification/callback/session restoration/dashboard profile/logout workflow. No authorized synthetic user account was available.
- No live Supabase PostgreSQL, RLS, connection pooler, TLS database, private Storage bucket or signed object verification.
- No Ollama structured extraction; zero models installed.
- No GitHub Actions run; only local commands.
- No deployed smoke test.

No test count is inferred for Go beyond package output. Test doubles are not live integration evidence.
