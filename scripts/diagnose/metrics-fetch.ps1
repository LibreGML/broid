#Requires -Version 5.1
<#
.SYNOPSIS
  Fetch ugb-api metrics over SSH from the production host.
.DESCRIPTION
  /ugb-api/metrics is not reachable from the public Internet. This script runs the fetch on
  the production host and prints the body, so it needs the production SSH key.
.NOTES
  Idempotent: yes. Destructive: no (read-only GET on the host loopback).
  -Target lb    host loopback 127.0.0.1:8080 through the load balancer; lands on either replica
  -Target api   the ugb-api replica only
  -Target api2  the ugb-api-2 replica only
  -Target all   both replicas as one JSON object {"api":{...},"api2":{...}}; JSON only
  -Format prometheus  print the Prometheus text exposition instead of the JSON summary
  Usage:
    powershell -NoProfile -File .\scripts\diagnose\metrics-fetch.ps1
    powershell -NoProfile -File .\scripts\diagnose\metrics-fetch.ps1 -Format prometheus -Target api
#>
param(
  [ValidateSet('json', 'prometheus')]
  [string]$Format = 'json',
  [ValidateSet('lb', 'api', 'api2', 'all')]
  [string]$Target = 'lb',
  [string]$Remote = 'root@124.220.198.219',
  [string]$SshKey = ''
)
$ErrorActionPreference = 'Stop'
if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE '.ssh\id_ed25519_1panel' }
if (-not (Test-Path -LiteralPath $SshKey)) { throw "SSH key not found: $SshKey (path: docs/ops/credentials-ledger.md)" }
if ($Target -eq 'all' -and $Format -ne 'json') {
  throw '-Target all only supports -Format json; request each replica separately for Prometheus text.'
}

$url = 'http://127.0.0.1:8080/metrics'
if ($Format -eq 'prometheus') { $url = $url + '?format=prometheus' }
$containers = @{ api = 'ugb-api'; api2 = 'ugb-api-2' }

function Get-FetchCommand([string]$Container) {
  if ($Container) { return "docker exec $Container wget -qO- '$url'" }
  return "curl -fsS --max-time 10 '$url'"
}

function Invoke-RemoteFetch([string]$Command) {
  # PS 5.1 turns native stderr lines into terminating errors while ErrorActionPreference is Stop.
  $previous = $ErrorActionPreference
  $ErrorActionPreference = 'Continue'
  try {
    $out = & ssh -i $SshKey -o BatchMode=yes -o ConnectTimeout=15 $Remote $Command 2>&1
    $code = $LASTEXITCODE
  } finally { $ErrorActionPreference = $previous }
  if ($code -ne 0) { throw "remote fetch failed (exit $code): $Command $out" }
  return ($out -join "`n")
}

if ($Target -eq 'all') {
  $result = [ordered]@{}
  foreach ($name in @('api', 'api2')) {
    $result[$name] = Invoke-RemoteFetch (Get-FetchCommand $containers[$name]) | ConvertFrom-Json
  }
  $result | ConvertTo-Json -Depth 6
  exit 0
}
if ($Target -eq 'lb') { Write-Output (Invoke-RemoteFetch (Get-FetchCommand)) }
else { Write-Output (Invoke-RemoteFetch (Get-FetchCommand $containers[$Target])) }
exit 0
