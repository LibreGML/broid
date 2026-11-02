param(
 [string]$BaseUrl='https://minip.jsxzygb.com/ugb-api',
 [Parameter(Mandatory=$true)][string]$Phone,
 [string]$TestPeerUserID,
 [Parameter(Mandatory=$true)][string]$EvidencePath
)
$ErrorActionPreference='Stop'
if(-not $env:UGB_SECURITY_TEST_OTP){throw 'Set process-only UGB_SECURITY_TEST_OTP'}
$base=$BaseUrl.TrimEnd('/');$session=$null;$results=@();$completed=$false
function Request([string]$method,[string]$path,$body,[string]$access=''){
 $options=@{Method=$method;Uri=$base+$path;UseBasicParsing=$true;TimeoutSec=25}
 if($access){$options.Headers=@{Authorization='Bearer '+$access}}
 if($null -ne $body){$options.ContentType='application/json';$options.Body=($body|ConvertTo-Json -Compress -Depth 6)}
 try{$r=Invoke-WebRequest @options;return @{status=[int]$r.StatusCode;body=($r.Content|ConvertFrom-Json)}}
 catch{if($null -eq $_.Exception.Response){throw 'Transport failed; credentials and bodies omitted'};return @{status=[int]$_.Exception.Response.StatusCode}}
}
function Check([string]$name,[bool]$ok){$script:results+=@{test=$name;passed=$ok};if(-not $ok){throw "Authorization smoke failed: $name"};Write-Output "PASS $name"}
try{
 $login=Request 'POST' '/api/auth/sms/login' @{phone=$Phone;code=$env:UGB_SECURITY_TEST_OTP;device='UGB authorization smoke';clientVersion='security-a2-1';userAgreementVersion='2026-08-31-draft.1';privacyPolicyVersion='2026-08-31-draft.1'}
 Check 'temporary verified login' ($login.status -eq 200 -and [bool]$login.body.accessToken)
 $session=$login.body;$token=$session.accessToken
 foreach($path in @('/api/conversations','/api/auth/sessions','/api/ugb/wallet/me','/api/integrations/im/usersig')){
  $r=Request 'GET' $path $null;Check "requires authentication $path" ($r.status -eq 401)
 }
 $r=Request 'PATCH' '/api/ugb/mall/admin/shops/9223372036854775000' @{name='security-smoke-must-not-write'} $token
 Check 'user JWT does not grant mall administration' ($r.status -eq 403)
 $r=Request 'POST' '/api/integrations/im/ensure-accounts' @{userIds=@('9223372036854775000')} $token
 Check 'foreign unknown IM account batch rejected' ($r.status -eq 404)
 $r=Request 'POST' '/api/integrations/im/ensure-accounts' @{userIds=@('invalid')} $token
 Check 'malformed IM account rejected' ($r.status -eq 400)
 $r=Request 'POST' '/api/integrations/im/ensure-accounts' @{userIds=@('3')*51} $token
 Check 'IM account batch is bounded' ($r.status -eq 400)
 $missing='/api/conversations/9223372036854775000'
 foreach($case in @(
  @{method='GET';path=$missing+'/messages';body=$null},
  @{method='POST';path=$missing+'/messages/text';body=@{text='security-smoke-must-not-write';clientMsgId=[Guid]::NewGuid().ToString('N')}},
  @{method='POST';path=$missing+'/messages/outbound';body=@{type='TEXT';text='security-smoke-must-not-write';clientMsgId=[Guid]::NewGuid().ToString('N')}},
  @{method='POST';path=$missing+'/messages/9223372036854775000/delivered';body=@{clientMsgId='security-smoke-missing'}},
  @{method='POST';path=$missing+'/messages/delete';body=@{messageIds=@('9223372036854775000')}},
  @{method='POST';path=$missing+'/messages/clear';body=@{}},
  @{method='POST';path=$missing+'/read';body=@{}}
 )){$r=Request $case.method $case.path $case.body $token;Check "missing private resource $($case.method) $($case.path)" ($r.status -eq 404)}
 foreach($game in @('gomoku','littlego','mines','cards','fight','drawguess')){
  $r=Request 'GET' ('/api/ugb/'+$game+'/9223372036854775000') $null $token
  Check "missing private $game game" ($r.status -eq 404)
 }
 if($TestPeerUserID){
  $list=Request 'GET' '/api/conversations' $null $token
  $items=$list.body.items;if($list.body.data){$items=$list.body.data.items}
  $controlled=@($items|Where-Object {$_.type -eq 'DIRECT' -and $_.otherUserId -eq $TestPeerUserID})
  Check 'controlled peer has one existing direct conversation' ($list.status -eq 200 -and $controlled.Count -eq 1)
  $conv=$controlled[0].conversationId
  $r=Request 'POST' '/api/integrations/im/ensure-accounts' @{userIds=@($TestPeerUserID)} $token
  Check 'legitimate peer IM import remains available' ($r.status -eq 200)
  foreach($game in @('gomoku','littlego','mines','cards','fight','drawguess')){
   $r=Request 'POST' ('/api/ugb/'+$game+'/invite') @{peerUserId=$TestPeerUserID;conversationId='9223372036854775000'} $token
   Check "reject unrelated conversation for $game invite" ($r.status -eq 404)
   $r=Request 'POST' ('/api/ugb/'+$game+'/invite') @{peerUserId=$TestPeerUserID;conversationId=[string]$conv} $token
   Check "legitimate controlled $game invitation" ($r.status -eq 200 -and [bool]$r.body.data.game.id)
  }
 }
 $r=Request 'GET' '/ready' $null;Check 'public ready after denied writes' ($r.status -eq 200 -and $r.body.data.status -eq 'ready')
 $completed=$true
}finally{
 @{at=(Get-Date).ToString('o');kind='a2-public-authorization-smoke';completed=$completed;results=$results}|ConvertTo-Json -Depth 6|Set-Content -LiteralPath $EvidencePath -Encoding UTF8
 if($session){$r=Request 'POST' '/api/auth/logout' @{refreshToken=$session.refreshToken} $session.accessToken;if($r.status -notin @(201,401)){Write-Warning 'Temporary-family cleanup requires review'}}
 $session=$null;$token=$null
}
