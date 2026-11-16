#!/usr/bin/env bash
set -euo pipefail

ENVF=/opt/200gb-ssd/ugb-server/.env
if [[ ! -f "$ENVF" ]]; then ENVF=/opt/ugb-server/.env; fi
# load without exporting secrets to stdout
set -a
# shellcheck disable=SC1090
source <(grep -E '^(MYSQL_|REDIS_|UGB_REDIS)' "$ENVF" | sed 's/\r$//' | sed 's/^export //')
set +a

RID=$(docker ps -qf name=1Panel-redis)
MID=$(docker ps -qf name=1Panel-mysql)

RPASS="${REDIS_PASSWORD:-${UGB_REDIS_PASSWORD:-}}"
RCLI=(docker exec "$RID" redis-cli)
if [[ -n "$RPASS" ]]; then
  RCLI=(docker exec "$RID" redis-cli -a "$RPASS")
fi

echo "== clear presence+cooldown =="
"${RCLI[@]}" DEL 'ugb:production:v1:presence:user:3' >/dev/null
"${RCLI[@]}" DEL 'ugb:production:v1:vip:autoreply:3:48' >/dev/null
echo "presence TTL=$("${RCLI[@]}" TTL 'ugb:production:v1:presence:user:3')"
echo "cooldown TTL=$("${RCLI[@]}" TTL 'ugb:production:v1:vip:autoreply:3:48')"

MPASS="${MYSQL_ROOT_PASSWORD:-${MYSQL_PASSWORD:-}}"
MDB="${MYSQL_DATABASE:-ugb}"
echo "== config user3 =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$MDB" -e \
  "SELECT userId,enabled,LEFT(IFNULL(text,''),60),scope FROM VipAutoReply WHERE userId=3;"

echo "== friendship 3-48 =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$MDB" -e \
  "SHOW TABLES LIKE '%riend%';"
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$MDB" -e \
  "SELECT id,directKey FROM Conversation WHERE directKey IN ('3:48','48:3') LIMIT 5;"

echo "== image =="
docker exec ugb-api printenv UGB_IMAGE
echo "== ready =="
curl -fsS http://127.0.0.1:8080/ready || curl -fsS https://minip.jsxzygb.com/ugb-api/ready || true
