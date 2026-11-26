#Requires -Version 5.1
<#
.SYNOPSIS
  阶梯压测 S0–S5（Invoke-WebRequest 并发近似）；错误率 >5% 或 /ready 失败则熔断。
.NOTES
  仅使用压测 Header；默认不对写路径冲顶。
  真·万级长连接请用 run-conn-ladder.ps1（vegeta/k6）；写满载用 run-write-load.ps1。
#>
param(
  [Parameter(Mandatory = $false)]
  [int]$MaxStage = 2,
  # CSV string avoids powershell -File array mangling (e.g. 10,20,40 → 102040).
  [Parameter(Mandatory = $false)]
  [string]$Levels = '100,500,2000',
  [Parameter(Mandatory = $false)]
  [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api',
  [Parameter(Mandatory = $false)]
  [string]$EvidenceDir = '',
  [Parameter(Mandatory = $false)]
  [string]$AccessToken = '',
  # Used only to fetch the after-run metrics snapshot: /metrics is not reachable from the public Internet.
  [Parameter(Mandatory = $false)]
  [string]$Remote = 'root@124.220.198.219',
  [Parameter(Mandatory = $false)]
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $EvidenceDir) {
  $EvidenceDir = Join-Path $root ("evidence\{0}\concurrency\ladder" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Path $EvidenceDir -Force | Out-Null
$LevelList = @()
foreach ($part in ($Levels -split '[,;\s]+')) {
  if ([string]::IsNullOrWhiteSpace($part)) { continue }
  $LevelList += [int]$part
}
if ($LevelList.Count -lt 1) { $LevelList = @(20, 40) }

function Test-Ready {
  $root = if ([string]::IsNullOrWhiteSpace($BaseUrl)) { 'https://minip.jsxzygb.com/ugb-api' } else { $BaseUrl }
  $uri = $root.TrimEnd('/') + '/ready'
  Write-Host ("ready-check uri=" + $uri)
  try {
    $r = Invoke-WebRequest -Uri $uri -UseBasicParsing -TimeoutSec 15
    $ok = ($r.StatusCode -ge 200 -and $r.StatusCode -lt 300 -and ([string]$r.Content -match '"status"\s*:\s*"ready"'))
    Write-Host ("ready-check ok=" + $ok + " status=" + $r.StatusCode)
    return $ok
  } catch {
    Write-Host ("ready-check error: " + $_.Exception.Message)
    return $false
  }
}

function Invoke-Burst {
  param([string]$Path, [int]$Concurrency, [string]$Method = 'GET', [hashtable]$Headers = @{})
  $ok = 0; $fail = 0; $lat = New-Object System.Collections.Generic.List[double]
  $uri = $BaseUrl.TrimEnd('/') + $Path
  # RunspacePool avoids Start-Job process tax so p95 reflects network/API, not PowerShell job churn.
  $pool = [runspacefactory]::CreateRunspacePool(1, [Math]::Max(1, $Concurrency))
  $pool.Open()
  $handles = @()
  for ($i = 0; $i -lt $Concurrency; $i++) {
    $ps = [powershell]::Create().AddScript({
      param($u, $m, $h)
      $sw = [Diagnostics.Stopwatch]::StartNew()
      try {
        $resp = Invoke-WebRequest -Uri $u -Method $m -Headers $h -UseBasicParsing -TimeoutSec 15
        $sw.Stop()
        return @{ ok = ($resp.StatusCode -ge 200 -and $resp.StatusCode -lt 500); ms = $sw.Elapsed.TotalMilliseconds }
      } catch {
        $sw.Stop()
        return @{ ok = $false; ms = $sw.Elapsed.TotalMilliseconds }
      }
    }).AddArgument($uri).AddArgument($Method).AddArgument($Headers)
    $ps.RunspacePool = $pool
    $handles += @{ ps = $ps; async = $ps.BeginInvoke() }
  }
  foreach ($h in $handles) {
    $r = $h.ps.EndInvoke($h.async)
    $h.ps.Dispose()
    if ($r.ok) { $ok++ } else { $fail++ }
    $lat.Add([double]$r.ms) | Out-Null
  }
  $pool.Close(); $pool.Dispose()
  $sorted = $lat | Sort-Object
  $p95 = 0
  if ($sorted.Count -gt 0) { $p95 = $sorted[[Math]::Floor(($sorted.Count - 1) * 0.95)] }
  return @{ ok = $ok; fail = $fail; p95 = [math]::Round($p95, 1); errRate = if (($ok + $fail) -gt 0) { $fail / ($ok + $fail) } else { 1 } }
}

$headers = @{ 'X-Ugb-Stress' = '1' }
if ($AccessToken) { $headers['Authorization'] = "Bearer $AccessToken" }

$log = Join-Path $EvidenceDir 'ladder-log.txt'
"start $(Get-Date -Format o) maxStage=$MaxStage" | Set-Content -LiteralPath $log -Encoding UTF8

$stages = @(
  @{ name = 'S0'; path = '/ready'; auth = $false },
  # S1 used to hit the public /metrics (unauthenticated and not IP-limited). /metrics is no longer
  # reachable from the public Internet, so S1 is gone. S0 and S2 keep their names so that older
  # evidence stays comparable.
  @{ name = 'S2'; path = '/api/ugb/trends?limit=20'; auth = $true }
)

foreach ($stage in $stages) {
  $idx = [int]($stage.name.Substring(1))
  if ($idx -gt $MaxStage) { break }
  foreach ($n in $LevelList) {
    if (-not (Test-Ready)) {
      "CIRCUIT open: ready failed before $($stage.name) n=$n" | Add-Content $log
      throw "Circuit breaker: /ready failed"
    }
    $h = @{} + $headers
    if ($stage.auth -and -not $AccessToken) {
      "skip $($stage.name) n=$n (no token)" | Add-Content $log
      continue
    }
    # Cap Runspace fan-out on the agent host; dual replica still absorbs the burst.
    $burst = [Math]::Min($n, 200)
    $result = Invoke-Burst -Path $stage.path -Concurrency $burst -Headers $h
    $line = "{0} n={1} burst={2} ok={3} fail={4} p95={5} errRate={6}" -f $stage.name, $n, $burst, $result.ok, $result.fail, $result.p95, ('{0:P2}' -f $result.errRate)
    $line | Add-Content $log
    Write-Host $line
    if ($result.errRate -gt 0.05) {
      "CIRCUIT open: errRate>$($result.errRate) at $line" | Add-Content $log
      throw "Circuit breaker: error rate > 5%"
    }
  }
}

# One snapshot per replica: through the lb the request lands on either replica, so before/after
# snapshots would not be comparable.
try {
  & (Join-Path $root 'scripts\diagnose\metrics-fetch.ps1') -Format json -Target all -Remote $Remote -SshKey $SshKey |
    Set-Content -LiteralPath (Join-Path $EvidenceDir 'metrics-after.json') -Encoding UTF8
} catch { '{"status":"unavailable"}' | Set-Content (Join-Path $EvidenceDir 'metrics-after.json') }

"done $(Get-Date -Format o)" | Add-Content $log
Write-Host "Ladder finished → $EvidenceDir"
exit 0
