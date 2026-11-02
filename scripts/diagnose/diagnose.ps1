#Requires -Version 5.1
<#
.SYNOPSIS
  一键诊断：prepare-env + ready-check + 可选 go/android 快检开关。
.NOTES
  幂等：是。危险：否。
  用法: powershell -NoProfile -File .\scripts\diagnose\diagnose.ps1 [-SkipBuild]
#>
param([switch]$SkipBuild)
$ErrorActionPreference = 'Continue'
$fail = 0

function Get-RepoRoot {
  $d = $PSScriptRoot
  while ($d -and -not (Test-Path (Join-Path $d 'AGENTS.md'))) {
    $parent = Split-Path -Parent $d
    if ($parent -eq $d) { break }
    $d = $parent
  }
  return $d
}

$root = Get-RepoRoot
Write-Host '== diagnose: prepare-env =='
& (Join-Path $root 'scripts\bootstrap\prepare-env.ps1')
if ($LASTEXITCODE -ne 0) { $fail++ }

Write-Host '== diagnose: ready-check =='
& (Join-Path $root 'scripts\diagnose\ready-check.ps1')
if ($LASTEXITCODE -ne 0) { $fail++ }

if (-not $SkipBuild) {
  Write-Host '== diagnose: go build (quick) =='
  & (Join-Path $root 'scripts\build\verify-server.ps1')
  if ($LASTEXITCODE -ne 0) { $fail++ }
}

if ($fail -gt 0) {
  Write-Host "diagnose finished with $fail failure(s). See docs/ops/troubleshooting.md"
  exit 1
}
Write-Host 'diagnose OK'
exit 0
