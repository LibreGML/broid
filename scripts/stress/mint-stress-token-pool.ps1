#Requires -Version 5.1
<#
.SYNOPSIS
  批量铸造压测池 Bearer（多手机号），供 k6 写满载避免同用户撞唯一键。
#>
param(
  [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api',
  [string]$PhoneStart = '13800009991',
  [int]$Count = 20,
  [string]$OutFile = '',
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
if (-not $OutFile) {
  $OutFile = Join-Path $root ("evidence\{0}\concurrency\stress-token-pool.txt" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Force -Path (Split-Path $OutFile) | Out-Null

$tokens = New-Object System.Collections.Generic.List[string]
$startNum = [int64]$PhoneStart
for ($i = 0; $i -lt $Count; $i++) {
  $phone = ($startNum + $i).ToString()
  $tmp = Join-Path $env:TEMP ("ugb-stress-tok-$phone.txt")
  try {
    powershell -NoProfile -File (Join-Path $PSScriptRoot 'mint-stress-token.ps1') `
      -BaseUrl $BaseUrl -Phone $phone -OutFile $tmp -Remote $Remote -SshKey $SshKey | Out-Host
    $t = [IO.File]::ReadAllText($tmp).Trim()
    if ($t.Length -gt 20) { $tokens.Add($t) | Out-Null }
  } catch {
    Write-Host ("mint fail phone=$phone : " + $_.Exception.Message)
  } finally {
    Remove-Item $tmp -Force -ErrorAction SilentlyContinue
  }
  Start-Sleep -Milliseconds 200
}
if ($tokens.Count -lt 1) { throw 'no tokens minted' }
[IO.File]::WriteAllLines($OutFile, $tokens)
Write-Host ("pool size=$($tokens.Count) -> $OutFile")
exit 0
