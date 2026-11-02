#Requires -Version 5.1
<#
.SYNOPSIS
  GET 公网 /metrics，打印 QPS / P95 / 5xx（阶段 0 观测）。
#>
param(
  [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api'
)
$ErrorActionPreference = 'Stop'
$url = $BaseUrl.TrimEnd('/') + '/metrics'
Write-Host "GET $url"
try {
  $resp = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 20
  Write-Host "Status: $($resp.StatusCode)"
  Write-Host $resp.Content
  if ($resp.StatusCode -ge 200 -and $resp.StatusCode -lt 300) { exit 0 }
  exit 1
} catch {
  Write-Host $_.Exception.Message
  exit 1
}
