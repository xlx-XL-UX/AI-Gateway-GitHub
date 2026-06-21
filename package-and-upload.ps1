[CmdletBinding()]
param(
    [switch]$PrepareOnly,
    [switch]$UploadOnly,
    [string]$RemoteHost = 'ubuntu@your-server-address',
    [string]$RemoteDirectory = '/opt/ai-gateway/'
)

$ErrorActionPreference = 'Stop'
$ProjectRoot = $PSScriptRoot
$Source = if (Test-Path (Join-Path $ProjectRoot 'backend\go.mod')) {
    Join-Path $ProjectRoot 'backend'
} elseif (Test-Path (Join-Path $ProjectRoot 'go.mod')) {
    $ProjectRoot
} else {
    throw 'Unable to locate the New API source root.'
}
$Stage = Join-Path $ProjectRoot 'deploy-package'
$Archive = Join-Path $ProjectRoot 'ai-gateway.zip'
$DeployScript = Join-Path $Source 'deploy-server.sh'

Set-Location -LiteralPath $ProjectRoot

foreach ($command in @('robocopy.exe', 'scp.exe', 'ssh.exe')) {
    if (-not (Get-Command $command -ErrorAction SilentlyContinue)) {
        throw "$command is not available. Install the Windows OpenSSH Client."
    }
}

if (-not $UploadOnly) {
    Write-Host 'Preparing clean deployment package...'
    Remove-Item -LiteralPath $Stage -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $Archive -Force -ErrorAction SilentlyContinue
    New-Item -Path $Stage -ItemType Directory | Out-Null

    $copyArgs = @(
        $Source, $Stage, '/E', '/COPY:DAT', '/DCOPY:T', '/R:2', '/W:1', '/NFL', '/NDL', '/NP',
        '/XD', 'node_modules', '.git', 'screenshots', 'logs', 'dist', 'build', 'coverage', '.cache', '.vite', 'tmp', 'data', 'deploy-package', 'certs',
        '/XF', '.env', '.env.production', 'vite.stderr.log', 'vite.stdout.log', '*.log', '*.db', '*.db-wal', '*.db-shm', '*.db-journal', '*.exe', '*.zip'
    )
    & robocopy.exe @copyArgs
    if ($LASTEXITCODE -ge 8) { throw "robocopy failed with exit code $LASTEXITCODE" }

    $forbidden = Get-ChildItem -LiteralPath $Stage -Recurse -Force | Where-Object {
        $_.Name -in @('node_modules', '.git', '.env', '.env.production', 'logs', 'dist', 'build', 'screenshots') -or
        $_.Name -match '\.db(-wal|-shm|-journal)?$|\.log$|\.exe$|\.zip$'
    }
    if ($forbidden) { throw "Forbidden package content: $($forbidden.FullName -join ', ')" }

    Compress-Archive -Path (Join-Path $Stage '*') -DestinationPath $Archive -CompressionLevel Optimal
}

if (-not (Test-Path -LiteralPath $Archive)) { throw "Archive missing: $Archive" }
if (-not (Test-Path -LiteralPath $DeployScript)) { throw "Deploy script missing: $DeployScript" }

$info = Get-Item -LiteralPath $Archive
Write-Host ("Package ready: {0} ({1:N2} MB)" -f $info.FullName, ($info.Length / 1MB))
if ($PrepareOnly) { exit 0 }

Write-Host 'Uploading package. Enter the SSH password when prompted.'
& scp.exe $Archive "${RemoteHost}:${RemoteDirectory}"
if ($LASTEXITCODE -ne 0) { throw "scp failed with exit code $LASTEXITCODE" }

Write-Host 'Starting remote deployment...'
& ssh.exe -t $RemoteHost 'unzip -p /opt/ai-gateway/ai-gateway.zip deploy-server.sh > /tmp/ai-gateway-deploy.sh && chmod +x /tmp/ai-gateway-deploy.sh && sudo /tmp/ai-gateway-deploy.sh'
if ($LASTEXITCODE -ne 0) { throw "remote deployment failed with exit code $LASTEXITCODE" }

Write-Host "Deployment finished on $RemoteHost" -ForegroundColor Green
