#requires -Version 7.4
[CmdletBinding(DefaultParameterSetName='Original')]
param(
    [Parameter(Mandatory)] [string] $Archive,
    [Parameter(Mandatory, ParameterSetName='Original')]
    [Parameter(Mandatory, ParameterSetName='Wrap')] [string] $DpapiBlob,
    [Parameter(Mandatory, ParameterSetName='Wrap')] [string] $Recipient,
    [Parameter(Mandatory, ParameterSetName='Wrap')]
    [Parameter(Mandatory, ParameterSetName='Independent')] [string] $WrappedKey,
    [Parameter(Mandatory, ParameterSetName='Independent')] [string] $Identity
)

$ErrorActionPreference = 'Stop'
$archiveHash = 'dfc16dff3e20b18b71fda1b8b1c3857264918f0eefb3d3b704970548e892860c'
$foundationHash = '96ed65479183a9241bb3c47dda155c98de702749982798a7e48604d407e78901'
$image = 'postgres:17.12-bookworm'
$mode = $PSCmdlet.ParameterSetName
$key = $null
$plaintext = $null
$container = $null
$stage = 'archive integrity'

function Invoke-BinaryProcess([string] $Program, [string[]] $Arguments, [byte[]] $InputBytes) {
    $executable = (Get-Command -Name "$Program.exe" -CommandType Application).Source
    $start = [Diagnostics.ProcessStartInfo]::new($executable)
    $start.UseShellExecute = $false
    $start.RedirectStandardInput = $true
    $start.RedirectStandardOutput = $true
    $start.RedirectStandardError = $true
    foreach ($argument in $Arguments) { $start.ArgumentList.Add($argument) }
    $buffer = [IO.MemoryStream]::new()
    $process = [Diagnostics.Process]::Start($start)
    try {
        $stdout = $process.StandardOutput.BaseStream.CopyToAsync($buffer)
        $stderr = $process.StandardError.BaseStream.CopyToAsync([IO.Stream]::Null)
        if ($InputBytes.Length) { $process.StandardInput.BaseStream.Write($InputBytes) }
        $process.StandardInput.Close()
        if (-not $process.WaitForExit(120000)) {
            throw 'Child process timed out.'
        }
        $null = $stdout.GetAwaiter().GetResult()
        $null = $stderr.GetAwaiter().GetResult()
        if ($process.ExitCode -ne 0) { throw "Child process exited $($process.ExitCode)." }
        return ,$buffer.ToArray()
    } finally {
        if (-not $process.HasExited) { $process.Kill($true) }
        [Array]::Clear($buffer.GetBuffer())
        $buffer.Dispose()
        $process.Dispose()
    }
}

function Invoke-LocalDocker([string[]] $Arguments, [byte[]] $InputBytes) {
    return ,(Invoke-BinaryProcess 'docker' (@('--context', 'desktop-linux') + $Arguments) $InputBytes)
}

function Expand-ApplicationArchive([byte[]] $Envelope, [byte[]] $Key, [byte[]] $Plaintext) {
    if ($Key.Length -ne 32 -or $Envelope.Length -ne 109674 -or
        [Text.Encoding]::ASCII.GetString($Envelope, 0, 6) -cne 'PLH2A1') {
        throw 'Unexpected key size or archive format.'
    }
    $nonce = [byte[]]$Envelope[6..17]
    $tagStart = $Envelope.Length - 16
    $ciphertext = [byte[]]$Envelope[18..($tagStart - 1)]
    $tag = [byte[]]$Envelope[$tagStart..($Envelope.Length - 1)]
    $aad = [Text.Encoding]::ASCII.GetBytes('PromiseLedger public application schema H2A')
    $aes = [Security.Cryptography.AesGcm]::new($Key, 16)
    try { $aes.Decrypt($nonce, $ciphertext, $tag, $Plaintext, $aad) }
    finally { $aes.Dispose() }
    if ([Text.Encoding]::ASCII.GetString($Plaintext, 0, 5) -cne 'PGDMP') {
        throw 'Authenticated archive is not a PostgreSQL custom dump.'
    }
}

try {
    $archivePath = (Resolve-Path -LiteralPath $Archive).ProviderPath
    if ((Get-Item -LiteralPath $archivePath).Length -ne 109674) { throw 'Unexpected ciphertext size.' }
    $envelope = [IO.File]::ReadAllBytes($archivePath)
    if ([Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($envelope)) -ne $archiveHash) {
        throw 'Ciphertext does not match the recorded archive.'
    }
    $stage = 'recovery identity'
    if ($mode -eq 'Independent') {
        $identityPath = (Resolve-Path -LiteralPath $Identity).ProviderPath
        $wrappedPath = (Resolve-Path -LiteralPath $WrappedKey).ProviderPath
        $key = Invoke-BinaryProcess 'age' @('-d', '-i', $identityPath, $wrappedPath)
    } else {
        $blobPath = (Resolve-Path -LiteralPath $DpapiBlob).ProviderPath
        $key = [Security.Cryptography.ProtectedData]::Unprotect(
            [IO.File]::ReadAllBytes($blobPath), $null, [Security.Cryptography.DataProtectionScope]::CurrentUser)
    }

    $stage = 'AES-256-GCM authentication'
    $plaintext = [byte[]]::new(109640)
    Expand-ApplicationArchive $envelope $key $plaintext
    Write-Output 'Ciphertext SHA-256, AES-256-GCM tag, PGDMP header and archive length verified.'

    if ($mode -eq 'Wrap') {
        $stage = 'age key wrapping'
        if ($Recipient -cnotmatch '^(age1[qpzry9x8gf2tvdw0s3jn54khce6mua7l]{58}|age1pq1[qpzry9x8gf2tvdw0s3jn54khce6mua7l]+)$') {
            throw 'Expected a native age public recipient.'
        }
        $parent = (Resolve-Path -LiteralPath (Split-Path -Parent $WrappedKey)).ProviderPath
        $repo = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).ProviderPath
        $path = Join-Path $parent (Split-Path -Leaf $WrappedKey)
        # Protect against an accidental repository path, including links or junctions.
        for ($dir = Get-Item -LiteralPath $parent; $dir; $dir = $dir.Parent) {
            if ($dir.FullName -eq $repo -or ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                throw 'Use a regular directory outside the repository for the wrapped key.'
            }
        }
        $wrapped = Invoke-BinaryProcess 'age' @('-r', $Recipient) $key
        $output = [IO.File]::Open($path, [IO.FileMode]::CreateNew)
        try { $output.Write($wrapped) } finally { $output.Dispose() }
        Write-Output 'Created a separate age-wrapped recovery key; original files preserved.'
        return
    }

    $stage = 'local Docker Desktop endpoint check'
    $dockerEndpoint = [Text.Encoding]::UTF8.GetString((Invoke-LocalDocker @(
        'context', 'inspect', 'desktop-linux', '--format', '{{.Endpoints.docker.Host}}'))).Trim()
    if ($dockerEndpoint -cne 'npipe:////./pipe/dockerDesktopLinuxEngine') { throw 'Expected local Docker Desktop.' }
    $name = 'promiseledger-h2a-' + [Guid]::NewGuid().ToString('N')
    $stage = 'network-isolated Docker startup'
    $null = Invoke-LocalDocker @('run', '--pull=never', '--rm', '--detach', '--network', 'none',
        '--shm-size', '64m', '--tmpfs', '/var/lib/postgresql/data:rw,size=256m',
        '--name', $name, '--env', 'POSTGRES_HOST_AUTH_METHOD=trust', $image)
    $container = $name
    $stage = 'isolated PostgreSQL startup'
    # Wait for the final server. The image's temporary setup server uses a different PID.
    $null = Invoke-LocalDocker @('exec', $name, 'bash', '-ec',
        'for i in $(seq 1 30); do if [ "$(cat /var/lib/postgresql/data/postmaster.pid 2>/dev/null | head -1)" = "1" ] && pg_isready -q -U postgres; then exit 0; fi; sleep 1; done; exit 1')
    $stage = 'isolated PostgreSQL restore'
    $null = Invoke-LocalDocker @('exec', '-i', $name, 'pg_restore', '--list') $plaintext
    $null = Invoke-LocalDocker @('exec', '-i', $name, 'pg_restore', '--no-owner', '--no-acl',
        '--clean', '--if-exists', '--exit-on-error', '--single-transaction', '-U', 'postgres', '-d', 'postgres') $plaintext

    $stage = 'restored catalog and read-only queries'
    $foundation = Join-Path $PSScriptRoot '../backend/internal/database/migrations/0001_foundation.sql'
    if ((Get-FileHash -LiteralPath $foundation -Algorithm SHA256).Hash -ne $foundationHash) {
        throw 'Local Foundation migration checksum differs.'
    }
    $sql = @"
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL statement_timeout = '5s';
SELECT current_setting('server_version_num')::integer = 170012,
       current_setting('transaction_read_only') = 'on',
       (SELECT count(*) = 1 AND bool_and(version = '0001_foundation' AND checksum = '$foundationHash') FROM public.schema_migrations),
       (SELECT array_agg(relname::text ORDER BY relname) = ARRAY['agreements','approvals','audit_events','correction_approvals','disputes','documents','evidence','idempotency_keys','invitations','memberships','obligations','payments','profiles','schema_migrations','submissions','terms','versions'] FROM pg_class WHERE relnamespace = 'public'::regnamespace AND relkind = 'r'),
       (SELECT bool_and(relrowsecurity = (relname <> 'schema_migrations')) FROM pg_class WHERE relnamespace = 'public'::regnamespace AND relkind = 'r'),
       (SELECT count(*) = 148 AND bool_and(convalidated) FROM pg_constraint WHERE connamespace = 'public'::regnamespace),
       (SELECT count(*) = 49 AND bool_and(i.indisvalid AND i.indisready) FROM pg_index i JOIN pg_class t ON t.oid = i.indrelid WHERE t.relnamespace = 'public'::regnamespace),
       (SELECT array_agg(proname::text ORDER BY proname) = ARRAY['actor_is_agreement_member','agreement_member_party','check_active_version_pointer','check_agreement_active_pointer','guard_payment_write','guard_term_write','prevent_proposed_version_rewrite','reject_immutable_row_change','validate_correction_approval'] FROM pg_proc WHERE pronamespace = 'public'::regnamespace),
       (SELECT array_agg(policyname::text ORDER BY policyname) = ARRAY['agreements_member_or_creator','approvals_member','audit_member','correction_approvals_member','disputes_member','documents_member','evidence_member','idempotency_owner','invitations_member','memberships_insert_backend','memberships_select_agreement','obligations_member','payments_member','profiles_self','submissions_member','terms_member','versions_member'] FROM pg_policies WHERE schemaname = 'public'),
       (SELECT array_agg(tgname::text ORDER BY tgname) = ARRAY['agreements_active_pointer_consistent','correction_approvals_no_rewrite','correction_approvals_validate','payments_guard','terms_draft_only','versions_active_pointer_consistent','versions_immutable_after_proposal'] AND bool_and(tgenabled = 'O') FROM pg_trigger JOIN pg_class c ON c.oid = tgrelid WHERE c.relnamespace = 'public'::regnamespace AND NOT tgisinternal),
       (SELECT count(*) FROM public.agreements) = 3,
       (SELECT count(*) FROM public.versions) = 4,
       (SELECT count(*) FROM public.obligations) = 2,
       (SELECT count(*) FROM public.evidence) = 0,
       (SELECT count(*) FROM public.payments) = 0,
       (SELECT count(*) FROM public.audit_events) = 20,
       NOT EXISTS (SELECT FROM public.versions v LEFT JOIN public.agreements a ON a.id = v.agreement_id WHERE a.id IS NULL),
       NOT EXISTS (SELECT FROM public.obligations o LEFT JOIN public.agreements a ON a.id = o.agreement_id WHERE a.id IS NULL);
ROLLBACK;
"@
    $result = [Text.Encoding]::UTF8.GetString((Invoke-LocalDocker @('exec', $name, 'psql',
        '-X', '-qAt', '-v', 'ON_ERROR_STOP=1', '-U', 'postgres', '-d', 'postgres', '-c', $sql))).Trim()
    if ($result -cne ((@('t') * 18) -join '|')) { throw 'Restored snapshot did not match the expected checks.' }
    Write-Output "Isolated PostgreSQL 17.12 restored. All 18 read-only snapshot assertions passed ($mode)."
} catch {
    $failure = $_.Exception.GetType().Name
    if ($_.Exception.Message -match '^Child process exited [0-9]+\.$') { $failure = $_.Exception.Message }
    Write-Error "H2A recovery stopped at $stage ($failure). Raw process output suppressed."
    exit 1
} finally {
    if ($key) { [Array]::Clear($key) }
    if ($plaintext) { [Array]::Clear($plaintext) }
    if ($mode -eq 'Wrap' -and $wrapped) { [Array]::Clear($wrapped) }
    if ($container) {
        try {
            $null = Invoke-LocalDocker @('stop', '--time', '5', $container)
            Write-Output 'Removed the isolated container and its temporary in-memory PostgreSQL data.'
        } catch { Write-Warning "Stop failed for disposable container $container. Stop this container before using the result." }
    }
}
