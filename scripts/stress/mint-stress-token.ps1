#Requires -Version 5.1
<#
.SYNOPSIS
  用压测池手机号 + 现网 dev SMS 固定码换取 Bearer（写入文件，不全量打印）。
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
if (-not $BaseUrl) {
  throw 'BaseUrl 必填：请设置 UGB_STRESS_BASE_URL 指向隔离环境，禁止默认连生产'
}
if ($BaseUrl -match 'minip\.jsxzygb\.com' -and -not $AllowProduction) {
  throw "拒绝在生产环境铸造压测 token：$BaseUrl（确需验证请显式加 -AllowProduction）"
}
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
if (-not $OutFile) {
  $OutFile = Join-Path $root ("evidence\{0}\concurrency\stress-token.txt" -f (Get-Date -Format 'yyyy-MM-dd'))
}
New-Item -ItemType Directory -Force -Path (Split-Path $OutFile) | Out-Null

$pyLocal = Join-Path $PSScriptRoot '_read_sms_meta.py'
& scp -i $SshKey $pyLocal "${Remote}:/tmp/_read_sms_meta.py"
if ($LASTEXITCODE -ne 0) { throw 'upload sms meta helper failed' }
$meta = & ssh -i $SshKey $Remote 'python3 /tmp/_read_sms_meta.py'
$lines = @($meta | ForEach-Object { "$_".TrimEnd() })
if ($lines.Count -lt 4) { throw "failed to read SMS meta from remote: $($meta -join '|')" }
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

[IO.File]::WriteAllText($OutFile, $token)
Write-Host ("token minted phone=$Phone len=$($token.Length) -> $OutFile")
try {
  $feed = Invoke-WebRequest -Uri "$base/api/ugb/trends?limit=5" -Headers @{
    'X-Ugb-Stress'  = '1'
    Authorization   = "Bearer $token"
  } -UseBasicParsing -TimeoutSec 20
  $feed.Content | Set-Content -LiteralPath ($OutFile + '.trends.json') -Encoding UTF8
} catch {
  Write-Host ("trends probe note: " + $_.Exception.Message)
}
exit 0
