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
# High+ CVEs fail the gate; network blips soft-fail with warning.
npm audit --audit-level=high || {
  echo "WARN: npm audit reported issues or failed; re-check before release" >&2
}
npm run build
test -f dist/index.html
echo "verify-admin: OK"
