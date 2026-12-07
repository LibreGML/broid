#Requires -Version 5.1
<#
.SYNOPSIS
  批量铸造压测池 Bearer（只用压测专用账号），输出到不入仓的 token 目录。
.DESCRIPTION
  #43.10/#43.11：不再用手机号递增猜测账号、也不默认连生产；号码来自
  stress-accounts.txt，BaseUrl 默认取 UGB_STRESS_BASE_URL，token 写到
  server-handoff/stress/tokens/<stamp>/，证据只记摘要。
#>
param(
  [string]$BaseUrl = $env:UGB_STRESS_BASE_URL,
  [switch]$AllowProduction,
  [int]$Count = 0,
  [string]$OutFile = '',
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'stress-policy.ps1')
if (-not $BaseUrl) {
  throw 'BaseUrl 必填：请设置 UGB_STRESS_BASE_URL 指向隔离环境，禁止默认连生产'
}
if ($BaseUrl -match 'minip\.jsxzygb\.com' -and -not $AllowProduction) {
  throw "拒绝在生产环境铸造压测 token：$BaseUrl（确需验证请显式加 -AllowProduction）"
}
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
$accounts = @(Get-StressAccountPhones)
if ($Count -le 0 -or $Count -gt $accounts.Count) { $Count = $accounts.Count }
if (-not $OutFile) {
  $OutFile = Join-Path $root ("server-handoff\stress\tokens\{0}\pool.txt" -f (Get-Date -Format 'yyyy-MM-dd-HHmmss'))
}
New-Item -ItemType Directory -Force -Path (Split-Path $OutFile) | Out-Null

$tokens = New-Object System.Collections.Generic.List[string]
for ($i = 0; $i -lt $Count; $i++) {
  $phone = $accounts[$i]
  $tmp = Join-Path $env:TEMP ("ugb-stress-tok-$phone.txt")
  try {
    $mintArgs = @{ BaseUrl = $BaseUrl; Phone = $phone; OutFile = $tmp; Remote = $Remote; SshKey = $SshKey }
    if ($AllowProduction) { $mintArgs.AllowProduction = $true }
    & powershell -NoProfile -File (Join-Path $PSScriptRoot 'mint-stress-token.ps1') @mintArgs
    if ($LASTEXITCODE -ne 0) { throw "mint exit $LASTEXITCODE" }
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
# 池文件在 token 目录（不入仓），这里只打印数量与路径。
Write-Host ("pool size=$($tokens.Count) -> $OutFile")
exit 0
