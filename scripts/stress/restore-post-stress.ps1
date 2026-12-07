#Requires -Version 5.1
<#
.SYNOPSIS
  压测后恢复：只把压测表清单恢复到隔离库，清理本轮 Redis 前缀，冒烟 /ready。
.DESCRIPTION
  #44.6/#44.8/#44.9/#43.12：不再把整库 dump 导回生产。恢复只做三件事：
   1. 只重放清单表（stress-policy.ps1）的语句，遇到资金/账务/会员表直接拒绝；
   2. 写进隔离库（-IsolatedDb，必须带隔离前缀），生产库一行都不写；
   3. 恢复后对清单表做 CHECKSUM 差异核对（= 测前快照才算恢复成功），
      并按本轮登记的压测账号在隔离库删掉窗口内残留行。
  完成后只清本轮登记的 Redis 前缀（STRESS_<stamp>），不再扫所有 *STRESS_*。
#>
param(
  [Parameter(Mandatory = $true)][string]$Stamp,
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [string]$IsolatedDb = '',
  [string]$StartedAt = '',
  [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
. (Join-Path $PSScriptRoot 'stress-policy.ps1')

$inDir = Join-Path $root "server-handoff\stress\$Stamp"
$dump = Join-Path $inDir 'ugb-tables.sql.gz'
if (-not (Test-Path -LiteralPath $dump)) { throw "Missing dump: $dump" }
$manifestPath = Join-Path $inDir 'manifest.json'
if (-not (Test-Path -LiteralPath $manifestPath)) { throw "Missing manifest for $Stamp" }
$checksumsPath = Join-Path $inDir 'checksums-before.json'
if (-not (Test-Path -LiteralPath $checksumsPath)) { throw "Missing checksums baseline: $checksumsPath" }

# manifest 是登记：清单表、隔离库、压测账号都在里面，恢复只按登记做。
$manifest = Read-StressManifest -Path $manifestPath
if (-not $manifest.tables) { throw 'manifest 未登记压测表清单，拒绝恢复' }
$manifestTables = @([string]$manifest.tables -split ',' | ForEach-Object { $_.Trim() } | Where-Object { $_ })
foreach ($t in $manifestTables) {
  if ($t -notin $StressPolicy.Tables) { throw "manifest 表清单含非压测表 $t，拒绝恢复" }
  if (Test-StressMoneyTable -Name $t) { throw "manifest 表清单含资金表 $t，拒绝恢复（#44.6）" }
}
if (-not $IsolatedDb) { $IsolatedDb = [string]$manifest.isolated_db }
if (-not $IsolatedDb) { throw '未给出隔离库：恢复一律写隔离库，禁止导回生产' }
$IsolatedDb = Assert-StressIsolatedDb -Name $IsolatedDb
if (-not $StartedAt) { $StartedAt = [string]$manifest.started_at }
$phones = @(Get-StressAccountPhones)

if ($DryRun) {
  Write-Host "DryRun OK: would restore $($manifestTables.Count) tables -> $IsolatedDb"
  exit 0
}

$remoteDump = "/tmp/ugb-restore-$Stamp.sql.gz"
& scp -i $SshKey $dump "${Remote}:$remoteDump"
if ($LASTEXITCODE -ne 0) { throw 'Upload dump failed' }
& scp -i $SshKey $checksumsPath "${Remote}:/tmp/ugb-restore-$Stamp-checksums.json"
if ($LASTEXITCODE -ne 0) { throw 'Upload checksums failed' }
& scp -i $SshKey $StressPolicy.AccountsFile "${Remote}:/tmp/ugb-restore-$Stamp-accounts.txt"
if ($LASTEXITCODE -ne 0) { throw 'Upload accounts failed' }

$pyLocal = Join-Path $inDir '_restore_ugb.py'
@'
import gzip, json, os, subprocess, sys
stamp, isolated_db, table_csv, started_at, accounts_file = sys.argv[1:6]
tables = [t.strip() for t in table_csv.split(",") if t.strip()]
src = f"/tmp/ugb-restore-{stamp}.sql.gz"
accounts = [line.strip() for line in open(accounts_file, encoding="utf-8") if line.strip() and not line.startswith("#")]
env = {}
for line in open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")
dsn = env.get("UGB_MYSQL_DSN", "")
m = __import__("re").match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
if not m:
    sys.exit("Cannot parse UGB_MYSQL_DSN")
user, pwd, hostport, db = m.groups()
mysql_ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")
mysql = ["docker", "exec", "-i", mysql_ctr, "mysql", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}"]
money = ["ugb_asset_ledger", "ugb_diamond_ledger", "ugb_gift_record", "ugb_mall_", "ugb_recharge_",
         "ugb_payment", "ugb_pay", "ugb_refund", "ugb_welfare", "ugb_vip", "ugb_point", "ugb_wallet",
         "ugb_membership", "ugb_ysepay"]

def table_of(stmt):
    # 只认 CREATE TABLE / DROP TABLE IF EXISTS / INSERT INTO 三种语句，其它（SET/LOCK/注释）跳过。
    for kw in ("DROP TABLE IF EXISTS ", "CREATE TABLE ", "INSERT INTO "):
        if not stmt.startswith(kw):
            continue
        rest = stmt[len(kw):].lstrip()
        if rest.startswith("`"):
            end = rest.find("`", 1)
            return rest[1:end] if end > 0 else rest[1:]
        for i, ch in enumerate(rest):
            if ch in " (;\n\t":
                return rest[:i]
        return rest
    return None

statements, skipped, money_seen = [], [], []
buf = []
with gzip.open(src, "rb") as gz:
    for raw in gz:
        line = raw.decode("utf-8", "replace")
        s = line.strip()
        if not s or s.startswith("--") or s.startswith("/*!"):
            continue
        buf.append(line.rstrip("\r\n"))
        joined = " ".join(x.strip() for x in buf).strip()
        if not joined.endswith(";"):
            continue
        stmt = joined.rstrip(";").strip()
        buf = []
        name = table_of(stmt)
        if name is None:
            skipped.append(stmt.split()[0] if stmt.split() else "?")
            continue
        if any(p in name for p in money):
            money_seen.append(name)
            continue
        if name not in tables:
            skipped.append(name)
            continue
        statements.append(stmt)
if money_seen:
    sys.exit("REFUSE: dump 含资金/账务表 " + ",".join(sorted(set(money_seen))) + "，拒绝恢复（#44.6）")
if not statements:
    sys.exit("dump 中没有可恢复的压测表语句")

# 只在隔离库执行：生产库名即使写错也没有任何 CREATE/DELETE 指向它。
subprocess.run(mysql + ["-e", f"CREATE DATABASE IF NOT EXISTS `{isolated_db}` DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci"], check=True)
proc = subprocess.Popen(mysql + [isolated_db], stdin=subprocess.PIPE, stderr=subprocess.PIPE)
proc.stdin.write("SET SESSION sql_mode='NO_AUTO_VALUE_ON_ZERO';\n".encode())
for stmt in statements:
    proc.stdin.write((stmt + ";\n").encode())
proc.stdin.close()
err = proc.stderr.read().decode("utf-8", "replace")
if proc.wait() != 0:
    sys.stderr.write(err)
    sys.exit(4)

# 差异核对：清单表恢复后必须回到测前 CHECKSUM，否则说明快照没按窗口生效。
before = json.load(open(f"/tmp/ugb-restore-{stamp}-checksums.json", encoding="utf-8")) if os.path.exists(f"/tmp/ugb-restore-{stamp}-checksums.json") else {}
after = {}
rows = subprocess.check_output(
    ["docker", "exec", "-i", mysql_ctr, "mysql", "-N", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", isolated_db,
     "-e", "CHECKSUM TABLE " + ", ".join("`" + t + "`" for t in tables)],
    text=True,
)
for line in rows.splitlines():
    parts = line.split("\t")
    if len(parts) == 2:
        after[parts[0].split(".")[-1].strip("`")] = parts[1].strip()
diff = {t: {"before": before.get(t), "after": after.get(t)} for t in tables if t in before and before.get(t) != after.get(t)}

# 按登记清理：只按压测账号 uid + 窗口起点删清单表里的残留行（只在隔离库）。
cleanup = {}
if accounts:
    quoted = ",".join("'" + p.replace("'", "") + "'" for p in accounts)
    uid_rows = subprocess.check_output(
        ["docker", "exec", "-i", mysql_ctr, "mysql", "-N", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", db,
         "-e", f"SELECT id FROM User WHERE phone IN ({quoted})"],
        text=True,
    )
    uids = [x.strip() for x in uid_rows.splitlines() if x.strip()]
    if uids and started_at:
        uid_list = ",".join(uids)
        cleanup_spec = {
            "ugb_trend_like": ("user_id", "created_at"),
            "ugb_profile_visit": ("visitor_id", "last_visited_at"),
            "ugb_social_read_cursor": ("user_id", "updated_at"),
            "ugb_room_visit": ("user_id", "visited_at"),
            "ugb_user_notice": ("user_id", "created_at"),
        }
        for t in tables:
            if t not in cleanup_spec:
                continue
            uid_col, time_col = cleanup_spec[t]
            sql = f"DELETE FROM `{isolated_db}`.`{t}` WHERE `{uid_col}` IN ({uid_list}) AND `{time_col}` >= '{started_at}'"
            out = subprocess.run(
                ["docker", "exec", "-i", mysql_ctr, "mysql", "-N", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}",
                 "-e", sql],
                capture_output=True, text=True,
            )
            if out.returncode != 0:
                sys.stderr.write(out.stderr)
                sys.exit(5)
            cleanup[t] = "ok"

print(json.dumps({
    "isolated_db": isolated_db,
    "restored_tables": sorted(set(tables)),
    "statements": len(statements),
    "skipped": sorted(set(str(x) for x in skipped))[:20],
    "checksum_diff": diff,
    "cleanup": cleanup,
    "accounts": len(accounts),
}, ensure_ascii=False))
'@ | Set-Content -LiteralPath $pyLocal -Encoding UTF8

$remotePy = "/tmp/ugb-stress-restore-$Stamp.py"
& scp -i $SshKey $pyLocal "${Remote}:$remotePy"
if ($LASTEXITCODE -ne 0) { throw 'Upload restore helper failed' }
$tableList = ($manifestTables -join ',')
$out = (& ssh -i $SshKey $Remote "python3 '$remotePy' '$Stamp' '$IsolatedDb' '$tableList' '$StartedAt' '/tmp/ugb-restore-$Stamp-accounts.txt'") -join "`n"
if ($LASTEXITCODE -ne 0) { throw 'RESTORE FAILED — BLOCKED' }
$out | Set-Content -LiteralPath (Join-Path $inDir 'restore-after.json') -Encoding UTF8
$summary = $out | ConvertFrom-Json
if ($summary.checksum_diff -and ($summary.checksum_diff.PSObject.Properties | Measure-Object).Count -gt 0) {
  throw "恢复后清单表 CHECKSUM 与测前快照不一致：$($summary.checksum_diff | ConvertTo-Json -Compress)"
}

# 只清本轮登记前缀：原来清所有 *STRESS_* 会把别的轮次/别的同学的证据一起删掉。
$redisPrefix = "STRESS_$Stamp"
& ssh -i $SshKey $Remote @"
docker exec 1Panel-redis-iAej redis-cli -n 1 --scan --pattern '${redisPrefix}*' 2>/dev/null | head -n 200 | while read -r k; do
  [ -n "`$k" ] || continue
  docker exec 1Panel-redis-iAej redis-cli -n 1 DEL "`$k" >/dev/null || true
done
rm -f '$remoteDump' '$remotePy' '/tmp/ugb-restore-$Stamp-checksums.json' '/tmp/ugb-restore-$Stamp-accounts.txt'
"@
# Cleanup is best-effort; restore success already validated by python exit code.

$ready = Invoke-WebRequest -Uri 'https://minip.jsxzygb.com/ugb-api/ready' -UseBasicParsing -TimeoutSec 20
$ready.Content | Set-Content -LiteralPath (Join-Path $inDir 'ready-after.json') -Encoding UTF8
if ($ready.Content -notmatch '"status"\s*:\s*"ready"') { throw 'ready not ready after restore' }
Remove-Item -LiteralPath $pyLocal -Force -ErrorAction SilentlyContinue

Write-Host "Restore complete for $Stamp (isolated_db=$IsolatedDb, tables=$($manifestTables.Count))"
exit 0
