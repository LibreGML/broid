#!/usr/bin/env bash
set -euo pipefail
ENV=/opt/ugb-server/.env
touch "$ENV"
set_kv() {
  local k="$1" v="$2"
  if grep -q "^${k}=" "$ENV"; then
    sed -i "s|^${k}=.*|${k}=${v}|" "$ENV"
  else
    echo "${k}=${v}" >>"$ENV"
  fi
}
set_kv UGB_MYSQL_MAX_OPEN_CONNS 12
set_kv UGB_MYSQL_MAX_IDLE_CONNS 8
set_kv UGB_REDIS_POOL_SIZE 32
grep -E 'MYSQL_MAX|REDIS_POOL' "$ENV" || true
# Best-effort MySQL max_connections peek (do not fail deploy if CLI quirks).
docker exec 1Panel-mysql-hSHU mysql -Nuroot -e "SHOW VARIABLES LIKE 'max_connections';" 2>/dev/null || true
cd /opt/ugb-server
docker compose up -d --force-recreate --no-deps api api2 || docker compose up -d --force-recreate api api2
for i in $(seq 1 40); do
  if curl -fsS --max-time 2 http://127.0.0.1:8080/ready 2>/dev/null | grep -q '"ready"'; then
    echo READY_OK
    break
  fi
  sleep 2
done
curl -fsS --max-time 3 http://127.0.0.1:8080/metrics 2>/dev/null | head -c 500; echo
docker ps --format '{{.Names}} {{.Status}}' | grep -E 'ugb-api|ugb-lb|ugb-server' || true
