#Requires -Version 5.1
<#
.SYNOPSIS
  在压测主机安装 vegeta + k6。优先本机 tools/ 上传（规避机房拉 GitHub 失败）。
#>
param(
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }

$tools = Join-Path $root 'tools'
$k6Local = Join-Path $tools 'k6\linux\k6-v0.54.0-linux-amd64\k6'
$vegLocal = ''
# Prefer already-built linux vegeta if present; else rely on remote curl / go.
$vegCandidates = @(
  (Join-Path $tools 'vegeta\vegeta'),
  (Join-Path $tools 'vegeta\linux\vegeta')
)
foreach ($c in $vegCandidates) { if (Test-Path $c) { $vegLocal = $c; break } }

& ssh -i $SshKey $Remote 'mkdir -p /opt/200gb-ssd/ugb-stress/bin'

if (Test-Path $k6Local) {
  Write-Host "Uploading local k6 → remote"
  & scp -i $SshKey $k6Local "${Remote}:/opt/200gb-ssd/ugb-stress/bin/k6"
  if ($LASTEXITCODE -ne 0) { throw 'k6 upload failed' }
  & ssh -i $SshKey $Remote 'chmod +x /opt/200gb-ssd/ugb-stress/bin/k6'
}

if ($vegLocal -and (Test-Path $vegLocal)) {
  Write-Host "Uploading local vegeta → remote"
  & scp -i $SshKey $vegLocal "${Remote}:/opt/200gb-ssd/ugb-stress/bin/vegeta"
  & ssh -i $SshKey $Remote 'chmod +x /opt/200gb-ssd/ugb-stress/bin/vegeta'
}

$remoteSh = @'
set -euo pipefail
mkdir -p /opt/200gb-ssd/ugb-stress/bin
cd /tmp
if [[ ! -x /opt/200gb-ssd/ugb-stress/bin/vegeta ]]; then
  curl -fsSL -o vegeta.tgz https://github.com/tsenart/vegeta/releases/download/v12.12.0/vegeta_12.12.0_linux_amd64.tar.gz \
    || curl -fsSL -o vegeta.tgz https://ghproxy.com/https://github.com/tsenart/vegeta/releases/download/v12.12.0/vegeta_12.12.0_linux_amd64.tar.gz
  tar -xzf vegeta.tgz vegeta
  install -m 0755 vegeta /opt/200gb-ssd/ugb-stress/bin/vegeta
  rm -f vegeta vegeta.tgz
fi
if [[ ! -x /opt/200gb-ssd/ugb-stress/bin/k6 ]]; then
  echo "k6 missing — upload from workstation tools/k6/linux first" >&2
  exit 2
fi
ulimit -n 65535 || true
/opt/200gb-ssd/ugb-stress/bin/vegeta -version
/opt/200gb-ssd/ugb-stress/bin/k6 version
echo INSTALL_OK
'@

$local = Join-Path $env:TEMP 'ugb-install-stress-tools.sh'
[IO.File]::WriteAllText($local, ($remoteSh -replace "`r`n", "`n" -replace "`r", "`n"))
& scp -i $SshKey $local "${Remote}:/tmp/ugb-install-stress-tools.sh"
& ssh -i $SshKey -o ServerAliveInterval=30 $Remote 'bash /tmp/ugb-install-stress-tools.sh'
if ($LASTEXITCODE -ne 0) { throw 'remote tool install failed' }
Write-Host 'Remote vegeta/k6 ready under /opt/200gb-ssd/ugb-stress/bin'
exit 0
