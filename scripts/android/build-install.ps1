#Requires -Version 5.1
<#
.SYNOPSIS
  编译 Debug APK、安装到设备、force-stop 并冷启 SplashActivity。
.NOTES
  幂等：编译是；安装覆盖同签名 debug。危险：低（操作测试包 ge.mo.lin）。
  用法: powershell -NoProfile -File .\scripts\android\build-install.ps1 [-Serial <id>] [-SkipBuild]
  注意：必须调用 adb.exe（PowerShell 下函数名 Adb 会与 adb 命令撞名导致递归）。
#>
param(
  [string]$Serial = '',
  [switch]$SkipBuild
)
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
$android = Join-Path $root 'ugb-android'
$apk = Join-Path $android 'app\build\outputs\apk\debug\app-debug.apk'
$pkg = 'ge.mo.lin'
$launcher = 'ge.mo.lin/.SplashActivity'

if (-not $SkipBuild) {
  Write-Host '== assembleDebug =='
  Push-Location $android
  try {
    & .\gradlew.bat :app:assembleDebug --quiet
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  } finally { Pop-Location }
}

if (-not (Test-Path $apk)) { throw "APK missing: $apk" }
Write-Host "== install $apk =="
if ($Serial) { & adb.exe -s $Serial install -r $apk } else { & adb.exe install -r $apk }
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host '== force-stop + cold start =='
if ($Serial) {
  & adb.exe -s $Serial shell am force-stop $pkg
  & adb.exe -s $Serial shell am start -n $launcher
} else {
  & adb.exe shell am force-stop $pkg
  & adb.exe shell am start -n $launcher
}
Write-Host 'OK build-install'
exit 0
