#Requires -Version 5.1
<#
.SYNOPSIS
  压测后恢复 ugb_* dump，清理 STRESS Redis key，冒烟 /ready。
#>
param(
  [Parameter(Mandatory = $true)][string]$Stamp,
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = '',
  [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }

$inDir = Join-Path $root "server-handoff\stress\$Stamp"
$dump = Join-Path $inDir 'ugb-tables.sql.gz'
if (-not (Test-Path -LiteralPath $dump)) { throw "Missing dump: $dump" }
if (-not (Test-Path -LiteralPath (Join-Path $inDir 'manifest.json'))) { throw "Missing manifest for $Stamp" }

if ($DryRun) {
  Write-Host "DryRun OK: would restore $dump"
  exit 0
}

$remoteDump = "/tmp/ugb-restore-$Stamp.sql.gz"
& scp -i $SshKey $dump "${Remote}:$remoteDump"
if ($LASTEXITCODE -ne 0) { throw 'Upload dump failed' }

$pyLocal = Join-Path $inDir '_restore_ugb.py'
@'
import gzip, os, re, subprocess, sys
stamp = sys.argv[1]
src = f"/tmp/ugb-restore-{stamp}.sql.gz"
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
mysql_ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")
mysql = ["docker", "exec", "-i", mysql_ctr, "mysql", "-h", "127.0.0.1", "-P", "3306", "-u", user, f"-p{pwd}", db]
with gzip.open(src, "rb") as gz:
    proc = subprocess.Popen(mysql, stdin=subprocess.PIPE, stderr=subprocess.PIPE)
    while True:
        chunk = gz.read(1024 * 1024)
        if not chunk:
            break
        proc.stdin.write(chunk)
    proc.stdin.close()
    err = proc.stderr.read().decode("utf-8", "replace")
    if proc.wait() != 0:
        sys.stderr.write(err)
        sys.exit(proc.returncode)
print("mysql_restore_ok")
'@ | Set-Content -LiteralPath $pyLocal -Encoding UTF8

$remotePy = "/tmp/ugb-stress-restore-$Stamp.py"
& scp -i $SshKey $pyLocal "${Remote}:$remotePy"
& ssh -i $SshKey $Remote "python3 $remotePy $Stamp"
if ($LASTEXITCODE -ne 0) { throw 'RESTORE FAILED — BLOCKED' }
& ssh -i $SshKey $Remote @"
docker exec 1Panel-redis-iAej redis-cli -n 1 --scan --pattern '*STRESS_*' 2>/dev/null | head -n 200 | while read -r k; do
  [ -n \"`$k\" ] || continue
  docker exec 1Panel-redis-iAej redis-cli -n 1 DEL \"`$k\" >/dev/null || true
done
rm -f '$remoteDump' '$remotePy'
"@
# Cleanup is best-effort; restore success already validated by python exit code.

$ready = Invoke-WebRequest -Uri 'https://minip.jsxzygb.com/ugb-api/ready' -UseBasicParsing -TimeoutSec 20
$ready.Content | Set-Content -LiteralPath (Join-Path $inDir 'ready-after.json') -Encoding UTF8
if ($ready.Content -notmatch '"status"\s*:\s*"ready"') { throw 'ready not ready after restore' }
Remove-Item -LiteralPath $pyLocal -Force -ErrorAction SilentlyContinue

Write-Host "Restore complete for $Stamp"
exit 0
