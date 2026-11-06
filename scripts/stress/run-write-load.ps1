#Requires -Version 5.1
<#
.SYNOPSIS
  业务写路径满载：backup → 多账号 k6 write → restore（L3）。
#>
param(
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [string]$BaseUrl = 'http://127.0.0.1:8080',
  [string]$PublicBaseUrl = 'https://minip.jsxzygb.com/ugb-api',
  [string]$AccessToken = '',
  [string]$TokenPoolFile = '',
  [string]$TrendIds = '80,72,66,65,63,62',
  [string]$RoomIds = '72,71,70,69,68,67,66,65',
  [int]$VUs = 100,
  [int]$TokenCount = 20,
  [string]$Duration = '90s',
  [string]$EvidenceDir = '',
  [switch]$SkipRestore
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
if (-not $EvidenceDir) {
  $EvidenceDir = Join-Path $root ("evidence\{0}\concurrency\write-load" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
$log = Join-Path $EvidenceDir 'write-load-log.txt'
"start $(Get-Date -Format o) vus=$VUs duration=$Duration" | Set-Content $log -Encoding UTF8

Write-Host '== backup-pre-stress =='
powershell -NoProfile -File (Join-Path $PSScriptRoot 'backup-pre-stress.ps1') -Stamp $stamp -Remote $Remote -SshKey $SshKey
"backup stamp=$stamp" | Add-Content $log

if (-not $TokenPoolFile) {
  $TokenPoolFile = Join-Path $EvidenceDir 'stress-token-pool.txt'
}
if (-not (Test-Path $TokenPoolFile)) {
  if ($AccessToken) {
    [IO.File]::WriteAllText($TokenPoolFile, $AccessToken)
  } else {
    powershell -NoProfile -File (Join-Path $PSScriptRoot 'mint-stress-token-pool.ps1') `
      -BaseUrl $PublicBaseUrl -Count $TokenCount -OutFile $TokenPoolFile -Remote $Remote -SshKey $SshKey
  }
}
$poolSize = @(Get-Content $TokenPoolFile | Where-Object { $_.Trim().Length -gt 20 }).Count
"token_pool=$poolSize" | Add-Content $log
if ($poolSize -lt 1) { throw 'empty token pool' }

powershell -NoProfile -File (Join-Path $PSScriptRoot 'install-remote-tools.ps1') -Remote $Remote -SshKey $SshKey
& ssh -i $SshKey $Remote 'mkdir -p /opt/200gb-ssd/ugb-stress/k6 /opt/200gb-ssd/ugb-stress/out'
& scp -i $SshKey (Join-Path $PSScriptRoot 'k6\write-load.js') "${Remote}:/opt/200gb-ssd/ugb-stress/k6/write-load.js"
& scp -i $SshKey $TokenPoolFile "${Remote}:/opt/200gb-ssd/ugb-stress/token-pool.txt"

# Cap VUs to pool size so each VU maps 1:1 or few:1 without unique-key stampede.
$effectiveVUs = [Math]::Min($VUs, [Math]::Max(1, $poolSize))
"effective_vus=$effectiveVUs" | Add-Content $log

$k6Cmd = @"
set -euo pipefail
ulimit -n 65535 || true
export BASE='$($BaseUrl.TrimEnd('/'))'
export TREND_IDS='$TrendIds'
export ROOM_IDS='$RoomIds'
export TARGET_VUS=$effectiveVUs
export DURATION='$Duration'
export TOKEN_FILE=/opt/200gb-ssd/ugb-stress/token-pool.txt
/opt/200gb-ssd/ugb-stress/bin/k6 run --summary-export=/opt/200gb-ssd/ugb-stress/out/write-k6.json \
  /opt/200gb-ssd/ugb-stress/k6/write-load.js 2>&1 | tee /opt/200gb-ssd/ugb-stress/out/write-k6.txt
"@
$k6File = Join-Path $env:TEMP 'ugb-write-k6.sh'
[IO.File]::WriteAllText($k6File, ($k6Cmd -replace "`r`n", "`n"))
& scp -i $SshKey $k6File "${Remote}:/tmp/ugb-write-k6.sh"

Write-Host "== k6 write load vus=$effectiveVUs pool=$poolSize =="
$k6Out = & ssh -i $SshKey $Remote 'bash /tmp/ugb-write-k6.sh'
$k6Exit = $LASTEXITCODE
$k6Out | Tee-Object -FilePath (Join-Path $EvidenceDir 'write-k6.txt') | Out-Null
$k6Out | Add-Content $log
& scp -i $SshKey "${Remote}:/opt/200gb-ssd/ugb-stress/out/write-k6.json" (Join-Path $EvidenceDir 'write-k6.json')

$ready = Invoke-WebRequest -Uri ($PublicBaseUrl.TrimEnd('/') + '/ready') -UseBasicParsing -TimeoutSec 20
$ready.Content | Set-Content (Join-Path $EvidenceDir 'ready-mid.json') -Encoding UTF8
if ($ready.Content -notmatch '"status"\s*:\s*"ready"') {
  throw 'ready failed after write load'
}

if (-not $SkipRestore) {
  Write-Host '== restore-post-stress =='
  powershell -NoProfile -File (Join-Path $PSScriptRoot 'restore-post-stress.ps1') -Stamp $stamp -Remote $Remote -SshKey $SshKey
  "restore stamp=$stamp OK" | Add-Content $log
}

"done $(Get-Date -Format o) k6_exit=$k6Exit" | Add-Content $log
if ($k6Exit -ne 0) { throw "write load thresholds failed (k6 exit $k6Exit)" }
Write-Host "Write load finished → $EvidenceDir (stamp=$stamp)"
exit 0
