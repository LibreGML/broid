#Requires -Version 5.1
<#
.SYNOPSIS
  Ops: credit paid-pool U币 for a phone (ledger + wallet). Production SSH.
.NOTES
  Usage: powershell -File scripts\ops\credit-paid-u.ps1 -Phone 18952131770 -Amount 9999999
#>
param(
  [Parameter(Mandatory = $true)][string]$Phone,
  [Parameter(Mandatory = $true)][long]$Amount,
  [string]$BizId = ''
)
$ErrorActionPreference = 'Stop'
if ($Amount -le 0) { throw 'Amount must be > 0' }
if (-not $BizId) {
  $BizId = 'OPS_ADJ_PAID_' + (Get-Date -Format 'yyyyMMddHHmmss') + '_' + [Guid]::NewGuid().ToString('N').Substring(0, 8)
}
$key = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel'
$target = 'root@124.220.198.219'
$localSh = Join-Path $PSScriptRoot 'credit-paid-u.sh'
if (-not (Test-Path $localSh)) { throw "missing $localSh" }
& scp -i $key $localSh "${target}:/tmp/credit-paid-u.sh"
if ($LASTEXITCODE -ne 0) { throw 'scp failed' }
& ssh -i $key $target "sed -i 's/\r$//' /tmp/credit-paid-u.sh; chmod +x /tmp/credit-paid-u.sh; /tmp/credit-paid-u.sh '$Phone' '$Amount' '$BizId'"
if ($LASTEXITCODE -ne 0) { throw "credit failed exit=$LASTEXITCODE" }
Write-Host "OK credited paid=$Amount phone=$Phone bizId=$BizId"
