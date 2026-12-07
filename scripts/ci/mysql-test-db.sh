#!/usr/bin/env bash
# 起一个一次性 MySQL（可选 Redis）供服务端集成测试使用（#39）。
#
# 为什么需要：15 个依赖真实 MySQL 的集成测试（支付回调、退款、资产、鉴权、
# 关系、小游戏、匹配、迁移）原本在 CI 里因为没有 DSN 而永远 skip，
# go test ./... 依然全绿，门禁形同虚设。这个脚本让 CI 真正跑起来：
#   - 优先用 docker 起 mysql:8.0（与生产一致），随机宿主端口，用完即删；
#   - 没有 docker 时退回本机 mariadbd/mysqld（本地开发可用，CI 不依赖）；
#   - Redis 同样一次性实例，供鉴权重放/rev 代次用例使用。
#
# 用法：
#   scripts/ci/mysql-test-db.sh start   # 起实例，最后一行打印 env 文件路径
#   scripts/ci/mysql-test-db.sh stop    # 停实例并清理
#   scripts/ci/mysql-test-db.sh id      # 打印实例标记（排查残留）
#
# 环境变量：
#   UGB_MYSQL_TEST_ENV_DIR  env/状态目录（默认 $TMPDIR/ugb-mysql-test-<uid>）
#   UGB_MYSQL_IMAGE         镜像（默认 mysql:8.0；CI 可用内网镜像覆盖）
#   UGB_REDIS_IMAGE         镜像（默认 redis:7-alpine）
#   UGB_MYSQL_TEST_DB        隔离库名（默认 ugb_auth_test_ci）
#   UGB_MYSQL_TEST_TIMEOUT   等待就绪秒数（默认 180）
#
# 只做一次性实例：库名强制隔离前缀，端口随机，退出时删容器/停进程。
set -euo pipefail

WORK="${UGB_MYSQL_TEST_ENV_DIR:-${TMPDIR:-/tmp}/ugb-mysql-test-$(id -u)}"
ENV_FILE="$WORK/env.sh"
MYSQL_IMAGE="${UGB_MYSQL_IMAGE:-mysql:8.0}"
REDIS_IMAGE="${UGB_REDIS_IMAGE:-redis:7-alpine}"
DB_NAME="${UGB_MYSQL_TEST_DB:-ugb_auth_test_ci}"
TIMEOUT="${UGB_MYSQL_TEST_TIMEOUT:-180}"
STATE_FILE="$WORK/state"

log() { printf "%s\n" "$*" >&2; }
fail() { log "mysql-test-db: $*"; exit 1; }

# 隔离库名是这个脚本的安全边界：绝不允许指向生产库。
case "$DB_NAME" in
  ugb_auth_test_*) ;;
  *) fail "拒绝非隔离库名: $DB_NAME（必须以 ugb_auth_test_ 开头）" ;;
esac

docker_ok() {
  command -v docker >/dev/null 2>&1 && timeout 20 docker info >/dev/null 2>&1
}

free_port() {
  python3 - <<'PY'
import socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
print(s.getsockname()[1])
s.close()
PY
}

write_env() {
  local mysql_port="$1" redis_port="${2:-}"
  mkdir -p "$WORK"
  {
    printf "export UGB_AUTH_TEST_MYSQL_DSN=%s\n" "'root:@tcp(${MYSQL_DSN_HOST:-127.0.0.1}:$mysql_port)/$DB_NAME'"
    if [[ -n "$redis_port" ]]; then
      printf "export UGB_AUTH_TEST_REDIS_ADDR=%s\n" "'${REDIS_ADDR_HOST:-127.0.0.1}:$redis_port'"
    fi
  } >"$ENV_FILE"
  printf "%s\n" "$ENV_FILE"
}

# 从「当前进程」（也就是之后跑 go test 的那个容器）探测 TCP 可达。
# 用法：wait_tcp PORT 或 wait_tcp HOST PORT。
wait_tcp() {
  local host="127.0.0.1" port="$1"
  if [[ $# -ge 2 ]]; then host="$1"; port="$2"; fi
  local deadline=$((SECONDS + TIMEOUT))
  while (( SECONDS < deadline )); do
    if timeout 2 bash -c "exec 3<>/dev/tcp/$host/$port" 2>/dev/null; then
      return 0
    fi
    sleep 2
  done
  return 1
}

start_docker() {
  # 不能用 local：EXIT trap 在函数返回后才执行，那时局部变量已销毁，
  # set -u 下拿到就是 unbound variable（CI 已实测踩到）。这里用全局并先置空。
  mark=""; mysql_cid=""; redis_cid=""; mysql_port=""; redis_port=""; mysql_host=""; redis_host=""
  mark="$(date +%s)-$$-$RANDOM"

  # 在 Gitea Act Runner 里，本进程跑在 job 容器中，容器内的 127.0.0.1 是 job 容器自己，
  # 访问不到 `-p 127.0.0.1::3306` 发布在宿主机回环上的端口。所以先识别 job 网络，
  # 让 MySQL/Redis 直接加入该网络、按容器名访问；本地 docker（无 job 网络）才走端口发布。
  local job_net="" net_args=() mysql_pub=() redis_pub=()
  job_net=$(docker inspect -f '{{range $k,$v := .NetworkSettings.Networks}}{{$k}}{{"\n"}}{{end}}' "$(hostname)" 2>/dev/null | grep -m1 GITEA-ACTIONS || true)
  if [[ -n "$job_net" ]]; then
    net_args=(--network "$job_net")
    log "mysql-test-db: job network $job_net"
  else
    mysql_pub=(-p 127.0.0.1::3306)
    redis_pub=(-p 127.0.0.1::6379)
  fi

  # 失败时清理已起的容器；成功返回前必须撤掉这个 trap（见文件末尾 trap - EXIT）。
  # 本脚本作为子进程被 verify-server.sh 调用，若成功路径也触发 EXIT trap，
  # 容器会在 go test 开始前就被删掉——测试只能看到 dial 失败（#68 CI 首次红的根因）。
  trap 'docker rm -f "$mysql_cid" "$redis_cid" >/dev/null 2>&1 || true' EXIT

  mysql_cid="$(docker run -d --rm --name "ugb-ci-mysql-$mark" "${net_args[@]}" "${mysql_pub[@]}" \
    -e MYSQL_ALLOW_EMPTY_PASSWORD=yes \
    -e MYSQL_DATABASE="$DB_NAME" \
    "$MYSQL_IMAGE")" || fail "docker run mysql 失败"
  if [[ -n "$job_net" ]]; then
    mysql_host="ugb-ci-mysql-$mark"; mysql_port=3306
  else
    mysql_host="127.0.0.1"
    mysql_port="$(docker port "$mysql_cid" 3306/tcp | sed -n "s/.*:\([0-9]*\)$/\1/p")"
    [[ -n "$mysql_port" ]] || fail "无法获取 MySQL 映射端口"
  fi
  log "mysql-test-db: waiting for $MYSQL_IMAGE on $mysql_host:$mysql_port"

  # 就绪判定走 TCP 查询而不是 socket ping：mysql 镜像初始化阶段会先起一个
  # --skip-networking 的临时实例，socket ping 会提前成功，随后实例重启，测试连上即断。
  local deadline=$((SECONDS + TIMEOUT)) ready=0
  while (( SECONDS < deadline )); do
    if docker exec "$mysql_cid" mysql --protocol=tcp -h127.0.0.1 -uroot -e "SELECT 1" >/dev/null 2>&1; then
      ready=1; break
    fi
    sleep 2
  done
  (( ready )) || { docker logs --tail 50 "$mysql_cid" >&2 2>&1 || true; fail "MySQL 实例在 ${TIMEOUT}s 内未就绪"; }
  docker exec "$mysql_cid" mysql --protocol=tcp -h127.0.0.1 -uroot -e "CREATE DATABASE IF NOT EXISTS $DB_NAME" >/dev/null
  # 再从测试所在容器实测一次可达，避免「容器里 ready、测试进程连不上」。
  wait_tcp "$mysql_host" "$mysql_port" || fail "MySQL 在容器内就绪，但从当前进程连不上 $mysql_host:$mysql_port"
  MYSQL_DSN_HOST="$mysql_host"
  log "mysql-test-db: database $DB_NAME ready at $mysql_host:$mysql_port"

  if redis_cid="$(docker run -d --rm --name "ugb-ci-redis-$mark" "${net_args[@]}" "${redis_pub[@]}" "$REDIS_IMAGE" 2>/dev/null)"; then
    if [[ -n "$job_net" ]]; then
      redis_host="ugb-ci-redis-$mark"; redis_port=6379
    else
      redis_host="127.0.0.1"
      redis_port="$(docker port "$redis_cid" 6379/tcp | sed -n "s/.*:\([0-9]*\)$/\1/p")"
    fi
    if [[ -n "$redis_port" ]] && wait_tcp "$redis_host" "$redis_port"; then
      log "mysql-test-db: redis on $redis_host:$redis_port"
    else
      docker rm -f "$redis_cid" >/dev/null 2>&1 || true
      redis_cid=""; redis_host=""; redis_port=""
      log "mysql-test-db: WARN Redis 未就绪；鉴权重放用例在 CI 会失败"
    fi
  else
    redis_cid=""
    log "mysql-test-db: WARN docker run redis 失败（镜像 $REDIS_IMAGE）"
  fi

  {
    printf "kind=docker\n"
    printf "mysql_cid=%s\n" "$mysql_cid"
    printf "redis_cid=%s\n" "${redis_cid:-}"
    printf "mysql_port=%s\n" "$mysql_port"
  } >"$STATE_FILE"
  REDIS_ADDR_HOST="$redis_host"
  write_env "$mysql_port" "$redis_port"
  # 成功：容器的生命周期交给 `stop`（verify-server.sh 的 EXIT trap 调用），这里不能再删。
  trap - EXIT
}

start_native() {
  local bin=""
  for cand in mariadbd mysqld; do
    if command -v "$cand" >/dev/null 2>&1; then bin="$cand"; break; fi
  done
  [[ -n "$bin" ]] || fail "既没有 docker，也没有 mariadbd/mysqld"
  local data="$WORK/data" run="$WORK/run" port client=""
  port="$(free_port)"
  mkdir -p "$data" "$run"
  if [[ "$bin" == "mariadbd" ]]; then
    command -v mariadb-install-db >/dev/null 2>&1 || fail "缺少 mariadb-install-db"
    mariadb-install-db --no-defaults --datadir="$data" --auth-root-authentication-method=normal --skip-test-db >/dev/null 2>&1 \
      || fail "mariadb-install-db 失败"
    "$bin" --no-defaults --datadir="$data" --socket="$run/mysql.sock" --pid-file="$run/mysql.pid" \
      --port="$port" --bind-address=127.0.0.1 --skip-networking=0 \
      >"$run/mysql.log" 2>&1 &
  else
    "$bin" --no-defaults --initialize-insecure --datadir="$data" >"$run/init.log" 2>&1 \
      || fail "mysqld --initialize-insecure 失败"
    "$bin" --no-defaults --datadir="$data" --socket="$run/mysql.sock" --pid-file="$run/mysql.pid" \
      --port="$port" --bind-address=127.0.0.1 --skip-networking=0 \
      >"$run/mysql.log" 2>&1 &
  fi
  echo $! >"$run/supervisor.pid"
  log "mysql-test-db: waiting for native $bin on 127.0.0.1:$port"
  wait_tcp "$port" || fail "本机 MySQL 在 ${TIMEOUT}s 内未就绪"
  for cand in mariadb mysql; do
    if command -v "$cand" >/dev/null 2>&1; then client="$cand"; break; fi
  done
  [[ -n "$client" ]] || fail "缺少 mysql/mariadb 客户端"
  local deadline=$((SECONDS + TIMEOUT))
  while (( SECONDS < deadline )); do
    if "$client" --no-defaults --protocol=tcp -h 127.0.0.1 -P "$port" -uroot -e "SELECT 1" >/dev/null 2>&1; then
      break
    fi
    sleep 2
  done
  "$client" --no-defaults --protocol=tcp -h 127.0.0.1 -P "$port" -uroot -e "CREATE DATABASE IF NOT EXISTS $DB_NAME" >/dev/null
  log "mysql-test-db: database $DB_NAME ready"

  local redis_port=""
  if command -v redis-server >/dev/null 2>&1; then
    redis_port="$(free_port)"
    redis-server --port "$redis_port" --bind 127.0.0.1 --save "" --appendonly no --dir "$run" \
      >"$run/redis.log" 2>&1 &
    echo $! >"$run/redis.pid"
    wait_tcp "$redis_port" || { log "mysql-test-db: WARN Redis 未就绪"; redis_port=""; }
  fi

  {
    printf "kind=native\n"
    printf "supervisor_pid=%s\n" "$(cat "$run/supervisor.pid")"
    printf "mysql_port=%s\n" "$port"
    printf "redis_pid=%s\n" "$(cat "$run/redis.pid" 2>/dev/null || true)"
  } >"$STATE_FILE"
  write_env "$port" "$redis_port"
}

cmd_start() {
  mkdir -p "$WORK"
  if [[ -f "$ENV_FILE" && -f "$STATE_FILE" ]]; then
    # shellcheck disable=SC1090
    source "$ENV_FILE"
    local port
    port="$(printf "%s" "${UGB_AUTH_TEST_MYSQL_DSN:-}" | sed -n "s/.*tcp(127\.0\.0\.1:\([0-9]*\)).*/\1/p")"
    if [[ -n "$port" ]] && wait_tcp "$port"; then
      log "mysql-test-db: reuse running instance"
      printf "%s\n" "$ENV_FILE"
      return 0
    fi
  fi
  rm -f "$ENV_FILE" "$STATE_FILE"
  if docker_ok; then start_docker; else start_native; fi
}

cmd_stop() {
  [[ -f "$STATE_FILE" ]] || { rm -f "$ENV_FILE"; return 0; }
  # shellcheck disable=SC1091
  . "$STATE_FILE"
  case "${kind:-}" in
    docker)
      docker rm -f "${mysql_cid:-}" >/dev/null 2>&1 || true
      if [[ -n "${redis_cid:-}" ]]; then docker rm -f "$redis_cid" >/dev/null 2>&1 || true; fi
      ;;
    native)
      if [[ -n "${supervisor_pid:-}" ]]; then
        kill "$supervisor_pid" >/dev/null 2>&1 || true
        sleep 2
        kill -9 "$supervisor_pid" >/dev/null 2>&1 || true
      fi
      if [[ -n "${redis_pid:-}" ]]; then kill "$redis_pid" >/dev/null 2>&1 || true; fi
      ;;
  esac
  rm -f "$ENV_FILE" "$STATE_FILE"
  rm -rf "$WORK/data" "$WORK/run"
  log "mysql-test-db: stopped"
}

case "${1:-}" in
  start) cmd_start ;;
  stop) cmd_stop ;;
  id) [[ -f "$STATE_FILE" ]] && cat "$STATE_FILE" || echo "no instance" ;;
  *) echo "usage: $0 {start|stop|id}" >&2; exit 2 ;;
esac
