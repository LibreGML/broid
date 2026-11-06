#Requires -Version 5.1
<#
.SYNOPSIS
  校验本机工具链与仓内关键灾备文件是否就位（不安装系统组件，不打印密钥值）。
.NOTES
  幂等：是。危险：否。
  用法（仓库根）: powershell -NoProfile -File .\scripts\bootstrap\prepare-env.ps1
#>
$ErrorActionPreference = 'Stop'

function Get-RepoRoot {
  $d = $PSScriptRoot
  while ($d -and -not (Test-Path (Join-Path $d 'AGENTS.md'))) {
    $parent = Split-Path -Parent $d
    if ($parent -eq $d) { break }
    $d = $parent
  }
  if (-not (Test-Path (Join-Path $d 'AGENTS.md'))) { throw 'Cannot locate repo root (AGENTS.md).' }
  return $d
}

$root = Get-RepoRoot
$fail = 0
function Ok($msg) { Write-Host "[OK] $msg" }
function Bad($msg) { Write-Host "[FAIL] $msg"; $script:fail++ }

Write-Host "== UGB prepare-env =="
Write-Host "root: $root"

# Toolchain
$javaOk = $false
try {
  $jv = & java -version 2>&1 | Out-String
  if ($jv -match 'version') { Ok 'java present on PATH'; $javaOk = $true }
} catch { }
if (-not $javaOk) {
  if ($env:JAVA_HOME -and (Test-Path $env:JAVA_HOME)) { Ok "JAVA_HOME set: $env:JAVA_HOME"; $javaOk = $true }
  else { Write-Host '[WARN] java not on PATH / JAVA_HOME unset — Android Studio JDK may still work for Gradle' }
}

try {
  $gv = (& go version 2>&1 | Out-String).Trim()
  $want = '1.26.10'
  if ($gv -match 'go1\.') {
    if ($gv -match [regex]::Escape('go' + $want)) { Ok "go: $gv" }
    else { Write-Host "[WARN] go: $gv (go.mod toolchain wants $want; build may still work)" }
  } else { Bad "go missing/unexpected: $gv" }
} catch { Bad 'go not found' }

try {
  $null = & adb version 2>&1
  Ok 'adb present'
} catch { Bad 'adb not found (needed for device install)' }

$gw = Join-Path $root 'ugb-android\gradlew.bat'
$wrap = Join-Path $root 'ugb-android\gradle\wrapper\gradle-wrapper.jar'
if (Test-Path $gw) { Ok 'gradlew.bat' } else { Bad 'ugb-android/gradlew.bat missing' }
if (Test-Path $wrap) { Ok 'gradle-wrapper.jar' } else { Bad 'gradle-wrapper.jar missing' }

# Disaster files (existence only)
$must = @(
  'ugb-server\.env',
  'ugb-server\.env.example',
  'ugb-server\certs\wechat\apiclient_cert.pem',
  'ugb-server\certs\wechat\apiclient_key.pem',
  'ugb-server\certs\wechat\pub_key.pem',
  'server-handoff\MANIFEST.txt',
  'docs\00-INDEX.md',
  'docs\ops\disaster-recovery.md'
)
foreach ($rel in $must) {
  $p = Join-Path $root $rel
  if (Test-Path $p) { Ok $rel } else { Bad "missing $rel" }
}

$lp = Join-Path $root 'ugb-android\local.properties'
if (Test-Path $lp) {
  $txt = Get-Content -Raw $lp
  if ($txt -match 'sdk\.dir=') { Ok 'ugb-android/local.properties has sdk.dir' }
  else { Bad 'local.properties exists but sdk.dir missing' }
} else {
  Bad 'ugb-android/local.properties missing — create with sdk.dir=...'
}

$ssh = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel'
if (Test-Path $ssh) { Ok 'deploy SSH key present (user profile)' }
else { Write-Host '[WARN] deploy SSH key missing (only needed for production deploy)' }

if ($fail -gt 0) {
  Write-Host "FAILED checks: $fail — see docs/ops/disaster-recovery.md"
  exit 1
}
Write-Host 'All required checks passed.'
exit 0
