# H2A operator backup and recovery

This runbook describes recovery of the retained 109,674-byte encrypted Phase 2 application archive. The original archive and Windows DPAPI blob are retained. On 2026-12-12 the developer accepted original-profile recovery for the synthetic MVP and deferred the independent drill below. No separate recovery identity or second custodian was required. Managed backups and PITR are unavailable. [H2A closure](h2a-closure-verification.md)

The archive covers the `public` application schema, its rows and migration ledger. It excludes Supabase Auth identities, Storage object bytes, managed settings and custom-role passwords. The restore intentionally omits ownership and ACLs. Hosted roles and grants are checked separately. Recovery returns the application to the saved snapshot. Changes after that snapshot need separate reconciliation.

## Confirm the original artifact

- Ciphertext SHA-256 is `dfc16dff3e20b18b71fda1b8b1c3857264918f0eefb3d3b704970548e892860c`. Check with `Get-FileHash -Algorithm SHA256 -LiteralPath $archive`.
- The original format, recovered from the earlier encryption/decryption commands, is six ASCII bytes `PLH2A1`, a 12-byte nonce, 109,640 bytes of AES-256-GCM ciphertext and a 16-byte authentication tag at the end. Associated data is the ASCII string `PromiseLedger public application schema H2A`, without a terminator. The decrypted custom-format dump starts with `PGDMP`. The 32-byte key was protected by Windows DPAPI `CurrentUser` with null optional entropy.
- Keep copies of the encrypted archive and the wrapped recovery key outside all Git checkouts. Document their digests and how to retrieve them. Keep the private identity on separate encrypted offline storage. Retain its unlock method independently of the source Windows profile. Keep private paths and any recovery material out of the evidence and chat.

## Wrap the existing key on the source profile

1. Install a supported `age` release from upstream on the source and recovery machines. On Windows, upstream documents `winget install --id FiloSottile.age --exact`. Record `age --version`. In your own terminal create the identity directly on the unlocked encrypted offline storage using a new file path. `age-keygen` prints the corresponding public recipient. Share only that public recipient if asking an agent to wrap the key. [age installation and identity generation](https://github.com/FiloSottile/age#installation)
2. From the checked-out repository root on the original Windows profile, set these placeholders to private local paths and run the helper. `$recipient` is public. `$wrapped` must be a new file outside Git. The helper validates the original archive, unwraps the DPAPI key in memory and passes it through binary stdin to `age`. Only an encrypted key file is written.

~~~powershell
age-keygen -o $identityOnEncryptedOfflineStorage
pwsh -NoProfile -File scripts/h2a-recovery.ps1 -Archive $archive -DpapiBlob $originalProtectedBlob -Recipient $recipient -WrappedKey $wrapped
Get-FileHash -Algorithm SHA256 -LiteralPath $wrapped
~~~

## Prove independent recovery

1. Use a different Windows user or machine that cannot read the original DPAPI blob. Make the encrypted archive, age-wrapped key, operator identity and verified repository checkout available there. Use PowerShell 7.4 or newer and local Docker Desktop in Linux container mode. Load the official `postgres:17.12-bookworm` image before going offline.
2. Run the independent parameter set below. It authenticates the wrapped key using `age -d`, decrypts and authenticates the original archive in memory, validates `pg_restore --list`, and streams the custom dump to a new Docker PostgreSQL 17.12 instance. The container has no network, no published port, no repository mount and an in-memory database directory. The script verifies 18 read-only snapshot assertions and stops the disposable instance.

~~~powershell
age --version
pwsh -NoProfile -File scripts/h2a-recovery.ps1 -Archive $archive -Identity $identityOnEncryptedOfflineStorage -WrappedKey $wrapped
~~~

Return only the archive and wrapped-file SHA-256, `age` version, exit code, confirmation that the original DPAPI profile/blob were unavailable, and the messages confirming authenticated decryption, the 18 snapshot assertions and cleanup. The assertions cover the one-row Foundation migration ledger and exact checksum, the 17 expected tables and RLS flags, 148 validated constraints, 49 ready/valid indexes, nine expected functions, 17 policies, seven enabled triggers, six aggregate counts and two representative agreement links. If cleanup warns, stop only the disposable container whose name was reported. Secure the offline identity after the drill.

## Fresh backup contingency

Use only if the original reader cannot recover the archive or a new recovery checkpoint is needed and authorized. Confirm the independently matched Connect-panel target and use the approved target checker, Session Pooler, official CA and `verify-full`. Run `pg_dump --format=custom --schema=public --no-owner --no-acl` with its binary standard output directly connected to `age -r <operator-public-recipient>`, using a binary-safe child-process pipe. Omit `pg_dump --file` so the dump goes to standard output. Use a new encrypted output outside Git and require zero exits from both programs. Hash the encrypted output and record the PostgreSQL and age tool versions, checkpoint and expected scoped catalog and aggregates. Use a verified age identity and stream the authenticated custom dump into an isolated `pg_restore` drill. Avoid writing a plaintext dump. Keep the original checkpoint and DPAPI-protected key. [PostgreSQL dump scope and consistent snapshot](https://www.postgresql.org/docs/18/app-pgdump.html) · [age encryption format](https://age-encryption.org/v1)

These are historical drill procedures for synthetic application records. The developer authorized the cutover using the verified original-profile recovery point and a fresh `verify-full` preflight. [Hosted cutover](../hosted-integration/hosted-supabase-migration-and-e2e.md)
