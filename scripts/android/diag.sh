#!/usr/bin/env bash
# Thin wrapper → canonical PowerShell script diag.ps1 (Windows UGB repo).
set -euo pipefail
DIR=$(cd "$(dirname "$0")" && pwd)
if command -v cygpath >/dev/null 2>&1; then
  WINDIR=$(cygpath -w "$DIR")
  powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$WINDIR\\diag.ps1" "$@"
else
  powershell -NoProfile -ExecutionPolicy Bypass -File "$DIR/diag.ps1" "$@"
fi
