#Requires -Version 5.1
<#
.SYNOPSIS
  打印 ugb-api 指标汇总（QPS / 延迟 / 5xx）。指标端点不对公网开放，本脚本经 SSH 在生产主机的回环地址上取数。
.NOTES
  幂等：是。危险：否（只读 GET）。
  需要: 生产 SSH 密钥（路径见 docs/ops/credentials-ledger.md）
  用法: powershell -NoProfile -File .\scripts\diagnose\metrics-check.ps1 [-Remote root@host] [-SshKey <path>]
  指定副本或看 Prometheus 文本: scripts\diagnose\metrics-fetch.ps1
#>
param(
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
$fetch = Join-Path $PSScriptRoot 'metrics-fetch.ps1'
Write-Host "metrics via ssh $Remote (host loopback 127.0.0.1:8080, either replica)"
try {
  Write-Output (& $fetch -Format json -Target lb -Remote $Remote -SshKey $SshKey)
  exit 0
} catch {
  Write-Host $_.Exception.Message
  exit 1
}
