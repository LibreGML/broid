#!/usr/bin/env bash
set -euo pipefail

RID=$(docker ps -qf name=1Panel-redis)
MID=$(docker ps -qf name=1Panel-mysql)

echo "== clear presence+cooldown =="
docker exec "$RID" redis-cli DEL 'ugb:production:v1:presence:user:3'
docker exec "$RID" redis-cli DEL 'ugb:production:v1:vip:autoreply:3:48'
echo "presence TTL=$(docker exec "$RID" redis-cli TTL 'ugb:production:v1:presence:user:3')"

echo "== config =="
docker exec "$MID" mysql -N -uroot -p"$MYSQL_ROOT_PASSWORD" ugb -e \
  "SELECT userId,enabled,LEFT(text,40),scope FROM VipAutoReply WHERE userId=3;" 2>/dev/null \
  || docker exec "$MID" mysql -N -uroot -pugb ugb -e \
  "SELECT userId,enabled,LEFT(text,40),scope FROM VipAutoReply WHERE userId=3;" 2>/dev/null \
  || true

# try common password from compose env
ENVF=/opt/200gb-ssd/ugb-server/.env
if [[ -f "$ENVF" ]]; then
  # shellcheck disable=SC1090
  set -a; source <(grep -E '^(MYSQL_|UGB_)' "$ENVF" | sed 's/\r$//'); set +a
fi
MPASS="${MYSQL_ROOT_PASSWORD:-${MYSQL_PASSWORD:-}}"
echo "== friends? =="
if [[ -n "$MPASS" ]]; then
  docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
    "SELECT COUNT(*) FROM Friendship WHERE (userId=3 AND friendId=48) OR (userId=48 AND friendId=3);" 2>/dev/null || true
  docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
    "SELECT id,directKey FROM Conversation WHERE directKey IN ('3:48','48:3') LIMIT 5;" 2>/dev/null || true
fi

echo "== image =="
docker exec ugb-api printenv UGB_IMAGE
