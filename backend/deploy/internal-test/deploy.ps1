param(
    [switch]$PrepareOnly
)

$ErrorActionPreference = 'Stop'
$deployDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$envPath = Join-Path $deployDir '.env'

function New-Secret([int]$Bytes = 32) {
    $buffer = New-Object byte[] $Bytes
    $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    try {
        $rng.GetBytes($buffer)
    } finally {
        $rng.Dispose()
    }
    return ([BitConverter]::ToString($buffer) -replace '-', '').ToLowerInvariant()
}

if (-not (Test-Path $envPath)) {
    $lines = @(
        'POSTGRES_DB=new_api'
        'POSTGRES_USER=new_api'
        "POSTGRES_PASSWORD=$(New-Secret)"
        "REDIS_PASSWORD=$(New-Secret)"
        "SESSION_SECRET=$(New-Secret 48)"
        "CRYPTO_SECRET=$(New-Secret 48)"
        'PUBLIC_HOST=localhost'
        'INTERNAL_TEST_SENSITIVE_WORDS=暴力违法内容,未成年人色情内容,毒品交易,武器交易,自杀教唆,test_sensitive'
    )
    [IO.File]::WriteAllLines($envPath, $lines, [Text.UTF8Encoding]::new($false))
    Write-Host "Created $envPath with random local secrets."
}

if ($PrepareOnly) {
    Write-Host 'Internal-test deployment files are prepared.'
    exit 0
}

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    throw 'Docker CLI is not installed or is not available in PATH.'
}

Push-Location $deployDir
try {
    docker compose config --quiet
    docker compose up -d --build
    docker compose ps
} finally {
    Pop-Location
}
