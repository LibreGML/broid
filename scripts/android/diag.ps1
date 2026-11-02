#Requires -Version 5.1
<#
.SYNOPSIS
  一键导出 logcat、meminfo、gfxinfo（尽力而为）。
.NOTES
  幂等：是。危险：否。
  用法: powershell -File .\scripts\android\diag.ps1 -OutDir evidence\...\iter-01 [-Serial <id>]
#>
param(
  [Parameter(Mandatory = $true)][string]$OutDir,
  [string]$Serial = '',
  [string]$Package = 'ge.mo.lin'
)
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

function Invoke-Adb {
  if ($Serial) { & adb -s $Serial @args } else { & adb @args }
}

$log = Join-Path $OutDir 'logcat.txt'
Invoke-Adb logcat -d -v time 2>&1 | Out-File -Encoding utf8 $log
Write-Host "wrote $log"

$mem = Join-Path $OutDir 'meminfo.txt'
Invoke-Adb shell dumpsys meminfo $Package 2>&1 | Out-File -Encoding utf8 $mem

$gfx = Join-Path $OutDir 'gfxinfo.txt'
Invoke-Adb shell dumpsys gfxinfo $Package 2>&1 | Out-File -Encoding utf8 $gfx

$act = Join-Path $OutDir 'activity.txt'
Invoke-Adb shell dumpsys activity activities 2>&1 | Out-File -Encoding utf8 $act

Write-Host "OK diag -> $OutDir (bugreport/tombstones may need manual root; skipped by default)"
exit 0
