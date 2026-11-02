param(
    [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api',
    [Parameter(Mandatory=$true)][string]$Phone,
    [string]$EvidencePath
)
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
if (-not $env:UGB_SECURITY_TEST_PASSWORD) { throw 'Set UGB_SECURITY_TEST_PASSWORD for this process; credentials are never saved.' }
$base = $BaseUrl.TrimEnd('/')
$request = @{
    phone = $Phone; password = $env:UGB_SECURITY_TEST_PASSWORD
    device = 'UGB security smoke'; clientVersion = 'security-smoke-1'
    userAgreementVersion = '2026-08-31-draft.1'; privacyPolicyVersion = '2026-08-31-draft.1'
} | ConvertTo-Json -Compress
$session = Invoke-RestMethod -Method Post -Uri "$base/api/auth/password/login" -ContentType 'application/json' -Body $request -TimeoutSec 25
if (-not $session.accessToken) { throw 'Test login did not return a session' }
$headers = @{ Authorization = 'Bearer ' + $session.accessToken }
$results = New-Object System.Collections.Generic.List[object]
try {
    foreach ($path in @('/ready','/api/users/me','/api/party/categories','/api/party/rooms','/api/conversations','/api/ugb/wallet/me','/api/ugb/mine/recharge/packages','/api/ugb/trends','/api/ugb/mall/hub')) {
        $response = Invoke-WebRequest -UseBasicParsing -Uri ($base + $path) -Headers $headers -TimeoutSec 25
        $body = $response.Content | ConvertFrom-Json
        if ($response.StatusCode -ne 200 -or $null -eq $body) { throw "Smoke failed at $path" }
        if ($path -eq '/ready' -and $body.data.status -ne 'ready') { throw 'Dependencies are not ready' }
        $results.Add([pscustomobject]@{ path=$path; status=[int]$response.StatusCode; passed=$true })
        Write-Output "PASS $path"
    }
    if ($EvidencePath) {
        $evidence = @{ at=(Get-Date).ToString('o'); baseUrl=$base; kind='authenticated-read-smoke'; results=$results.ToArray() }
        $evidence | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $EvidencePath -Encoding UTF8
    }
} finally {
    # Revoke only the temporary API session; never revoke the device sessions.
    try {
        $logout = @{ refreshToken=$session.refreshToken } | ConvertTo-Json -Compress
        Invoke-RestMethod -Method Post -Uri "$base/api/auth/logout" -Headers $headers -ContentType 'application/json' -Body $logout -TimeoutSec 25 | Out-Null
    } catch { Write-Warning 'Temporary smoke session logout failed; no credentials were logged.' }
    $headers=$null; $session=$null; $request=$null
}
