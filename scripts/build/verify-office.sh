#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-office"
npm ci
npm run lint
npm audit --audit-level=high || {
  echo "WARN: npm audit reported issues or failed; re-check before release" >&2
}
npm run build
test -f dist/index.html
echo "verify-office: OK"
