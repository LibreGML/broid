#!/usr/bin/env bash
# 双副本故障演练：只在隔离环境跑四个场景，绝不操作生产（#47）。
#
# 为什么默认 dry-run：停副本会影响可用性。脚本必须先显式 --execute，
# 且 DRILL_BASE_URL 不能是生产域名；容器名由调用方指定为隔离环境里的副本。
#
# 四个场景：
#   A 单副本异常   停 REPLICA_A 后 ready 仍 200（LB 把流量送到 B）；
#   B 切换前失败   A 已停再停 B，两副本都不可用时 ready 必须明确失败；
#   C 迁移后失败   A 以异常状态启动（迁移后版本），要求明确失败/回切，不能静默半可用；
#   D 恢复         两个副本重启回正常版本，ready 恢复 200。
set -euo pipefail

BASE_URL="${DRILL_BASE_URL:-}"
REPLICA_A="${UGB_REPLICA_A:-ugb-api}"
REPLICA_B="${UGB_REPLICA_B:-ugb-api-2}"
EXECUTE=0
for arg in "$@"; do
  case "$arg" in
    --execute) EXECUTE=1 ;;
    --help|-h)
      echo "用法: DRILL_BASE_URL=https://<隔离环境>/ugb-api UGB_REPLICA_A=... UGB_REPLICA_B=... $0 [--execute]"
      exit 0
      ;;
    *) echo "unknown arg: $arg" >&2; exit 2 ;;
  esac
done

if [[ -z "$BASE_URL" ]]; then
  echo "ERROR: 必填 DRILL_BASE_URL（隔离环境）" >&2
  exit 2
fi
if [[ "$BASE_URL" == *"minip.jsxzygb.com"* ]]; then
  echo "ERROR: 拒绝在生产域名跑故障演练：$BASE_URL" >&2
  exit 2
fi

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
EVIDENCE="${DRILL_EVIDENCE_DIR:-$ROOT/evidence/$(date +%F)/ops/dual-replica-drill}"
mkdir -p "$EVIDENCE"

record() {
  printf '%s\n' "$*" | tee -a "$EVIDENCE/drill.log"
}

ready_probe() {
  local code
  code="$(curl -s -o "$EVIDENCE/ready.json" -w '%{http_code}' "${BASE_URL%/}/ready" || echo 000)"
  echo "$code"
}

run_step() {
  local desc="$1"; shift
  if [[ "$EXECUTE" -eq 1 ]]; then
    record "EXEC: $desc"
    "$@"
  else
    record "DRY-RUN: $desc -> $*"
  fi
}

record "drill start $(date -Is) base=$BASE_URL a=$REPLICA_A b=$REPLICA_B execute=$EXECUTE"

# 场景 A：单副本异常。停 A 后 LB 应把流量全部送到 B。
run_step "A stop $REPLICA_A" docker stop "$REPLICA_A"
if [[ "$EXECUTE" -eq 1 ]]; then
  sleep 5
  a_code="$(ready_probe)"
  record "A ready code=$a_code"
  if [[ "$a_code" != "200" ]]; then
    record "A FAIL: 单副本异常时 ready 不可用"
    exit 1
  fi
fi

# 场景 B：切换前失败。A 已停再停 B，两副本都不可用时必须明确失败。
run_step "B stop $REPLICA_B" docker stop "$REPLICA_B"
if [[ "$EXECUTE" -eq 1 ]]; then
  sleep 5
  b_code="$(ready_probe)"
  record "B ready code=$b_code"
  if [[ "$b_code" == "200" ]]; then
    record "B FAIL: 两副本都停时 ready 仍 200，说明流量打到了别处"
    exit 1
  fi
fi

# 场景 C：迁移后失败。
# 该场景要求一个「迁移已跑完、业务冒烟失败」的版本，用 docker start 换个镜像做不到，
# 所以由调用方提供 DRILL_POST_MIGRATION_CMD（在隔离环境构建/切换异常版本）；
# 没提供就明确记为 SKIP，不假装演练过这一场景。
if [[ -n "${DRILL_POST_MIGRATION_CMD:-}" ]]; then
  run_step "C post-migration broken build" bash -c "$DRILL_POST_MIGRATION_CMD"
  if [[ "$EXECUTE" -eq 1 ]]; then
    sleep 8
    c_code="$(ready_probe)"
    record "C ready code=$c_code (期望非 200，或 5xx 明确报错)"
    if [[ "$c_code" == "200" ]]; then
      record "C FAIL: 迁移后异常版本仍 ready，说明故障没有被暴露"
      exit 1
    fi
  fi
else
  record "C SKIP: 未提供 DRILL_POST_MIGRATION_CMD，本场景未验证"
fi

# 场景 D：恢复。两副本回正常版本，ready 恢复 200。
run_step "D restart $REPLICA_A $REPLICA_B" docker restart "$REPLICA_A" "$REPLICA_B"
if [[ "$EXECUTE" -eq 1 ]]; then
  deadline=$((SECONDS + 120))
  d_code=000
  while (( SECONDS < deadline )); do
    d_code="$(ready_probe)"
    [[ "$d_code" == "200" ]] && break
    sleep 3
  done
  record "D ready code=$d_code"
  if [[ "$d_code" != "200" ]]; then
    record "D FAIL: 恢复后 ready 未就绪"
    exit 1
  fi
fi

record "verdict: PASS (execute=$EXECUTE)"
record "drill end $(date -Is) evidence=$EVIDENCE"
