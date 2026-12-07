#Requires -Version 5.1
<#
.SYNOPSIS
  压测前快照闸门：ready/metrics、release/schema、隔离库 + 清单表的 ugb_* mysqldump 与校验和基线。
.DESCRIPTION
  #44.7/#44.9：只 dump 压测会写到的清单表（stress-policy.ps1），不再把整库 ugb_*
  一起 dump；同时记录每张表的 CHECKSUM 作为基线，测后据此核对差异。
  生产库只读：dump 走 --single-transaction + 清单表，恢复/清理一律进隔离库。
#>
param(
  [string]$Stamp = (Get-Date -Format 'yyyyMMdd-HHmmss'),
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [string]$IsolatedDb = 'ugb_stress_restore'
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
. (Join-Path $PSScriptRoot 'stress-policy.ps1')

$IsolatedDb = Assert-StressIsolatedDb -Name $IsolatedDb
$tables = @($StressPolicy.Tables)
foreach ($t in $tables) {
  if (Test-StressMoneyTable -Name $t) {
    throw "拒绝把资金表 $t 放进压测表清单（#44.6）"
  }
}
if ($tables.Count -lt 1) { throw '压测表清单为空' }

$outDir = Join-Path $root "server-handoff\stress\$Stamp"
New-Item -ItemType Directory -Path $outDir -Force | Out-Null

$readyUrl = 'https://minip.jsxzygb.com/ugb-api/ready'
(Invoke-WebRequest -Uri $readyUrl -UseBasicParsing -TimeoutSec 20).Content |
  Set-Content -LiteralPath (Join-Path $outDir 'ready-before.json') -Encoding UTF8

# /ugb-api/metrics is not reachable from the public Internet. Fetch on the host over SSH and store
# each replica separately: going through the lb lands on either replica, which makes before/after
# snapshots incomparable.
$metricsFetch = Join-Path $root 'scripts\diagnose\metrics-fetch.ps1'
try {
  & $metricsFetch -Format json -Target all -Remote $Remote -SshKey $SshKey |
    Set-Content -LiteralPath (Join-Path $outDir 'metrics-before.json') -Encoding UTF8
} catch {
  '{"status":"unavailable"}' | Set-Content -LiteralPath (Join-Path $outDir 'metrics-before.json') -Encoding UTF8
}

$remoteMeta = & ssh -i $SshKey $Remote "set -e; RUN=/opt/200gb-ssd/ugb-server; echo current_release=`$(cat `$RUN/.current-release 2>/dev/null || true); echo schema_version=`$(cat `$RUN/.schema-version 2>/dev/null || true); echo last_good_image=`$(cat `$RUN/.last-good-image 2>/dev/null || true)"
$remoteMeta | Set-Content -LiteralPath (Join-Path $outDir 'runtime-meta.txt') -Encoding UTF8

# Upload a Python helper to avoid PowerShell quote mangling of remote heredocs.
$pyLocal = Join-Path $outDir '_dump_ugb.py'
@'
import gzip, json, os, re, subprocess, sys
stamp = sys.argv[1]
tables = [t.strip() for t in sys.argv[2].split(",") if t.strip()]
out = f"/tmp/ugb-stress-{stamp}.sql.gz"
env = {}
for line in open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")
dsn = env.get("UGB_MYSQL_DSN", "")
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
if not m:
    sys.exit("Cannot parse UGB_MYSQL_DSN")
user, pwd, hostport, db = m.groups()
host, port = hostport.split(":")
# Prefer dockerized 1Panel MySQL client (host often has no mysql CLI).
mysql_ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")
def dcmd(bin_name, *args):
    return ["docker", "exec", "-i", mysql_ctr, bin_name, "-N", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", *args]
existing = set(subprocess.check_output(
    dcmd("mysql", db, "-e", "SHOW TABLES LIKE 'ugb_%'"),
    text=True,
).split())
missing = [t for t in tables if t not in existing]
if missing:
    sys.exit("Missing stress tables in production db: " + ",".join(missing))
# 只读：--single-transaction 一致性快照，只 dump 清单表，不写生产库。
cmd = ["docker", "exec", "-i", mysql_ctr, "mysqldump", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", "--single-transaction", "--quick", "--skip-lock-tables", db] + tables
proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
with gzip.open(out, "wb") as gz:
    while True:
        chunk = proc.stdout.read(1024 * 1024)
        if not chunk:
            break
        gz.write(chunk)
err = proc.stderr.read().decode("utf-8", "replace")
if proc.wait() != 0:
    sys.stderr.write(err)
    sys.exit(proc.returncode)
# 基线：每张清单表的 CHECKSUM，供测后核对「看起来被改了但不在预期内」的表。
rows = subprocess.check_output(
    dcmd("mysql", db, "-e", "CHECKSUM TABLE " + ", ".join("`" + t + "`" for t in tables)),
    text=True,
)
checksums = {}
for line in rows.splitlines():
    parts = line.split("\t")
    if len(parts) == 2:
        checksums[parts[0].split(".")[-1].strip("`")] = parts[1].strip()
print(out)
print(json.dumps(checksums, ensure_ascii=False))
'@ | Set-Content -LiteralPath $pyLocal -Encoding UTF8

$remotePy = "/tmp/ugb-stress-dump-$Stamp.py"
& scp -i $SshKey $pyLocal "${Remote}:$remotePy"
if ($LASTEXITCODE -ne 0) { throw 'Upload dump helper failed' }
$tableList = ($tables -join ',')
$out = & ssh -i $SshKey $Remote "python3 '$remotePy' '$Stamp' '$tableList'"
if ($LASTEXITCODE -ne 0 -or $out.Count -lt 1 -or [string]::IsNullOrWhiteSpace($out[0])) {
  throw 'Remote stress-table dump failed — BLOCKED before stress'
}
$dumpPath = ([string]$out[0]).Trim()
& scp -i $SshKey "${Remote}:$dumpPath" (Join-Path $outDir 'ugb-tables.sql.gz')
if ($LASTEXITCODE -ne 0) { throw 'SCP dump failed' }
# 只读生产：dump 完立刻清掉远端的临时文件（含临时 python）。
& ssh -i $SshKey $Remote "rm -f '$dumpPath' '$remotePy'"
if ($LASTEXITCODE -ne 0) { throw 'Remote cleanup failed' }

$checksums = '{}'
if ($out.Count -ge 2 -and -not [string]::IsNullOrWhiteSpace([string]$out[1])) {
  $checksums = ([string]$out[1]).Trim()
}
$checksums | Set-Content -LiteralPath (Join-Path $outDir 'checksums-before.json') -Encoding UTF8

# manifest 用 JSON：恢复/清理要按登记字段取值（表清单、隔离库、账号、窗口）。
[pscustomobject]@{
  stamp            = $Stamp
  ready            = $readyUrl
  dump             = 'ugb-tables.sql.gz'
  isolated_db      = $IsolatedDb
  tables           = $tableList
  checksums        = 'checksums-before.json'
  isolation_header = 'X-Ugb-Stress: 1'
  biz_prefix       = 'STRESS_'
  accounts         = (@(Get-StressAccountPhones) -join ',')
  notes            = 'Do not stress real boss / welfare special / real pay orders'
} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $outDir 'manifest.json') -Encoding UTF8
Remove-Item -LiteralPath $pyLocal -Force -ErrorAction SilentlyContinue

Write-Host "Backup ready: $outDir (tables=$($tables.Count), isolated_db=$IsolatedDb)"
exit 0
