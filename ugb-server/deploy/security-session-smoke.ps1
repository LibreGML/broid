param(
    [string]$BaseUrl = 'https://minip.jsxzygb.com/ugb-api',
    [Parameter(Mandatory=$true)][string]$Phone,
    [Parameter(Mandatory=$true)][string]$EvidencePath,
    [string]$LegacySessionPath
)
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
if (-not $env:UGB_SECURITY_TEST_PASSWORD) { throw 'Set process-only UGB_SECURITY_TEST_PASSWORD' }
$base = $BaseUrl.TrimEnd('/')
$results = New-Object System.Collections.Generic.List[object]
function Request([string]$method, [string]$path, $body, [string]$access = '') {
    $options = @{ Method=$method; Uri=$base+$path; UseBasicParsing=$true; TimeoutSec=25 }
    if ($access) { $options.Headers=@{Authorization='Bearer '+$access} }
    if ($null -ne $body) { $options.ContentType='application/json'; $options.Body=($body | ConvertTo-Json -Compress -Depth 8) }
    try {
        $response=Invoke-WebRequest @options
        return @{status=[int]$response.StatusCode; body=($response.Content | ConvertFrom-Json); headers=$response.Headers}
    } catch {
        if ($null -eq $_.Exception.Response) { throw 'Transport failed; no response body or credentials logged' }
        return @{status=[int]$_.Exception.Response.StatusCode; body=$null}
    }
}
function Check([string]$name, [bool]$ok) {
    if (-not $ok) { throw "Session smoke failed: $name" }
    $results.Add(@{test=$name;passed=$true})
    Write-Output "PASS $name"
}
$initial=$null; $rotated=$null
try {
    if ($LegacySessionPath) {
        # Optional one-use Windows DPAPI fixture prepared BEFORE activating v2.
        # It is kept under ignored .rollback, never in logs or ordinary evidence.
        $secure = ConvertTo-SecureString ([IO.File]::ReadAllText($LegacySessionPath).Trim())
        $pointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
        try { $initial = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($pointer) | ConvertFrom-Json }
        finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($pointer); $secure=$null }
        Check 'existing legacy family loaded' ([bool]$initial.accessToken -and [bool]$initial.refreshToken)
    } else {
        $login=Request 'POST' '/api/auth/password/login' @{
            phone=$Phone;password=$env:UGB_SECURITY_TEST_PASSWORD;device='UGB session security smoke'
            clientVersion='security-session-smoke-1';userAgreementVersion='2026-08-31-draft.1';privacyPolicyVersion='2026-08-31-draft.1'
        }
        Check 'temporary password login' ($login.status -eq 200 -and [bool]$login.body.accessToken)
        $initial=$login.body
    }
    $list=Request 'GET' '/api/auth/sessions' $null $initial.accessToken
    $current=@($list.body | Where-Object { $_.isCurrent -eq $true })
    # Existing wire shape is an array; no full device inventory is written to evidence.
    Check 'exactly one current family' ($list.status -eq 200 -and $current.Count -eq 1)
    $id=[Guid]::NewGuid().ToString('N')
    $one=Request 'POST' '/api/auth/refresh' @{refreshToken=$initial.refreshToken;requestId=$id}
    Check 'refresh rotates both tokens' ($one.status -eq 201 -and $one.body.refreshToken -ne $initial.refreshToken -and [bool]$one.body.accessToken)
    $rotated=$one.body
    $two=Request 'POST' '/api/auth/refresh' @{refreshToken=$initial.refreshToken;requestId=$id}
    Check 'lost response retry returns identical pair' ($two.status -eq 201 -and $two.body.refreshToken -ceq $rotated.refreshToken -and $two.body.accessToken -ceq $rotated.accessToken)
    $list=Request 'GET' '/api/auth/sessions' $null $rotated.accessToken
    $after=@($list.body | Where-Object { $_.isCurrent -eq $true })
    Check 'rotation preserves family ID' ($list.status -eq 200 -and $after.Count -eq 1 -and $after[0].id -eq $current[0].id)
    $replay=Request 'POST' '/api/auth/refresh' @{refreshToken=$initial.refreshToken;requestId=[Guid]::NewGuid().ToString('N')}
    Check 'different request ID replay rejected' ($replay.status -eq 401)
    $me=Request 'GET' '/api/auth/me' $null $rotated.accessToken
    Check 'replay revocation committed' ($me.status -eq 401)
    $unsigned=Request 'POST' '/api/integrations/im/callback' @{CallbackCommand='UGB.SecuritySmoke'}
    Check 'unsigned callback rejected' ($unsigned.status -eq 403)
    $ready=Request 'GET' '/ready' $null
    Check 'public ready and bounded HSTS' ($ready.status -eq 200 -and $ready.body.data.status -eq 'ready' -and $ready.headers['Strict-Transport-Security'] -eq 'max-age=86400')
    @{at=(Get-Date).ToString('o');baseUrl=$base;kind='session-v2-smoke';results=$results.ToArray()} | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $EvidencePath -Encoding UTF8
} finally {
    # Only this temporary family; never revoke other/device sessions.
    foreach ($pair in @($rotated,$initial)) {
        if ($pair -and $pair.accessToken) {
            $cleanup=Request 'POST' '/api/auth/logout' @{refreshToken=$pair.refreshToken} $pair.accessToken
            if ($cleanup.status -notin @(201,401)) { Write-Warning 'Temporary session cleanup requires review' }
        }
    }
    if ($LegacySessionPath -and $initial) { Remove-Item -LiteralPath $LegacySessionPath -ErrorAction SilentlyContinue }
    $initial=$null;$rotated=$null
}
