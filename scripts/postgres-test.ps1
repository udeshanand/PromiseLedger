param(
    [ValidateSet("Start", "Test", "Stop", "Reset")]
    [string]$Action = "Test",
    [int]$Port = 55433
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$envFile = Join-Path $repo ".test-postgres17.env"
$composeFile = Join-Path $repo "compose.test.yaml"
$user = "promiseledger_test"
$database = "promiseledger_test"

function Invoke-Compose([string[]]$Arguments) {
    & docker compose --env-file $envFile -f $composeFile @Arguments
    if ($LASTEXITCODE -ne 0) { throw "docker compose failed with exit code $LASTEXITCODE" }
}

if ($Action -eq "Stop") {
    if (Test-Path -LiteralPath $envFile) { Invoke-Compose @("down") }
    Write-Output "Stopped the isolated PostgreSQL test container. Its named volume is preserved."
    exit 0
}

if ($Action -eq "Reset") {
    if (-not (Test-Path -LiteralPath $envFile)) { throw "No local test credentials exist; start the test environment first." }
    Invoke-Compose @("down", "--volumes")
    Remove-Item -LiteralPath $envFile -Force
    Write-Output "Removed only the promiseledger-postgres17-test container and its dedicated volume."
    exit 0
}

if (-not (Test-Path -LiteralPath $envFile)) {
    $bytes = [byte[]]::new(32)
    [System.Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
    $password = [Convert]::ToBase64String($bytes).TrimEnd('=').Replace('+', 'A').Replace('/', 'B')
    $contents = "POSTGRES_USER=$user`nPOSTGRES_PASSWORD=$password`nPOSTGRES_TEST_PORT=$Port`n"
    [System.IO.File]::WriteAllText($envFile, $contents, [System.Text.UTF8Encoding]::new($false))
}

$env:POSTGRES_TEST_PORT = "$Port"
Invoke-Compose @("up", "-d", "--wait", "postgres-test")
if ($Action -eq "Start") {
    Write-Output "PostgreSQL 17 test database is ready on 127.0.0.1:$Port/$database."
    Write-Output "Run: ./scripts/postgres-test.ps1 -Action Test"
    exit 0
}

$credential = Get-Content -LiteralPath $envFile | Where-Object { $_ -like "POSTGRES_PASSWORD=*" } | Select-Object -First 1
if (-not $credential) { throw "Local test password is missing from the ignored credentials file." }
$password = $credential.Substring("POSTGRES_PASSWORD=".Length)
$baseUrl = "postgres://$user`:$([uri]::EscapeDataString($password))@127.0.0.1:$Port"
$env:TEST_DATABASE_URL = "{0}/{1}?sslmode=disable" -f $baseUrl, $database
$env:PHASE2_READONLY_DATABASE_URL = $null
Remove-Item Env:DATABASE_URL -ErrorAction SilentlyContinue
Remove-Item Env:MIGRATION_DATABASE_URL -ErrorAction SilentlyContinue

Push-Location (Join-Path $repo "backend")
try {
    foreach ($scenario in @("fresh", "upgrade")) {
        $scenarioDatabase = if ($scenario -eq "fresh") { "promiseledger_fresh" } else { "promiseledger_upgrade" }
        if ($scenarioDatabase -notin @("promiseledger_fresh", "promiseledger_upgrade")) { throw "Refusing unapproved migration test database." }
        Invoke-Compose @("exec", "-T", "postgres-test", "dropdb", "--if-exists", "-U", $user, $scenarioDatabase)
        Invoke-Compose @("exec", "-T", "postgres-test", "createdb", "-U", $user, $scenarioDatabase)
        $env:TEST_DATABASE_URL = "{0}/{1}?sslmode=disable" -f $baseUrl, $scenarioDatabase
        $env:TEST_MIGRATION_SCENARIO = $scenario
        go test -count=1 -timeout 2m ./internal/database -run "TestFreshDatabaseMigrationSequence|TestPhase2DataSurvivesPhase3Upgrade"
        if ($LASTEXITCODE -ne 0) { throw "$scenario migration scenario failed with exit code $LASTEXITCODE" }
    }
    Remove-Item Env:TEST_MIGRATION_SCENARIO -ErrorAction SilentlyContinue
    $env:TEST_DATABASE_URL = "{0}/{1}?sslmode=disable" -f $baseUrl, $database
    go test -count=1 -timeout 5m ./...
    if ($LASTEXITCODE -ne 0) { throw "Go integration suite failed with exit code $LASTEXITCODE" }
} finally {
    Remove-Item Env:TEST_DATABASE_URL -ErrorAction SilentlyContinue
    Remove-Item Env:TEST_MIGRATION_SCENARIO -ErrorAction SilentlyContinue
    Pop-Location
}
