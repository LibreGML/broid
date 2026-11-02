#Requires -Version 5.1
<#
.SYNOPSIS
  dump uiautomator 树并解析 text/content-desc → 中心坐标。
.NOTES
  幂等：是。危险：否。
  用法: powershell -File .\scripts\android\ui-dump.ps1 -OutDir evidence\...\iter-01 [-Filter 访客]
#>
param(
  [Parameter(Mandatory = $true)][string]$OutDir,
  [string]$Serial = '',
  [string]$Filter = ''
)
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$remote = '/sdcard/uidump.xml'
$local = Join-Path $OutDir 'ui.xml'

if ($Serial) {
  & adb.exe -s $Serial shell uiautomator dump $remote
  & adb.exe -s $Serial pull $remote $local
} else {
  & adb.exe shell uiautomator dump $remote
  & adb.exe pull $remote $local
}
if (-not (Test-Path $local)) { throw 'ui dump failed' }

$xml = Get-Content -Raw -Encoding UTF8 $local
$pattern = 'text="([^"]*)"[^>]*content-desc="([^"]*)"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"'
# uiautomator attribute order varies — also match bounds then text
$rx = [regex]'text="(?<t>[^"]*)"[^>]*bounds="\[(?<x1>\d+),(?<y1>\d+)\]\[(?<x2>\d+),(?<y2>\d+)\]"'
$rx2 = [regex]'content-desc="(?<t>[^"]*)"[^>]*bounds="\[(?<x1>\d+),(?<y1>\d+)\]\[(?<x2>\d+),(?<y2>\d+)\]"'
$out = Join-Path $OutDir 'ui-elements.txt'
$lines = New-Object System.Collections.Generic.List[string]
foreach ($m in $rx.Matches($xml)) {
  $t = $m.Groups['t'].Value
  if ([string]::IsNullOrWhiteSpace($t)) { continue }
  if ($Filter -and ($t -notlike "*$Filter*")) { continue }
  $cx = [int](([int]$m.Groups['x1'].Value + [int]$m.Groups['x2'].Value) / 2)
  $cy = [int](([int]$m.Groups['y1'].Value + [int]$m.Groups['y2'].Value) / 2)
  $lines.Add("text=$t center=($cx,$cy)")
}
foreach ($m in $rx2.Matches($xml)) {
  $t = $m.Groups['t'].Value
  if ([string]::IsNullOrWhiteSpace($t)) { continue }
  if ($Filter -and ($t -notlike "*$Filter*")) { continue }
  $cx = [int](([int]$m.Groups['x1'].Value + [int]$m.Groups['x2'].Value) / 2)
  $cy = [int](([int]$m.Groups['y1'].Value + [int]$m.Groups['y2'].Value) / 2)
  $lines.Add("desc=$t center=($cx,$cy)")
}
$lines | Set-Content -Encoding UTF8 $out
Write-Host "OK $local ; elements=$($lines.Count) -> $out"
$lines | Select-Object -First 40 | ForEach-Object { Write-Host $_ }
exit 0
