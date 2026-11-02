#Requires -Version 5.1
<#
.SYNOPSIS
  GET 公网 /ready（或自定义 Base）。
.NOTES
  幂等：是。危险：否。
  用法: powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1 [-BaseUrl https://minip.jsxzygb.com/ugb-api]
#>
param(
  [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api'
)
$ErrorActionPreference = 'Stop'
$url = $BaseUrl.TrimEnd('/') + '/ready'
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
