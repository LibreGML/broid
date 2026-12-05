#Requires -Version 5.1
<#
.SYNOPSIS
  用压测池专用手机号 + 隔离环境 dev SMS 固定码换取 Bearer（写入独立 token 目录，证据只留摘要）。
.DESCRIPTION
  #43.10：token 与响应正文不再明文写进证据目录、也不打印：证据只记
  sha256 前 12 位与长度；token 文件写到 server-handoff/stress/tokens/（不入仓）。
  #43.11：号码必须来自 stress-accounts.txt 白名单，不碰任何既有真实账号；
  短信元数据只从隔离环境配置读（_read_sms_meta.py）。
#>
param(
  # 绝不默认指向生产：必须显式给隔离环境地址（或用 UGB_STRESS_BASE_URL）。
  [string]$BaseUrl = $env:UGB_STRESS_BASE_URL,
  # 显式确认后才允许对生产域名操作（部署验证之外的压测一律不该连生产）。
  [switch]$AllowProduction,
  [string]$Phone = '13800009991',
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
$accounts = @(Get-StressAccountPhones)
if ($Phone -notin $accounts) {
  throw "拒绝使用非压测账号 $Phone：账号必须来自 $($StressPolicy.AccountsFile)"
}
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
if (-not $OutFile) {
  # token 是凭据：写到独立目录（不入仓），证据目录只放摘要。
  $OutFile = Join-Path $root ("server-handoff\stress\tokens\{0}\token-{1}.txt" -f (Get-Date -Format 'yyyy-MM-dd'), $Phone)
}
$tokenDir = Split-Path -Parent $OutFile
New-Item -ItemType Directory -Force -Path $tokenDir | Out-Null
$evidenceDir = Join-Path $root ("evidence\{0}\concurrency" -f (Get-Date -Format 'yyyy-MM-dd'))
New-Item -ItemType Directory -Force -Path $evidenceDir | Out-Null
$digestFile = Join-Path $evidenceDir 'token-digests.txt'

$pyLocal = Join-Path $PSScriptRoot '_read_sms_meta.py'
& scp -i $SshKey $pyLocal "${Remote}:/tmp/_read_sms_meta.py"
if ($LASTEXITCODE -ne 0) { throw 'upload sms meta helper failed' }
$meta = & ssh -i $SshKey $Remote 'python3 /tmp/_read_sms_meta.py'
if ($LASTEXITCODE -ne 0) { throw "read stress sms meta failed: $($meta -join '|')" }
$lines = @($meta | ForEach-Object { "$_".TrimEnd() })
if ($lines.Count -lt 4) { throw "failed to read stress SMS meta: $($meta -join '|')" }
$code = [string]$lines[0]
$agree = [string]$lines[1]
$privacy = [string]$lines[2]
$provider = [string]$lines[3]
if ($provider -ne 'dev' -or [string]::IsNullOrWhiteSpace($code)) {
  throw "SMS provider must be dev with fixed code for stress mint (got provider=$provider)"
}

$base = $BaseUrl.TrimEnd('/')
try {
  Invoke-WebRequest -Uri "$base/api/auth/sms/send" -Method POST -ContentType 'application/json' `
    -Headers @{ 'X-Ugb-Stress' = '1' } `
    -Body (@{ phone = $Phone; scene = 'login' } | ConvertTo-Json -Compress) `
    -UseBasicParsing -TimeoutSec 20 | Out-Null
} catch {
  Write-Host ("sms send note: " + $_.Exception.Message)
}

$bodyObj = @{
  phone                = $Phone
  code                 = $code
  device               = 'stress-k6'
  clientVersion        = 'stress-1.0'
  userAgreementVersion = $agree
  privacyPolicyVersion = $privacy
}
$body = $bodyObj | ConvertTo-Json -Compress

$resp = Invoke-WebRequest -Uri "$base/api/auth/sms/login" -Method POST -ContentType 'application/json' `
  -Headers @{ 'X-Ugb-Stress' = '1' } `
  -Body $body -UseBasicParsing -TimeoutSec 30
$json = $resp.Content | ConvertFrom-Json
$token = $null
if ($json.data -and $json.data.accessToken) { $token = [string]$json.data.accessToken }
elseif ($json.accessToken) { $token = [string]$json.accessToken }
if ([string]::IsNullOrWhiteSpace($token)) {
  throw "login failed: $($resp.Content.Substring(0, [Math]::Min(240, $resp.Content.Length)))"
}

# token 只落独立目录；证据里只记摘要，不写明文、不打印。
[IO.File]::WriteAllText($OutFile, $token)
$sha = [Security.Cryptography.SHA256]::Create()
$hash = ($sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($token)) | ForEach-Object { $_.ToString('x2') }) -join ''
"phone=$Phone sha256=$($hash.Substring(0, 12)) len=$($token.Length) at=$(Get-Date -Format o)" |
  Add-Content -LiteralPath $digestFile -Encoding UTF8
Write-Host "token minted phone=$Phone sha256=$($hash.Substring(0, 12)) len=$($token.Length) -> $OutFile"

try {
  $trends = Invoke-WebRequest -Uri "$base/api/ugb/trends?limit=5" -Headers @{
    'X-Ugb-Stress' = '1'
    Authorization   = "Bearer $token"
  } -UseBasicParsing -TimeoutSec 20
  # 响应正文可能带用户内容：只记状态码与字节数。
  "phone=$Phone trends_status=$($trends.StatusCode) trends_bytes=$($trends.RawContentLength) at=$(Get-Date -Format o)" |
    Add-Content -LiteralPath $digestFile -Encoding UTF8
} catch {
  ("phone=$Phone trends_failed=" + $_.Exception.Message) | Add-Content -LiteralPath $digestFile -Encoding UTF8
}
exit 0
