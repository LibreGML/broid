#Requires -Version 5.1
<#
.SYNOPSIS
  Build ugb-office and publish static files to production site root (minip.jsxzygb.com/).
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
$office = Join-Path $root 'ugb-office'
$sshDir = Join-Path $env:USERPROFILE '.ssh'
$keyCandidates = @(
    (Join-Path $sshDir 'shanghai_cvm_ugb.pem'),
    (Join-Path $sshDir 'id_ed25519_1panel')
)
$key = $keyCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $key) { throw 'Missing SSH key: shanghai_cvm_ugb.pem or id_ed25519_1panel' }
$target = 'root@124.220.198.219'
$proxySrc = Join-Path $root 'server-handoff\site-minip\proxy\ugb.conf'
$proxyDst = '/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb.conf'
$apkProxySrc = Join-Path $root 'server-handoff\site-minip\proxy\ugb-apk-download.conf'
$apkProxyDst = '/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb-apk-download.conf'

Write-Host 'AUTO-DEPLOY: ugb-office static (site root /)' -ForegroundColor Cyan
Push-Location $office
try {
  npm run build
  if ($LASTEXITCODE -ne 0) { throw 'ugb-office build failed' }
} finally {
  Pop-Location
}

$dist = Join-Path $office 'dist'
if (-not (Test-Path (Join-Path $dist 'index.html'))) { throw 'missing dist/index.html' }

$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$tgz = Join-Path $env:TEMP "ugb-office-$stamp.tgz"
& tar -czf $tgz -C $dist .
if ($LASTEXITCODE -ne 0) { throw 'tar office dist failed' }

$remoteSh = Join-Path $env:TEMP 'ugb-office-publish.sh'
$siteIndex = '/opt/1panel/www/sites/minip.jsxzygb.com/index'
$sh = @"
#!/usr/bin/env bash
set -euo pipefail
RELEASE='$stamp'
SITE_INDEX='$siteIndex'
OFFICE_HOME=/opt/200gb-ssd/ugb-office
mkdir -p "`$OFFICE_HOME/releases/`$RELEASE"
tar -xzf /tmp/ugb-office-dist.tgz -C "`$OFFICE_HOME/releases/`$RELEASE"
ln -sfn "`$OFFICE_HOME/releases/`$RELEASE" "`$OFFICE_HOME/current"
# Preserve admin + download while replacing root SPA assets
mkdir -p "`$SITE_INDEX/download"
rsync -a --delete \
  --exclude 'ugb-admin' \
  --exclude 'download' \
  --exclude '404.html' \
  "`$OFFICE_HOME/current/" "`$SITE_INDEX/"
install -m 644 /tmp/ugb.conf '$proxyDst'
install -m 644 /tmp/ugb-apk-download.conf '$apkProxyDst'
OR=`$(docker ps --format '{{.Names}}' | grep -m1 '1Panel-openresty' || true)
if [[ -n "`$OR" ]]; then
  docker exec "`$OR" nginx -t
  docker exec "`$OR" nginx -s reload
fi
rm -f /tmp/ugb-office-dist.tgz /tmp/ugb.conf /tmp/ugb-apk-download.conf /tmp/ugb-office-publish.sh
CODE=`$(curl -sS -o /dev/null -w "%{http_code}" https://minip.jsxzygb.com/ || true)
TITLE=`$(curl -sS https://minip.jsxzygb.com/ | tr -d '\n' | sed -n 's/.*<title>\([^<]*\)<\/title>.*/\1/p' | head -c 80)
echo "HTTP_`$CODE title=`$TITLE"
case "`$CODE" in 200|304) exit 0 ;; *) exit 1 ;; esac
"@
[IO.File]::WriteAllText($remoteSh, ($sh -replace "`r`n", "`n" -replace "`r", "`n"), (New-Object System.Text.UTF8Encoding $false))

& scp -i $key $tgz "${target}:/tmp/ugb-office-dist.tgz"
if ($LASTEXITCODE -ne 0) { throw 'scp dist failed' }
& scp -i $key $proxySrc "${target}:/tmp/ugb.conf"
if ($LASTEXITCODE -ne 0) { throw 'scp ugb.conf failed' }
& scp -i $key $apkProxySrc "${target}:/tmp/ugb-apk-download.conf"
if ($LASTEXITCODE -ne 0) { throw 'scp apk conf failed' }
& scp -i $key $remoteSh "${target}:/tmp/ugb-office-publish.sh"
if ($LASTEXITCODE -ne 0) { throw 'scp publish script failed' }

& ssh -i $key $target "bash /tmp/ugb-office-publish.sh"
if ($LASTEXITCODE -ne 0) { throw 'remote office publish failed' }
Write-Host "OK ugb-office published release=$stamp" -ForegroundColor Green
