#!/usr/bin/env bash
# Local/CI gate for ugb-server (Linux).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-server"

# Prefer CN proxy; fall back to direct (Dockerfile.ugb uses goproxy.cn too).
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
export GOSUMDB="${GOSUMDB:-sum.golang.google.cn}"

echo "== gofmt =="
# Warn-only: large existing drift must not block CD; tighten per-package later.
bad="$(gofmt -l . | grep -v vendor || true)"
if [[ -n "$bad" ]]; then
  echo "WARN gofmt drift (non-blocking):" >&2
  echo "$bad" | head -n 40 >&2
fi

echo "== go mod tidy =="
cp go.mod go.mod.before
cp go.sum go.sum.before
go mod tidy
if ! cmp -s go.mod go.mod.before || ! cmp -s go.sum go.sum.before; then
  echo "go mod tidy would change go.mod/go.sum" >&2
  diff -u go.mod.before go.mod || true
  exit 1
fi
rm -f go.mod.before go.sum.before

echo "== go vet =="
go vet ./...

echo "== go test =="
go test ./...

echo "== go build =="
go build -o /tmp/ugb-server-ci ./cmd/server
go build -o /tmp/ugb-migrate-ci ./cmd/migrate
go build -o /tmp/ugb-familypurge-ci ./cmd/familypurge
rm -f /tmp/ugb-server-ci /tmp/ugb-migrate-ci /tmp/ugb-familypurge-ci

echo "== migration embed consistency =="
command -v python3 >/dev/null 2>&1 || { echo "python3 required for migration check" >&2; exit 1; }
python3 - <<'PY'
import re, pathlib, sys
root = pathlib.Path('.')
embed = (root/'migrations'/'embed.go').read_text(encoding='utf-8')
def const(name):
    m = re.search(rf'{name}\s+uint\s*=\s*(\d+)', embed)
    if not m:
        sys.exit(f'missing {name}')
    return int(m.group(1))
latest = const('LatestVersion')
max_rt = const('MaxRuntimeVersion')
nums = []
for p in (root/'migrations').glob('*.sql'):
    m = re.match(r'(\d+)_', p.name)
    if m:
        nums.append(int(m.group(1)))
if not nums:
    sys.exit('no migration sql')
hi = max(nums)
if latest != hi:
    sys.exit(f'LatestVersion={latest} but highest sql={hi}')
if max_rt < latest:
    sys.exit(f'MaxRuntimeVersion={max_rt} < LatestVersion={latest}')
print(f'OK LatestVersion={latest} sql_max={hi}')
PY

echo "verify-server: OK"
