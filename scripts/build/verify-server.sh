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

# 15 个 MySQL 集成测试是支付/退款/资产/鉴权等的关键路径；没有真实实例时它们会
# 直接 skip，go test ./... 依然全绿（#39）。CI 必须真跑：起一次性实例、缺环境即失败。
UGB_MYSQL_TESTS="TestMySQLSignedPaymentNotifySettlement
TestMySQLWxTransactionUniqueGuard
TestMySQLMixedDualPoolRefundWritesBothLedgerRows
TestMySQLWelfareOnlyRefundSingleRow
TestMySQLAssetsGateStillBoots
TestMySQLGiftReceiverAndReplayPermissions
TestMySQLReplayRevocationInvalidatesAuthCache
TestMySQLUserRevGenerationFailsClosed
TestMySQLSecurity
TestMySQLChatAuthorization
TestMySQLPrivateRelationConcealment
TestMySQLActiveGamesSerializeAcceptPollingAndResign
TestMySQLInviteParticipantPermissions
TestMySQLSoloQueueConcurrentPairing
TestMySQLPartyVsPartyKeepsTeammatesOpposite
TestMySQLPrivateRoomStartsAndPlays
TestMySQLFavoriteRoomVisibility
TestMySQLCommentMedia
TestMySQLReviewedMigrationRunner
TestMySQLOfficeContactDedupe"

echo "== mysql integration database =="
MYSQL_ENV_FILE=""
MYSQL_START_ERR=/tmp/ugb-mysql-start.err
if MYSQL_ENV_FILE="$(bash "$ROOT/scripts/ci/mysql-test-db.sh" start 2>"$MYSQL_START_ERR" | tail -n1)"; then
  :
else
  MYSQL_ENV_FILE=""
fi
if [[ -n "$MYSQL_ENV_FILE" && -f "$MYSQL_ENV_FILE" ]]; then
  # shellcheck disable=SC1090
  source "$MYSQL_ENV_FILE"
  trap 'bash "$ROOT/scripts/ci/mysql-test-db.sh" stop >/dev/null 2>&1 || true' EXIT
  # 起实例的过程日志（job 网络、就绪地址、Redis 状态）一并打印，CI 失败时可直接定位。
  cat "$MYSQL_START_ERR" >&2 || true
  echo "mysql integration: ready ($UGB_AUTH_TEST_MYSQL_DSN)"
elif [[ "${UGB_REQUIRE_MYSQL_TESTS:-0}" == "1" ]]; then
  cat "$MYSQL_START_ERR" >&2 || true
  echo "ERROR: CI 要求真实 MySQL 集成测试，但本机起不了实例（#39）" >&2
  exit 1
else
  cat "$MYSQL_START_ERR" >&2 || true
  echo "WARN: 未启动本地 MySQL；本地允许跳过（CI 以 UGB_REQUIRE_MYSQL_TESTS=1 强制）" >&2
fi

echo "== go test =="
if [[ "${UGB_REQUIRE_MYSQL_TESTS:-0}" != "1" ]]; then
  go test ./...
else
  set +e
  go test -count=1 -v ./... > /tmp/ugb-go-test.log 2>&1
  TEST_RC=$?
  set -e
  tail -n 120 /tmp/ugb-go-test.log
  if [[ $TEST_RC -ne 0 ]]; then
    # tail 会截掉失败细节；失败时把具体失败用例与包单独打出来（否则 CI 只说 FAIL）。
    echo "== failing tests ==" >&2
    grep -E '^(--- FAIL|FAIL[[:space:]]|panic:|\s+\S+_test\.go:[0-9]+:)' /tmp/ugb-go-test.log | head -n 40 >&2 || true
    echo "go test failed (exit=$TEST_RC)" >&2
    exit $TEST_RC
  fi
  # 验收：15 个文件里的每个 MySQL 用例都必须真的 PASS，不能出现 SKIP。
  MISSING=0
  for name in $UGB_MYSQL_TESTS; do
    if grep -q -- "^--- SKIP: $name " /tmp/ugb-go-test.log; then
      echo "ERROR: $name 在 CI 中被跳过" >&2
      MISSING=1
    elif ! grep -q -- "^--- PASS: $name " /tmp/ugb-go-test.log; then
      echo "ERROR: 未看到 $name 通过（可能从未运行）" >&2
      MISSING=1
    fi
  done
  PASSES=$(grep -c "^--- PASS:" /tmp/ugb-go-test.log || true)
  SKIPS=$(grep -c "^--- SKIP:" /tmp/ugb-go-test.log || true)
  echo "mysql integration: PASS=$PASSES SKIP=$SKIPS"
  if [[ "$MISSING" -ne 0 ]]; then
    exit 1
  fi
fi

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
