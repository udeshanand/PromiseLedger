$ErrorActionPreference = 'Stop'
$required = @('MIGRATION_DATABASE_URL','MIGRATION_EXPECTED_HOST','MIGRATION_EXPECTED_PORT','MIGRATION_EXPECTED_DATABASE','MIGRATION_EXPECTED_USER','SUPABASE_URL')
foreach ($name in $required) {
    if (-not [Environment]::GetEnvironmentVariable($name, 'Process')) { throw "Missing $name" }
}
$target = [Uri]$env:MIGRATION_DATABASE_URL
$project = [Uri]$env:SUPABASE_URL
$parts = $target.UserInfo.Split(':', 2)
$login = [Uri]::UnescapeDataString($parts[0])
$database = [Uri]::UnescapeDataString($target.AbsolutePath.TrimStart('/'))
$projectRef = $project.Host -replace '\.supabase\.co$', ''
if ($target.Scheme -notin @('postgres', 'postgresql') -or
    $target.Host -ne $env:MIGRATION_EXPECTED_HOST -or
    $target.Port -ne [int]$env:MIGRATION_EXPECTED_PORT -or
    $database -cne $env:MIGRATION_EXPECTED_DATABASE -or
    $login -cne $env:MIGRATION_EXPECTED_USER -or
    $project.Scheme -ne 'https' -or
    $project.Host -notmatch '^[a-z0-9]{20}\.supabase\.co$' -or
    $target.Host -notmatch '^aws-[0-9]+-[a-z0-9-]+\.pooler\.supabase\.com$' -or
    $target.Port -ne 5432 -or
    $login -cne "postgres.$projectRef" -or
    $database -cne 'postgres' -or
    $target.Query -notmatch '(^\?|&)sslmode=(require|verify-full)(&|$)') {
    throw 'Migration target does not match the approved project, Session Pooler and exact expected fields.'
}
Write-Output 'Migration URL target fields match the configured Supabase project and expected Session Pooler identity.'
