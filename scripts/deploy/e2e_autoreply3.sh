#!/usr/bin/env bash
set -euo pipefail

MID=$(docker ps -qf name=1Panel-mysql)
RID=$(docker ps -qf name=1Panel-redis)
MPASS=$(docker exec "$MID" printenv MYSQL_ROOT_PASSWORD)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)

echo "== clear =="
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:presence:user:3' >/dev/null
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:vip:autoreply:3:48' >/dev/null
echo "presence=$({ docker exec "$RID" redis-cli -a "$RPASS" TTL 'ugb:production:v1:presence:user:3'; } 2>/dev/null | tail -1)"

echo "== VipAutoReply =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
  "SELECT userId,enabled,LEFT(IFNULL(text,''),80),scope FROM VipAutoReply WHERE userId=3;"

echo "== conv =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
  "SELECT id,directKey,status FROM Conversation WHERE directKey IN ('3:48','48:3');"

echo "== recent msgs from/to 3/48 =="
CONV=$(docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
  "SELECT id FROM Conversation WHERE directKey IN ('3:48','48:3') LIMIT 1;")
echo "conv=$CONV"
if [[ -n "$CONV" ]]; then
  docker exec "$MID" mysql -N -uroot -p"$MPASS" ugb -e \
    "SELECT id,senderId,LEFT(contentJson,80),deliveryStatus,createdAt FROM MessageRecord WHERE conversationId=$CONV ORDER BY id DESC LIMIT 8;"
fi

echo "== image =="
docker exec ugb-api printenv UGB_IMAGE
