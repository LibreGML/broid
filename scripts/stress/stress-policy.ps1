#Requires -Version 5.1
<#
.SYNOPSIS
  压测备份/恢复的唯一表清单与资金表识别规则（#44.5–#44.9、#43.12）。
.DESCRIPTION
  backup-pre-stress.ps1 与 restore-post-stress.ps1 都 dot-source 本文件：
  「允许压测的表」「资金表模式」「清理条件」「专用压测账号」只在这里定义一份，
  避免一处加了表、另一处没跟上，把资金/账务/会员表带进压测备份或恢复。
#>

$StressPolicy = @{
  # 只允许官网站点写压测真正会写到的表（like/unlike、访问记录、已读游标、
  # 房间访问、站内通知已读）。ugb_trend 等只读表不进清单：恢复它没有意义，
  # 只会把压测期间的真实发帖也回滚掉。
  Tables   = @(
    'ugb_trend_like'
    'ugb_profile_visit'
    'ugb_social_read_cursor'
    'ugb_room_visit'
    'ugb_user_notice'
  )

  # 资金/账务/会员/钱包表：一旦出现在 dump 或清单里，直接拒绝（#44.6）。
  MoneyTablePatterns = @(
    'ugb_asset_ledger'
    'ugb_diamond_ledger'
    'ugb_gift_record'
    'ugb_mall_'
    'ugb_recharge_'
    'ugb_payment'
    'ugb_pay'
    'ugb_refund'
    'ugb_welfare'
    'ugb_vip'
    'ugb_point'
    'ugb_wallet'
    'ugb_membership'
    'ugb_ysepay'
  )

  # 每张清单表的清理条件：uid 列 + 时间列（只删压测账号在窗口内写入的行）。
  Cleanup = @{
    'ugb_trend_like'         = @{ Uid = 'user_id'; Time = 'created_at' }
    'ugb_profile_visit'      = @{ Uid = 'visitor_id'; Time = 'last_visited_at' }
    'ugb_social_read_cursor' = @{ Uid = 'user_id'; Time = 'updated_at' }
    'ugb_room_visit'         = @{ Uid = 'user_id'; Time = 'visited_at' }
    'ugb_user_notice'        = @{ Uid = 'user_id'; Time = 'created_at' }
  }

  # 压测专用账号（手机号，一行一个）；不碰任何既有真实账号（#43.11）。
  AccountsFile = (Join-Path $PSScriptRoot 'stress-accounts.txt')

  # 隔离库名前缀：备份只读生产，恢复/清理只写隔离库（#44.5、#43.12）。
  IsolatedDbPrefix = @('ugb_stress_', 'ugb_auth_test_')
}

# Test-StressMoneyTable 判断表名是否属于资金/账务/会员/钱包：命中即拒绝。
function Test-StressMoneyTable {
  param([Parameter(Mandatory = $true)][string]$Name)
  foreach ($pattern in $StressPolicy.MoneyTablePatterns) {
    if ($Name -like "*$pattern*") { return $true }
  }
  return $false
}

# Assert-StressIsolatedDb 校验隔离库名：不以隔离前缀开头就拒绝继续。
function Assert-StressIsolatedDb {
  param([Parameter(Mandatory = $true)][string]$Name)
  foreach ($prefix in $StressPolicy.IsolatedDbPrefix) {
    if ($Name.StartsWith($prefix)) { return $Name }
  }
  throw "拒绝非隔离库 $Name：必须以 $($StressPolicy.IsolatedDbPrefix -join ' / ') 开头（生产库只读，不能被压测写）"
}

# Read-StressManifest 读取压测 manifest。
#
# 新 manifest 是 JSON（恢复/清理按登记字段取值）；老快照仍是 key=value 文本，
# 两种都接受，避免旧快照因为格式变化无法恢复（#44.6）。
function Read-StressManifest {
  param([Parameter(Mandatory = $true)][string]$Path)
  $raw = Get-Content -LiteralPath $Path -Raw -Encoding UTF8
  try {
    return ($raw | ConvertFrom-Json -ErrorAction Stop)
  } catch {
    $obj = [pscustomobject]@{}
    foreach ($line in ($raw -split '\r?\n')) {
      $trimmed = $line.Trim()
      if (-not $trimmed -or $trimmed.StartsWith('#')) { continue }
      $i = $trimmed.IndexOf('=')
      if ($i -lt 1) { continue }
      $obj | Add-Member -NotePropertyName $trimmed.Substring(0, $i).Trim() -NotePropertyValue $trimmed.Substring($i + 1).Trim() -Force
    }
    return $obj
  }
}

# Get-StressAccountPhones 读取压测专用账号手机号清单。
function Get-StressAccountPhones {
  $path = $StressPolicy.AccountsFile
  if (-not (Test-Path -LiteralPath $path)) { throw "缺少压测账号清单：$path" }
  $phones = @(Get-Content -LiteralPath $path |
      ForEach-Object { $_.Trim() } |
      Where-Object { $_ -and -not $_.StartsWith('#') } |
      Select-Object -Unique)
  if ($phones.Count -lt 1) { throw "压测账号清单为空：$path" }
  return $phones
}
