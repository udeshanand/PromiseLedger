# Phase 6A.3-A.1 Render secret-file compatibility

**15 December 2026 · RENDER PACKAGING FIX VERIFIED — READY FOR RELEASE UPDATE**

The approved release `8e18cef1913c6a2263aa40b4af03c474423564fc` selected `USER 10001:10001`. Docker suppresses supplementary groups when the user instruction explicitly sets a group. Render documents group `1000` for access to mounted Docker secret files. The previous image had only group `10001` and could not read the restricted local CA fixture. [Docker USER reference](https://docs.docker.com/reference/dockerfile/#user) · [Render runtime secret files](https://render.com/docs/docker-secrets#accessing-secret-files-at-runtime)

The Dockerfile now creates a named, non-login account with UID `10001`, primary GID `10001` and supplementary GID `1000`. Selecting the account by name applies its configured groups. The image keeps the same application entrypoint and certificate mount path. The CA stays operator-managed in Render Secret Files.

## Verification

| Command or check | Result |
|---|---|
| `docker --context desktop-linux build --progress plain --tag promiseledger:phase6a3a1 backend` | Passed. Local image ID `sha256:f53243686ea84c89d4d073c22fcb9911a67706f593bffe1601717812761bb513`. The first attempt with `--network none` failed to resolve an uncached Go dependency. The default local build succeeded. |
| Local read-only volume reproducing the documented group requirement | Modeled the mount directory as `root:1000` mode `0750` and its CA file as `root:1000` mode `0440`. The approved image could not read the CA. The revised image read it and could not read the separate `root:root` mode `0400` control. No runtime user override or `--group-add` was supplied. These modes were set on a disposable local fixture. |
| Windows `Get-FileHash` and in-container `sha256sum /etc/secrets/supabase-ca.crt` | Both matched the approved official CA SHA-256 `700723581420dd1ac98fd7e9ac529f0ef210eadcaf87fc868a3ad7d114c2f3b7`. [Approved fingerprint](../phase-3/h2a-closure-verification.md#operator-follow-up-and-current-results) |
| `id` and the running application's `/proc/1/status` | UID and primary GID were `10001`. Effective groups were `1000` and `10001`. |
| Phase 5 synthetic readiness procedure adapted for the read-only mount at `/etc/secrets/supabase-ca.crt` | With the preexisting synthetic TLS certificate, key and fixture values, the revised production API returned HTTP 200 from `/health/ready` at 0.1 CPU and 512 MiB. A disposable PostgreSQL 17.12 instance observed TLS 1.3 for the restricted application login. The app shared only the fixture's isolated loopback namespace. |
| Negative production startup checks | `sslmode=require` exited 2. `verify-full` against a reachable endpoint whose certificate did not match the hostname exited 1. |
| `go test -p 2 -count=1 -timeout 90s -v ./internal/config -run "^(TestProductionRequiresRestrictedVerifyFull\|TestLoadRejectsUnsafeConfiguration)$"` | Both top-level tests and all 16 subtests passed in the local network-disabled build image using the approved Go source. |

The first smoke run proved the CA permission change and then stopped because the fixture validator accepted lowercase hex only. The retry accepted the existing uppercase fixture values and passed. Disposable containers and volumes were removed. No new password, key or invitation secret was generated. Existing evidence, application source and protected migrations were preserved. No hosted database, recovery drill or deployment was run. Codex reported the GPT-6 family. Exact variant and reasoning effort were unavailable.

Keep the existing Render Dashboard settings, including `supabase-ca.crt`, the `verify-full` DSN and `/health/ready`. After review, commit only the approved packaging diff as `fix(render): grant non-root access to mounted CA`, verify CI and the protected checksums, and obtain approval for the new `main` SHA. Deployment remains a separately authorized action. The first Render run must verify its actual CA mount and readiness.
