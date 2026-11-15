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
run apt-get install -y --no-install-recommends "$@"
