#Requires -Version 5.1
<#
.SYNOPSIS
  包装 ugb-server/deploy/deploy.ps1 生产部署。
.NOTES
  幂等：否。切换生产镜像（有 rollback）。
  **自部署强制**：ugb-server 行为变更时本会话必须执行本脚本；「危险」≠「等用户催」。
  规范: docs/workflow/server-autodeploy.md · AGENTS.md §7.5
  需要: %USERPROFILE%\.ssh\id_ed25519_1panel
  用法: powershell -NoProfile -File .\scripts\deploy\deploy-server.ps1 [-PackageOnly]
#>
param([switch]$PackageOnly)
$ErrorActionPreference = 'Stop'

function Get-RepoRoot {
  $d = $PSScriptRoot
  while ($d -and -not (Test-Path (Join-Path $d 'AGENTS.md'))) {
    $parent = Split-Path -Parent $d
    if ($parent -eq $d) { break }
    $d = $parent
  }
  if (-not (Test-Path (Join-Path $d 'AGENTS.md'))) { throw 'Cannot locate repo root.' }
  return $d
}

$root = Get-RepoRoot
$deploy = Join-Path $root 'ugb-server\deploy\deploy.ps1'
if (-not (Test-Path $deploy)) { throw "missing $deploy" }
Write-Host 'AUTO-DEPLOY: production ugb-server (rollback available)' -ForegroundColor Cyan
if ($PackageOnly) {
  Write-Host 'NOTE: -PackageOnly is NOT a complete deliverable for behavior changes' -ForegroundColor Yellow
  & $deploy -PackageOnly
} else {
  & $deploy
}
exit $LASTEXITCODE
