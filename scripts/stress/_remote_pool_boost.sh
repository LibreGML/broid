#!/usr/bin/env bash
set -euo pipefail
ENV=/opt/200gb-ssd/ugb-server/.env
touch "$ENV"
set_kv() {
  local k="$1" v="$2"
  if grep -q "^${k}=" "$ENV"; then
    sed -i "s|^${k}=.*|${k}=${v}|" "$ENV"
  else
    echo "${k}=${v}" >>"$ENV"
  fi
}
# 双副本预算：2×16 MySQL + Nest ≪ max_connections；Redis 抬到上限档。
set_kv UGB_MYSQL_MAX_OPEN_CONNS 16
set_kv UGB_MYSQL_MAX_IDLE_CONNS 12
set_kv UGB_REDIS_POOL_SIZE 64
grep -E 'MYSQL_MAX|REDIS_POOL' "$ENV" || true

# 压测窗临时抬 MySQL max_connections（重启后恢复默认，属会话级运维）。
docker exec 1Panel-mysql-hSHU mysql -Nuroot -e "SET GLOBAL max_connections=400; SHOW VARIABLES LIKE 'max_connections';" 2>/dev/null || true

# 主机侧 FD / 半连接队列（当前 shell 与后续压测进程）。
ulimit -n 65535 || true
sysctl -w net.core.somaxconn=65535 >/dev/null 2>&1 || true
sysctl -w net.ipv4.tcp_tw_reuse=1 >/dev/null 2>&1 || true
sysctl -w net.ipv4.ip_local_port_range="1024 65535" >/dev/null 2>&1 || true

cd /opt/200gb-ssd/ugb-server
docker compose up -d --force-recreate --no-deps api api2 lb || docker compose up -d --force-recreate
for i in $(seq 1 40); do
  if curl -fsS --max-time 2 http://127.0.0.1:8080/ready 2>/dev/null | grep -q '"ready"'; then
    echo READY_OK
    break
  fi
  sleep 2
done
echo "ulimit_api=$(docker exec ugb-api sh -c 'ulimit -n')"
echo "ulimit_lb=$(docker exec ugb-server sh -c 'ulimit -n')"
curl -fsS --max-time 3 http://127.0.0.1:8080/metrics 2>/dev/null | head -c 500; echo
docker ps --format '{{.Names}} {{.Status}}' | grep -E 'ugb-api|ugb-server' || true
