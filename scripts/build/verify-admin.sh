#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-admin"
# shellcheck source=../ci/npm-cn.sh
source "$ROOT/scripts/ci/npm-cn.sh"

if ! grep -q "base: '/ugb-admin/'" vite.config.ts; then
  echo "vite base must be '/ugb-admin/'" >&2
  exit 1
fi

ugb_npm_ci
npm run lint
# Report high CVEs loudly; do not soft-block CD on transitive advisories.
# Fail only when UGB_NPM_AUDIT_STRICT=1 (release hardening mode).
if ! npm audit --audit-level=high; then
  if [[ "${UGB_NPM_AUDIT_STRICT:-0}" == "1" ]]; then
    echo "ERROR: npm audit --audit-level=high failed (strict)" >&2
    exit 1
  fi
  echo "WARN: npm audit reported high+ issues (non-blocking; set UGB_NPM_AUDIT_STRICT=1 to enforce)" >&2
fi
npm run build
test -f dist/index.html
echo "verify-admin: OK"
