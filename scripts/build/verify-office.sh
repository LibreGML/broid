#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-office"
npm ci
npm run lint
if ! npm audit --audit-level=high; then
  if [[ "${UGB_NPM_AUDIT_SOFT:-0}" == "1" ]]; then
    echo "WARN: npm audit failed (soft mode)" >&2
  else
    echo "ERROR: npm audit --audit-level=high failed" >&2
    exit 1
  fi
fi
npm run build
test -f dist/index.html
echo "verify-office: OK"
