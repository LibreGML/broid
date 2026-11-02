#Requires -Version 5.1
<#
.SYNOPSIS
  Android 闭环环境自检：adb、设备在线、gradlew、APK 构建链入口。
.NOTES
  幂等：是。危险：否。
  用法: powershell -NoProfile -File .\scripts\android\env-check.ps1 [-Serial <id>]
#>
param([string]$Serial = '')
$ErrorActionPreference = 'Stop'

function Get-RepoRoot {
  $d = $PSScriptRoot
  while ($d -and -not (Test-Path (Join-Path $d 'AGENTS.md'))) {
    $p = Split-Path -Parent $d
    if ($p -eq $d) { break }
    $d = $p
  }
  return $d
}

$root = Get-RepoRoot
$fail = 0
function Ok($m) { Write-Host "[OK] $m" }
function Bad($m) { Write-Host "[FAIL] $m"; $script:fail++ }

Write-Host '== android env-check =='
$gw = Join-Path $root 'ugb-android\gradlew.bat'
if (Test-Path $gw) { Ok 'gradlew.bat' } else { Bad 'missing ugb-android/gradlew.bat' }

$lp = Join-Path $root 'ugb-android\local.properties'
if ((Test-Path $lp) -and ((Get-Content -Raw $lp) -match 'sdk\.dir=')) { Ok 'local.properties sdk.dir' }
else { Bad 'local.properties / sdk.dir' }

try {
  $null = & adb version 2>&1
  Ok 'adb on PATH'
} catch { Bad 'adb not found' }

$devs = & adb devices 2>&1 | Where-Object { $_ -match "`tdevice$" }
if ($Serial) {
  $hit = $devs | Where-Object { $_ -match [regex]::Escape($Serial) }
  if ($hit) { Ok "device $Serial online" } else { Bad "serial $Serial not in device state" }
} elseif ($devs -and $devs.Count -ge 1) {
  Ok ("devices: " + (($devs | ForEach-Object { ($_ -split "\s+")[0] }) -join ', '))
} else {
  Bad 'no adb device online (need real device)'
}

$pkg = 'ge.mo.lin'
$launcher = 'ge.mo.lin/.SplashActivity'
Ok "package=$pkg launcher=$launcher (from project docs)"

if ($fail -gt 0) {
  Write-Host "env-check FAILED ($fail). See docs/workflow/android-device-env.md"
  exit 1
}
Write-Host 'env-check PASSED'
exit 0
