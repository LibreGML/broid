#Requires -Version 5.1
<#
.SYNOPSIS
  业务写路径满载：backup → 多账号 k6 write → restore（L3），只在隔离环境/隔离库执行。
.DESCRIPTION
  #44.5：不再直接打生产库。写压测要求：
   - BaseUrl 指向隔离环境（生产域名默认拒绝，需显式 -AllowProduction 且仅用于只读验证）；
   - 恢复只进隔离库（-IsolatedDb，必须带隔离前缀）；
   - 备份/恢复每一步都检查 $LASTEXITCODE，失败立即中止，不带着坏快照往下打。
#>
param(
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [string]$BaseUrl = 'http://127.0.0.1:8080',
  [string]$PublicBaseUrl = '',
  [string]$AccessToken = '',
  [string]$TokenPoolFile = '',
  [string]$TrendIds = '80,72,66,65,63,62',
  [string]$RoomIds = '72,71,70,69,68,67,66,65',
  [int]$VUs = 100,
  [int]$TokenCount = 20,
  [string]$Duration = '90s',
  [string]$EvidenceDir = '',
  [string]$IsolatedDb = 'ugb_stress_write',
  [switch]$SkipRestore,
  [switch]$AllowProduction
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
. (Join-Path $PSScriptRoot 'stress-policy.ps1')
$IsolatedDb = Assert-StressIsolatedDb -Name $IsolatedDb

# 压测只打隔离环境：生产域名的写压测会改真实用户数据，默认拒绝（#44.5）。
$base = $BaseUrl.TrimEnd('/')
if ($base -match 'minip\.jsxzygb\.com' -and -not $AllowProduction) {
  throw "拒绝在生产域名上跑写压测：$BaseUrl（确需验证请显式 -AllowProduction，并只跑只读用例）"
}
if (-not $PublicBaseUrl) { $PublicBaseUrl = $BaseUrl }
if ($PublicBaseUrl -match 'minip\.jsxzygb\.com' -and -not $AllowProduction) {
  throw "拒绝用生产域名铸压测 token：$PublicBaseUrl（请指向隔离环境）"
}

$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$startedAt = (Get-Date).ToUniversalTime().ToString('yyyy-MM-dd HH:mm:ss')
if (-not $EvidenceDir) {
  $EvidenceDir = Join-Path $root ("evidence\{0}\concurrency\write-load" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
$log = Join-Path $EvidenceDir 'write-load-log.txt'
"start $(Get-Date -Format o) vus=$VUs duration=$Duration base=$base isolated_db=$IsolatedDb" | Set-Content $log -Encoding UTF8

Write-Host '== backup-pre-stress =='
& powershell -NoProfile -File (Join-Path $PSScriptRoot 'backup-pre-stress.ps1') -Stamp $stamp -Remote $Remote -SshKey $SshKey -IsolatedDb $IsolatedDb
# 快照失败还继续压测，测后就没有可恢复的基线：立即中止（#44.5）。
if ($LASTEXITCODE -ne 0) { throw "backup-pre-stress failed (exit $LASTEXITCODE) — BLOCKED before stress" }
"backup stamp=$stamp ok" | Add-Content $log

if (-not $TokenPoolFile) {
  # token 是凭据：池文件放独立目录（不入仓），证据目录只留摘要。
  $TokenPoolFile = Join-Path $root ("server-handoff\stress\tokens\{0}\pool.txt" -f $stamp)
}
if (-not (Test-Path $TokenPoolFile)) {
  if ($AccessToken) {
    [IO.File]::WriteAllText($TokenPoolFile, $AccessToken)
  } else {
    $poolArgs = @{
      BaseUrl = $PublicBaseUrl
      Count   = $TokenCount
      OutFile = $TokenPoolFile
      Remote  = $Remote
      SshKey  = $SshKey
    }
    if ($AllowProduction) { $poolArgs.AllowProduction = $true }
    & powershell -NoProfile -File (Join-Path $PSScriptRoot 'mint-stress-token-pool.ps1') @poolArgs
    if ($LASTEXITCODE -ne 0) { throw "mint-stress-token-pool failed (exit $LASTEXITCODE)" }
  }
}
$poolSize = @(Get-Content $TokenPoolFile | Where-Object { $_.Trim().Length -gt 20 }).Count
"token_pool=$poolSize" | Add-Content $log
if ($poolSize -lt 1) { throw 'empty token pool' }

& powershell -NoProfile -File (Join-Path $PSScriptRoot 'install-remote-tools.ps1') -Remote $Remote -SshKey $SshKey
if ($LASTEXITCODE -ne 0) { throw "install-remote-tools failed (exit $LASTEXITCODE)" }
& ssh -i $SshKey $Remote 'mkdir -p /opt/200gb-ssd/ugb-stress/k6 /opt/200gb-ssd/ugb-stress/out'
if ($LASTEXITCODE -ne 0) { throw 'remote mkdir failed' }
& scp -i $SshKey (Join-Path $PSScriptRoot 'k6/write-load.js') "${Remote}:/opt/200gb-ssd/ugb-stress/k6/write-load.js"
if ($LASTEXITCODE -ne 0) { throw 'upload write-load.js failed' }
& scp -i $SshKey $TokenPoolFile "${Remote}:/opt/200gb-ssd/ugb-stress/token-pool.txt"
if ($LASTEXITCODE -ne 0) { throw 'upload token pool failed' }

# Cap VUs to pool size so each VU maps 1:1 or few:1 without unique-key stampede.
$effectiveVUs = [Math]::Min($VUs, [Math]::Max(1, $poolSize))
"effective_vus=$effectiveVUs" | Add-Content $log

$k6Cmd = @"
set -euo pipefail
ulimit -n 65535 || true
export BASE='$($base)'
export TREND_IDS='$TrendIds'
export ROOM_IDS='$RoomIds'
export TARGET_VUS=$effectiveVUs
export DURATION='$Duration'
export TOKEN_FILE=/opt/200gb-ssd/ugb-stress/token-pool.txt
/opt/200gb-ssd/ugb-stress/bin/k6 run --summary-export=/opt/200gb-ssd/ugb-stress/out/write-k6.json `
  /opt/200gb-ssd/ugb-stress/k6/write-load.js 2>&1 | tee /opt/200gb-ssd/ugb-stress/out/write-k6.txt
"@
$k6File = Join-Path $env:TEMP 'ugb-write-k6.sh'
[IO.File]::WriteAllText($k6File, ($k6Cmd -replace "`r`n", "`n"))
& scp -i $SshKey $k6File "${Remote}:/tmp/ugb-write-k6.sh"
if ($LASTEXITCODE -ne 0) { throw 'upload k6 runner failed' }

Write-Host "== k6 write load vus=$effectiveVUs pool=$poolSize base=$base =="
$k6Out = & ssh -i $SshKey $Remote 'bash /tmp/ugb-write-k6.sh'
$k6Exit = $LASTEXITCODE
$k6Out | Tee-Object -FilePath (Join-Path $EvidenceDir 'write-k6.txt') | Out-Null
$k6Out | Add-Content $log
& scp -i $SshKey "${Remote}:/opt/200gb-ssd/ugb-stress/out/write-k6.json" (Join-Path $EvidenceDir 'write-k6.json')

$ready = Invoke-WebRequest -Uri ($base + '/ready') -UseBasicParsing -TimeoutSec 20
$ready.Content | Set-Content (Join-Path $EvidenceDir 'ready-mid.json') -Encoding UTF8
if ($ready.Content -notmatch '"status"\s*:\s*"ready"') {
  throw 'ready failed after write load'
}

if (-not $SkipRestore) {
  Write-Host '== restore-post-stress =='
  & powershell -NoProfile -File (Join-Path $PSScriptRoot 'restore-post-stress.ps1') -Stamp $stamp -Remote $Remote -SshKey $SshKey -IsolatedDb $IsolatedDb -StartedAt $startedAt
  if ($LASTEXITCODE -ne 0) { throw "restore-post-stress failed (exit $LASTEXITCODE)" }
  "restore stamp=$stamp OK" | Add-Content $log
}

# 把压测窗口登记进 manifest：恢复/清理只按这个窗口与专用账号做（#44.8）。
$manifestPath = Join-Path $root "server-handoff\stress\$stamp\manifest.json"
$manifest = Read-StressManifest -Path $manifestPath
$manifest | Add-Member -NotePropertyName started_at -NotePropertyValue $startedAt -Force
$manifest | Add-Member -NotePropertyName base_url -NotePropertyValue $base -Force
$manifest | Add-Member -NotePropertyName accounts -NotePropertyValue (@(Get-StressAccountPhones) -join ',') -Force
$manifest | ConvertTo-Json | Set-Content -LiteralPath $manifestPath -Encoding UTF8

"done $(Get-Date -Format o) k6_exit=$k6Exit" | Add-Content $log
if ($k6Exit -ne 0) { throw "write load thresholds failed (k6 exit $k6Exit)" }
Write-Host "Write load finished → $EvidenceDir (stamp=$stamp)"
exit 0
