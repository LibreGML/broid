#Requires -Version 5.1
<#
.SYNOPSIS
  单轮闭环驱动：env-check → build-install → 清 logcat → 采证 → diag。
  导航到具体业务页由 Agent 按需求在本脚本前后用 ui-dump/tap 完成（或 -PostInstallScript）。
.NOTES
  幂等：否（会重装/冷启）。危险：低。
  用法:
    powershell -File .\scripts\android\verify-loop.ps1 -EvidenceDir evidence\2026-10-23\demo\iter-01
#>
param(
  [Parameter(Mandatory = $true)][string]$EvidenceDir,
  [string]$Serial = '',
  [switch]$SkipBuild,
  [int]$SettleSeconds = 3
)
$ErrorActionPreference = 'Stop'
$here = $PSScriptRoot
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null

$envArgs = @()
$biArgs = @()
$capArgs = @('-OutDir', $EvidenceDir, '-Name', 'shot-01')
$diagArgs = @('-OutDir', $EvidenceDir)
if ($Serial) {
  $envArgs += @('-Serial', $Serial)
  $biArgs += @('-Serial', $Serial)
  $capArgs += @('-Serial', $Serial)
  $diagArgs += @('-Serial', $Serial)
}
if ($SkipBuild) { $biArgs += '-SkipBuild' }

Write-Host '== verify-loop: env-check =='
& (Join-Path $here 'env-check.ps1') @envArgs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host '== verify-loop: build-install =='
& (Join-Path $here 'build-install.ps1') @biArgs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host '== verify-loop: clear logcat =='
if ($Serial) { & adb -s $Serial logcat -c } else { & adb logcat -c }

Start-Sleep -Seconds $SettleSeconds

Write-Host '== verify-loop: capture =='
& (Join-Path $here 'capture.ps1') @capArgs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host '== verify-loop: diag =='
& (Join-Path $here 'diag.ps1') @diagArgs

$verdict = Join-Path $EvidenceDir 'verdict.md'
if (-not (Test-Path $verdict)) {
  @"
# verdict iter

- 设备安装与冷启：PASS（脚本完成）
- 业务清单：PENDING（Agent 必须看截图后逐条填写 PASS/FAIL）
- 截图：shot-01.png
- 说明：导航到目标页后应再 capture 覆盖或增加 shot-02…
"@ | Set-Content -Encoding UTF8 $verdict
}

Write-Host "OK verify-loop -> $EvidenceDir"
Write-Host 'NEXT: Agent must visually inspect shot-01.png and update verdict.md'
exit 0
