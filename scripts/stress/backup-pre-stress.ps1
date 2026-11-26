#Requires -Version 5.1
<#
.SYNOPSIS
  压测前快照闸门：ready/metrics、release/schema、远程 ugb_* mysqldump。
#>
param(
  [string]$Stamp = (Get-Date -Format 'yyyyMMdd-HHmmss'),
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }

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
import gzip, os, re, subprocess, sys
stamp = sys.argv[1]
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
tables = subprocess.check_output(
    dcmd("mysql", db, "-e", "SHOW TABLES LIKE 'ugb_%'"),
    text=True,
).split()
if not tables:
    sys.exit("No ugb_* tables")
cmd = ["docker", "exec", "-i", mysql_ctr, "mysqldump", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", "--single-transaction", "--quick", db] + tables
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
print(out)
'@ | Set-Content -LiteralPath $pyLocal -Encoding UTF8

$remotePy = "/tmp/ugb-stress-dump-$Stamp.py"
& scp -i $SshKey $pyLocal "${Remote}:$remotePy"
if ($LASTEXITCODE -ne 0) { throw 'Upload dump helper failed' }
$dumpPath = & ssh -i $SshKey $Remote "python3 '$remotePy' '$Stamp'"
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($dumpPath)) {
  throw 'Remote ugb_* dump failed — BLOCKED before stress'
}
$dumpPath = $dumpPath.Trim()
& scp -i $SshKey "${Remote}:$dumpPath" (Join-Path $outDir 'ugb-tables.sql.gz')
if ($LASTEXITCODE -ne 0) { throw 'SCP dump failed' }
& ssh -i $SshKey $Remote "rm -f '$dumpPath' '$remotePy'"

@(
  "stamp=$Stamp"
  "ready=$readyUrl"
  "dump=ugb-tables.sql.gz"
  "isolation_header=X-Ugb-Stress: 1"
  "biz_prefix=STRESS_"
  "notes=Do not stress real boss / welfare special / real pay orders"
) | Set-Content -LiteralPath (Join-Path $outDir 'manifest.json') -Encoding UTF8
Remove-Item -LiteralPath $pyLocal -Force -ErrorAction SilentlyContinue

Write-Host "Backup ready: $outDir"
exit 0
