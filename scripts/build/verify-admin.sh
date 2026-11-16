#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-admin"

if ! grep -q "base: '/ugb-admin/'" vite.config.ts; then
  echo "vite base must be '/ugb-admin/'" >&2
  exit 1
fi

npm ci
npm run lint
# High+ CVEs fail the gate (set UGB_NPM_AUDIT_SOFT=1 only for emergency hotfix).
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
# Guard against accidental base-path wipe of sibling site paths.
test -d dist && test -f dist/index.html
echo "verify-admin: OK"
