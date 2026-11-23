#!/usr/bin/env bash
# Install apt packages in CI (root or sudo).
set -euo pipefail
if [[ $# -lt 1 ]]; then
  echo "usage: ensure-packages.sh pkg..." >&2
  exit 2
fi
run() {
  if [[ "$(id -u)" -eq 0 ]]; then
    "$@"
  elif command -v sudo >/dev/null 2>&1; then
    sudo "$@"
  else
    echo "need root or sudo to install: $*" >&2
    exit 1
  fi
}
run apt-get update -y
# Optional: keep downloaded .deb files in a CI-cached dir (UGB_APT_ARCHIVES)
# so the next run skips the download (e.g. ~120 MB of JDK 17).
APT_OPTS=()
if [[ -n "${UGB_APT_ARCHIVES:-}" ]]; then
  mkdir -p "$UGB_APT_ARCHIVES/partial"
  APT_OPTS=(-o "Dir::Cache::Archives=$UGB_APT_ARCHIVES" -o APT::Keep-Downloaded-Packages=true)
fi
run apt-get install -y --no-install-recommends "${APT_OPTS[@]}" "$@"
