#Requires -Version 5.1
<#
.SYNOPSIS
  Build ugb-admin and publish static files to production /ugb-admin/.
#>
param()
$ErrorActionPreference = 'Stop'

function Get-RepoRoot {
  $d = $PSScriptRoot
  while ($d -and -not (Test-Path (Join-Path $d 'AGENTS.md'))) {
    $parent = Split-Path -Parent $d
    if ($parent -eq $d) { break }
    $d = $parent
  }
  if (-not (Test-Path (Join-Path $d 'AGENTS.md'))) { throw 'Cannot locate repo root.' }
  return $d
}

$root = Get-RepoRoot
$admin = Join-Path $root 'ugb-admin'
$key = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel'
$target = 'root@124.220.198.219'
$proxySrc = Join-Path $root 'server-handoff\site-minip\proxy\ugb-admin.conf'
$proxyDst = '/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb-admin.conf'

Write-Host 'AUTO-DEPLOY: ugb-admin static (/ugb-admin/)' -ForegroundColor Cyan
Push-Location $admin
try {
  npm run build
  if ($LASTEXITCODE -ne 0) { throw 'ugb-admin build failed' }
} finally {
  Pop-Location
}

$dist = Join-Path $admin 'dist'
if (-not (Test-Path (Join-Path $dist 'index.html'))) { throw 'missing dist/index.html' }

$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$tgz = Join-Path $env:TEMP "ugb-admin-$stamp.tgz"
& tar -czf $tgz -C $dist .
if ($LASTEXITCODE -ne 0) { throw 'tar admin dist failed' }

$remoteSh = Join-Path $env:TEMP 'ugb-admin-publish.sh'
# LF-only remote script (OpenResty + bash)
$siteIndex = '/opt/1panel/www/sites/minip.jsxzygb.com/index'
$sh = @"
#!/usr/bin/env bash
set -euo pipefail
RELEASE='$stamp'
SITE_INDEX='$siteIndex'
mkdir -p /opt/ugb-admin/releases/`$RELEASE/ugb-admin "`$SITE_INDEX"
tar -xzf /tmp/ugb-admin-dist.tgz -C /opt/ugb-admin/releases/`$RELEASE/ugb-admin
ln -sfn /opt/ugb-admin/releases/`$RELEASE /opt/ugb-admin/current
rm -rf "`$SITE_INDEX/ugb-admin"
cp -a /opt/ugb-admin/current/ugb-admin "`$SITE_INDEX/ugb-admin"
install -m 644 /tmp/ugb-admin.conf '$proxyDst'
OR=`$(docker ps --format '{{.Names}}' | grep -m1 '1Panel-openresty' || true)
if [[ -n "`$OR" ]]; then
  docker exec "`$OR" nginx -t
  docker exec "`$OR" nginx -s reload
fi
rm -f /tmp/ugb-admin-dist.tgz /tmp/ugb-admin.conf
CODE=`$(curl -sS -o /dev/null -w '%{http_code}' https://minip.jsxzygb.com/ugb-admin/ || true)
echo "HTTP_`$CODE"
[[ "`$CODE" == "200" || "`$CODE" == "304" ]]
"@
[IO.File]::WriteAllText($remoteSh, ($sh -replace "`r`n", "`n" -replace "`r", "`n"), (New-Object System.Text.UTF8Encoding $false))

& scp -i $key $tgz "${target}:/tmp/ugb-admin-dist.tgz"
if ($LASTEXITCODE -ne 0) { throw 'scp dist failed' }
& scp -i $key $proxySrc "${target}:/tmp/ugb-admin.conf"
if ($LASTEXITCODE -ne 0) { throw 'scp proxy conf failed' }
& scp -i $key $remoteSh "${target}:/tmp/ugb-admin-publish.sh"
if ($LASTEXITCODE -ne 0) { throw 'scp publish script failed' }

& ssh -i $key $target "bash /tmp/ugb-admin-publish.sh"
if ($LASTEXITCODE -ne 0) { throw 'remote admin publish failed' }
Write-Host "OK ugb-admin published release=$stamp" -ForegroundColor Green
