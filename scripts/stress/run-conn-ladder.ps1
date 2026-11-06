#Requires -Version 5.1
<#
.SYNOPSIS
  vegeta + k6 万级长连接阶梯：1k → 5k → 10k（默认在生产机打 127.0.0.1:8080）。
#>
param(
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [string]$BaseUrl = 'http://127.0.0.1:8080',
  [string]$Levels = '1000,5000,10000',
  [string]$EvidenceDir = '',
  [string]$AccessToken = '',
  [string]$AuthPath = '/api/ugb/trends?limit=20',
  [switch]$SkipK6,
  [switch]$SkipVegeta
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
if (-not $EvidenceDir) {
  $EvidenceDir = Join-Path $root ("evidence\{0}\concurrency\conn-ladder" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
$log = Join-Path $EvidenceDir 'conn-ladder-log.txt'
"start $(Get-Date -Format o) base=$BaseUrl levels=$Levels" | Set-Content -LiteralPath $log -Encoding UTF8

powershell -NoProfile -File (Join-Path $PSScriptRoot 'install-remote-tools.ps1') -Remote $Remote -SshKey $SshKey
& ssh -i $SshKey $Remote 'mkdir -p /opt/200gb-ssd/ugb-stress/k6 /opt/200gb-ssd/ugb-stress/out'
& scp -i $SshKey (Join-Path $PSScriptRoot 'k6\read-hold.js') "${Remote}:/opt/200gb-ssd/ugb-stress/k6/read-hold.js"
if ($LASTEXITCODE -ne 0) { throw 'upload k6 script failed' }

if ($AccessToken) {
  $tmpTok = Join-Path $env:TEMP 'ugb-stress-token.txt'
  [IO.File]::WriteAllText($tmpTok, $AccessToken)
  & scp -i $SshKey $tmpTok "${Remote}:/opt/200gb-ssd/ugb-stress/token.txt"
  Remove-Item $tmpTok -Force -ErrorAction SilentlyContinue
}

$levelList = @()
foreach ($p in ($Levels -split '[,;\s]+')) {
  if (-not [string]::IsNullOrWhiteSpace($p)) { $levelList += [int]$p }
}
if ($levelList.Count -lt 1) { $levelList = @(1000, 5000, 10000) }

function Test-RemoteReady {
  $out = & ssh -i $SshKey $Remote "curl -fsS --max-time 5 '$($BaseUrl.TrimEnd('/'))/ready'"
  return ($out -match '"status"\s*:\s*"ready"')
}

$baseTrim = $BaseUrl.TrimEnd('/')

foreach ($n in $levelList) {
  if (-not (Test-RemoteReady)) {
    "CIRCUIT open: ready failed before n=$n" | Add-Content $log
    throw "Circuit breaker: /ready failed before $n"
  }

  if (-not $SkipVegeta) {
    # max-workers=N 打开 N 条长连接；QPS 封顶 3000 避免 4c 主机被吞吐打出假 503。
    $vegRate = [Math]::Min($n, 3000)
    $vegCmd = @"
set -euo pipefail
ulimit -n 65535 || true
BASE='$baseTrim'
OUT=/opt/200gb-ssd/ugb-stress/out/vegeta-$n.bin
echo "GET `$BASE/ready" | /opt/200gb-ssd/ugb-stress/bin/vegeta attack \
  -rate=$vegRate/1s -max-workers=$n -duration=45s -keepalive -timeout=15s -output=`$OUT
/opt/200gb-ssd/ugb-stress/bin/vegeta report -type=text `$OUT | tee /opt/200gb-ssd/ugb-stress/out/vegeta-$n.txt
/opt/200gb-ssd/ugb-stress/bin/vegeta report -type=json `$OUT > /opt/200gb-ssd/ugb-stress/out/vegeta-$n.json
"@
    $vegFile = Join-Path $env:TEMP "ugb-vegeta-$n.sh"
    [IO.File]::WriteAllText($vegFile, ($vegCmd -replace "`r`n", "`n"))
    & scp -i $SshKey $vegFile "${Remote}:/tmp/ugb-vegeta-$n.sh"
    $vegOut = & ssh -i $SshKey $Remote "bash /tmp/ugb-vegeta-$n.sh"
    $vegOut | Tee-Object -FilePath (Join-Path $EvidenceDir "vegeta-$n.txt") | Out-Null
    $vegOut | Add-Content $log
    & scp -i $SshKey "${Remote}:/opt/200gb-ssd/ugb-stress/out/vegeta-$n.json" (Join-Path $EvidenceDir "vegeta-$n.json")

    $jpath = Join-Path $EvidenceDir "vegeta-$n.json"
    if (Test-Path $jpath) {
      $vj = Get-Content $jpath -Raw | ConvertFrom-Json
      $success = [double]$vj.success
      $p95ns = [double]$vj.latencies.'95th'
      $p95ms = [math]::Round($p95ns / 1e6, 1)
      $line = "vegeta n=$n success={0:P2} p95={1}ms" -f $success, $p95ms
      $line | Add-Content $log
      Write-Host $line
      if ($success -lt 0.95) {
        "CIRCUIT open: vegeta n=$n" | Add-Content $log
        throw "Circuit breaker: vegeta success < 95% at n=$n"
      }
    }
  }

  if (-not $SkipK6) {
    $pathArg = '/ready'
    $tokLine = 'export TOKEN=""'
    if ($AccessToken) {
      $pathArg = $AuthPath
      $tokLine = 'export TOKEN=$(cat /opt/200gb-ssd/ugb-stress/token.txt)'
    }
    $hold = 2
    if ($n -ge 5000) { $hold = 3 }
    if ($n -ge 10000) { $hold = 4 }
    $k6Cmd = @"
set -euo pipefail
ulimit -n 65535 || true
$tokLine
export BASE='$baseTrim'
export K6_HTTP_PATH='$pathArg'
export TARGET_VUS=$n
export HOLD_SEC=$hold
export HOLD_DURATION=45s
/opt/200gb-ssd/ugb-stress/bin/k6 run --summary-export=/opt/200gb-ssd/ugb-stress/out/k6-$n.json \
  /opt/200gb-ssd/ugb-stress/k6/read-hold.js 2>&1 | tee /opt/200gb-ssd/ugb-stress/out/k6-$n.txt
"@
    $k6File = Join-Path $env:TEMP "ugb-k6-$n.sh"
    [IO.File]::WriteAllText($k6File, ($k6Cmd -replace "`r`n", "`n"))
    & scp -i $SshKey $k6File "${Remote}:/tmp/ugb-k6-$n.sh"
    $k6Out = & ssh -i $SshKey $Remote "bash /tmp/ugb-k6-$n.sh"
    $exit = $LASTEXITCODE
    $k6Out | Tee-Object -FilePath (Join-Path $EvidenceDir "k6-$n.txt") | Out-Null
    $k6Out | Add-Content $log
    & scp -i $SshKey "${Remote}:/opt/200gb-ssd/ugb-stress/out/k6-$n.json" (Join-Path $EvidenceDir "k6-$n.json")
    if ($exit -ne 0) {
      "CIRCUIT open: k6 exit=$exit n=$n" | Add-Content $log
      throw "Circuit breaker: k6 failed at n=$n (exit $exit)"
    }
  }

  if (-not (Test-RemoteReady)) {
    "CIRCUIT open: ready failed after n=$n" | Add-Content $log
    throw "Circuit breaker: /ready failed after $n"
  }
}

& ssh -i $SshKey $Remote "curl -fsS --max-time 5 '$baseTrim/metrics'" |
  Set-Content -LiteralPath (Join-Path $EvidenceDir 'metrics-after.json') -Encoding UTF8

"done $(Get-Date -Format o)" | Add-Content $log
Write-Host "Conn ladder finished → $EvidenceDir"
exit 0
