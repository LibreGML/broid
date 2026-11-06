param([switch]$PackageOnly)
$ErrorActionPreference = 'Stop'
$serverRoot = Split-Path -Parent $PSScriptRoot
$release = (Get-Date -Format 'yyyyMMdd-HHmmss') + '-' + [Guid]::NewGuid().ToString('N').Substring(0, 8)
$stage = Join-Path $serverRoot ('bin\releases\' + $release)
New-Item -ItemType Directory -Path $stage -Force | Out-Null
$archive = Join-Path $stage 'ugb-server.tgz'
$embedded = Get-Content -Raw -LiteralPath (Join-Path $serverRoot 'migrations\embed.go')
$versions = @{}
foreach ($name in @('LatestVersion', 'MinMigrationVersion', 'MinRuntimeVersion', 'MaxRuntimeVersion')) {
    $match = [regex]::Match($embedded, ($name + '\s+uint\s*=\s*(\d+)'))
    if (-not $match.Success) { throw "Missing schema constant: $name" }
    $versions[$name] = $match.Groups[1].Value
}
# Source allowlist: private-repository disaster recovery stays outside deployment.
$sources = @('go.mod', 'go.sum', 'cmd', 'internal', 'migrations', 'assets', '.dockerignore')
$excludes = @('--exclude=.env', '--exclude=.env.*', '--exclude=certs', '--exclude=bin', '--exclude=*/bin', '--exclude=*.exe', '--exclude=*.pem', '--exclude=*.key', '--exclude=*.p12', '--exclude=*.pfx', '--exclude=*.crt', '--exclude=*.cer', '--exclude=id_rsa*', '--exclude=id_ed25519*')
& tar -czf $archive @excludes -C $serverRoot @sources
if ($LASTEXITCODE -ne 0) { throw 'Source archive failed' }
$members = & tar -tzf $archive
if ($LASTEXITCODE -ne 0) { throw 'Archive inspection failed' }
foreach ($member in $members) {
    if ($member -match '(^/|^[A-Za-z]:|(^|/)\.\.(/|$)|(^|/)(\.env[^/]*|certs|bin|id_rsa[^/]*|id_ed25519[^/]*)(/|$)|\.(exe|pem|key|p12|pfx|crt|cer)$)' -or
        $member -notmatch '^(go\.mod|go\.sum|\.dockerignore|cmd/.*|internal/.*|migrations/.*|assets/.*)$') {
        throw "Forbidden archive member: $member"
    }
}
$utf8 = New-Object System.Text.UTF8Encoding($false)
foreach ($file in @('Dockerfile.ugb', 'docker-compose.yml', 'lb.conf', 'nginx-main.conf', 'ugb-api.conf', 'ugb_deploy.sh', 'ugb-paths.sh')) {
    # Git on Windows may check text out as CRLF. Linux shell payloads must
    # be normalized before checksumming, so remote verification stays exact.
    $content = [IO.File]::ReadAllText((Join-Path $PSScriptRoot $file))
    $content = $content.Replace("`r`n", "`n").Replace("`r", "`n")
    [IO.File]::WriteAllText((Join-Path $stage $file), $content, $utf8)
}
$metadata = @("release=$release", "schema_target=$($versions.LatestVersion)", "schema_source_min=$($versions.MinMigrationVersion)", "schema_min=$($versions.MinRuntimeVersion)", "schema_max=$($versions.MaxRuntimeVersion)")
[IO.File]::WriteAllText((Join-Path $stage 'metadata'), (($metadata -join "`n") + "`n"), $utf8)
$payload = @('ugb-server.tgz', 'Dockerfile.ugb', 'docker-compose.yml', 'lb.conf', 'nginx-main.conf', 'ugb-api.conf', 'ugb_deploy.sh', 'ugb-paths.sh', 'metadata')
$checksums = foreach ($file in $payload) {
    # Use the framework SHA256 implementation even in minimal PS5.1 hosts
    # where the optional Get-FileHash cmdlet is unavailable.
    $stream = [IO.File]::OpenRead((Join-Path $stage $file))
    $hasher = [Security.Cryptography.SHA256]::Create()
    try {
        $digest = [BitConverter]::ToString($hasher.ComputeHash($stream)).Replace('-', '').ToLowerInvariant()
        $digest + '  ' + $file
    } finally { $stream.Dispose(); $hasher.Dispose() }
}
[IO.File]::WriteAllText((Join-Path $stage 'SHA256SUMS'), (($checksums -join "`n") + "`n"), $utf8)
Write-Output "Release package: $stage"
if ($PackageOnly) { return }
$sshDir = Join-Path $env:USERPROFILE '.ssh'
$keyCandidates = @(
    (Join-Path $sshDir 'shanghai_cvm_ugb.pem'),
    (Join-Path $sshDir 'id_ed25519_1panel')
)
$key = $keyCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $key) { throw 'Missing SSH key: shanghai_cvm_ugb.pem or id_ed25519_1panel' }
$target = 'root@124.220.198.219'
$remote = "/opt/200gb-ssd/ugb-server/releases/$release/staging"
& ssh -i $key $target "umask 077; mkdir -p '$remote'"
if ($LASTEXITCODE -ne 0) { throw 'Remote staging creation failed' }
foreach ($file in ($payload + @('SHA256SUMS'))) {
    & scp -i $key (Join-Path $stage $file) "$target`:$remote/$file"
    if ($LASTEXITCODE -ne 0) { throw "Upload failed: $file" }
}
& ssh -i $key $target "cd '$remote' && sha256sum -c SHA256SUMS && bash ./ugb_deploy.sh --release '$release'"
if ($LASTEXITCODE -ne 0) { throw 'Remote deployment failed; inspect deployment/rollback status' }
