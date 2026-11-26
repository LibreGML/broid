#Requires -Version 5.1
<#
.SYNOPSIS
  Assert that ugb-api metrics cannot be fetched from the public Internet. Needs no credentials.
.DESCRIPTION
  Sends /ugb-api/metrics and a set of path variants with curl.exe --path-as-is, so the exact
  bytes reach the site's nginx, and fails if any response carries metric content. Also checks
  that the restriction did not spill over to /ugb-api/ready.
.NOTES
  Idempotent: yes. Destructive: no (read-only GET requests).
  Usage: powershell -NoProfile -File .\scripts\security\metrics-exposure-smoke.ps1 [-EvidencePath <file>]
#>
param(
  [string]$BaseUrl = 'https://minip.jsxzygb.com',
  [string]$EvidencePath
)
$ErrorActionPreference = 'Stop'
$curl = Get-Command curl.exe -ErrorAction SilentlyContinue
if (-not $curl) { throw 'curl.exe is required (ships with Windows 10 1803 and later).' }
$base = $BaseUrl.TrimEnd('/')
$markers = @('"uptimeSec"', 'ugb_http_requests_total', '# TYPE ugb_')
$prometheusAccept = 'application/openmetrics-text; version=1.0.0,text/plain;version=0.0.4;q=0.5,*/*;q=0.1'
$variants = @(
  @{ path = '/ugb-api/metrics'; accept = $null },
  @{ path = '/ugb-api/metrics?format=prometheus'; accept = $null },
  @{ path = '/ugb-api/metrics'; accept = $prometheusAccept },
  @{ path = '/ugb-api/metrics/'; accept = $null },
  @{ path = '/ugb-api/%6detrics'; accept = $null },
  @{ path = '/ugb-api/./metrics'; accept = $null },
  @{ path = '/ugb-api/x/../metrics'; accept = $null },
  @{ path = '//ugb-api/metrics'; accept = $null },
  @{ path = '/ugb-api/METRICS'; accept = $null }
)
$tempFile = [IO.Path]::GetTempFileName()
$results = New-Object System.Collections.Generic.List[object]
$exposed = 0
try {
  foreach ($variant in $variants) {
    $arguments = @('-s', '--path-as-is', '--max-time', '25', '-o', $tempFile, '-w', '%{http_code}')
    # Parenthesised on purpose: in PowerShell the comma binds tighter than +, so without the
    # brackets the header value would become a second URL for curl.
    if ($variant.accept) { $arguments += @('-H', ('Accept: ' + $variant.accept)) }
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
      $status = & $curl.Source @arguments ($base + $variant.path)
      $failed = ($LASTEXITCODE -ne 0)
    } finally { $ErrorActionPreference = $previous }
    $body = ''
    if (Test-Path -LiteralPath $tempFile) { $body = Get-Content -LiteralPath $tempFile -Raw -ErrorAction SilentlyContinue }
    $leaked = $false
    foreach ($marker in $markers) { if ($body -and $body.Contains($marker)) { $leaked = $true } }
    $label = $variant.path
    if ($variant.accept) { $label = $label + ' (Prometheus Accept)' }
    $passed = (-not $leaked)
    if ($leaked) { $exposed++ }
    $results.Add([pscustomobject]@{ path = $label; status = "$status"; leaked = $leaked; requestFailed = $failed })
    if ($passed) { Write-Output "PASS not exposed  HTTP $status  $label" }
    else { Write-Output "FAIL EXPOSED       HTTP $status  $label" }
  }
} finally {
  Remove-Item -LiteralPath $tempFile -Force -ErrorAction SilentlyContinue
}

# The restriction must not spill over to the readiness probe used by CD and uptime checks.
$readyStatus = '000'
$previous = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
try {
  $readyStatus = & $curl.Source -s --max-time 25 -o NUL -w '%{http_code}' ($base + '/ugb-api/ready')
} finally { $ErrorActionPreference = $previous }
$readyOk = ($readyStatus -eq '200')
if ($readyOk) { Write-Output "PASS ready still public  HTTP $readyStatus  /ugb-api/ready" }
else { Write-Output "FAIL ready unreachable  HTTP $readyStatus  /ugb-api/ready" }

if ($EvidencePath) {
  $evidence = [ordered]@{
    at = (Get-Date).ToString('o'); baseUrl = $base; kind = 'metrics-exposure-smoke'
    exposed = $exposed; readyStatus = $readyStatus; results = $results.ToArray()
  }
  $evidence | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $EvidencePath -Encoding UTF8
}
if ($exposed -gt 0 -or -not $readyOk) { exit 1 }
exit 0
