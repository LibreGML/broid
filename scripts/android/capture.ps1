#Requires -Version 5.1
<#
.SYNOPSIS
  真机截图；可选短录屏。输出到指定目录。
.NOTES
  幂等：是（覆盖同名）。危险：否。
  用法:
    powershell -File .\scripts\android\capture.ps1 -OutDir evidence\...\iter-01 -Name shot-01
    powershell -File .\scripts\android\capture.ps1 -OutDir ... -Name rec -RecordSec 12
#>
param(
  [Parameter(Mandatory = $true)][string]$OutDir,
  [Parameter(Mandatory = $true)][string]$Name,
  [string]$Serial = '',
  [int]$RecordSec = 0
)
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

function AdbArgs { if ($Serial) { @('-s', $Serial) + $args } else { $args } }

if ($RecordSec -gt 0) {
  $remote = '/sdcard/ugb_rec.mp4'
  $local = Join-Path $OutDir ($Name + '.mp4')
  Write-Host "screenrecord ${RecordSec}s -> $local"
  $aa = AdbArgs shell screenrecord --time-limit $RecordSec $remote
  & adb.exe @aa
  $pa = AdbArgs pull $remote $local
  & adb.exe @pa
  if (-not (Test-Path $local) -or ((Get-Item $local).Length -lt 1000)) { throw 'record missing/too small' }
  Write-Host "OK $local"
  exit 0
}

$remote = '/sdcard/ugb_shot.png'
$local = Join-Path $OutDir ($Name + '.png')
$sa = AdbArgs shell screencap -p $remote
& adb.exe @sa
$pa = AdbArgs pull $remote $local
& adb.exe @pa
if (-not (Test-Path $local) -or ((Get-Item $local).Length -lt 1000)) { throw 'screenshot missing/too small' }
Write-Host "OK $local size=$([math]::Round((Get-Item $local).Length/1KB,1))KB"
exit 0
