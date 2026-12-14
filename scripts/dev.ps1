param(
  [ValidateSet("backend", "frontend")][string]$Target = "backend",
  [ValidateSet("install", "dev", "build", "test", "lint", "typecheck", "migrate", "vet", "health")][string]$Action = "dev"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

function Import-EnvFile([string]$Path) {
  if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
    throw "Environment file is missing: $Path. Copy the matching .env.example and fill the required values."
  }
  foreach ($line in Get-Content -LiteralPath $Path) {
    $trimmed = $line.Trim()
    if (-not $trimmed -or $trimmed.StartsWith("#")) { continue }
    $separator = $trimmed.IndexOf("=")
    if ($separator -lt 1) { throw "Invalid environment line in $Path." }
    $name = $trimmed.Substring(0, $separator).Trim()
    if ($name -notmatch '^[A-Za-z_][A-Za-z0-9_]*$') { throw "Invalid environment variable name in $Path." }
    $value = $trimmed.Substring($separator + 1).Trim()
    if ($value.Length -ge 2 -and (($value.StartsWith('"') -and $value.EndsWith('"')) -or ($value.StartsWith("'") -and $value.EndsWith("'")))) {
      $value = $value.Substring(1, $value.Length - 2)
    }
    [Environment]::SetEnvironmentVariable($name, $value, "Process")
  }
}

if ($Target -eq "backend") {
  $workdir = Join-Path $root "backend"
  if ($Action -ne "install") { Import-EnvFile (Join-Path $workdir ".env") }
  Push-Location $workdir
  try {
    switch ($Action) {
      "install" { go mod download }
      "dev" { go run ./cmd/api }
      "migrate" { go run ./cmd/api migrate }
      "test" { go test ./... }
      "vet" { go vet ./... }
      "build" { go build ./... }
      "health" {
        $port = if ($env:PORT) { $env:PORT } else { "8080" }
        try { Invoke-RestMethod -Uri "http://localhost:$port/health/live" -TimeoutSec 5 | ConvertTo-Json -Compress } catch { throw "Liveness check failed." }
        try { Invoke-RestMethod -Uri "http://localhost:$port/health/ready" -TimeoutSec 5 | ConvertTo-Json -Compress } catch { throw "Readiness check failed; the API or database may not be ready." }
      }
      default { throw "Action '$Action' is not supported for the backend." }
    }
  }
  finally { Pop-Location }
}
else {
  $workdir = Join-Path $root "frontend"
  if ($Action -notin @("install", "build")) {
    $localEnv = Join-Path $workdir ".env.local"
    $envFile = if (Test-Path -LiteralPath $localEnv -PathType Leaf) { $localEnv } else { Join-Path $workdir ".env" }
    Import-EnvFile $envFile
  }
  Push-Location $workdir
  try {
    switch ($Action) {
      "install" { npm ci }
      "dev" { npm run dev }
      "build" { npm run build }
      "test" { npm run test }
      "lint" { npm run lint }
      "typecheck" { npm run typecheck }
      default { throw "Action '$Action' is not supported for the frontend." }
    }
  }
  finally { Pop-Location }
}

if ($LASTEXITCODE -and $Action -notin @("health")) { exit $LASTEXITCODE }
