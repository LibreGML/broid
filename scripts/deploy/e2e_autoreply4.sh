#!/usr/bin/env bash
set -euo pipefail

MID=$(docker ps -qf name=1Panel-mysql)
RID=$(docker ps -qf name=1Panel-redis)
MPASS=$(docker exec "$MID" printenv MYSQL_ROOT_PASSWORD)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
DSN=$(docker exec ugb-api printenv UGB_MYSQL_DSN)
DB=$(DSN="$DSN" python3 -c 'import os,re; d=os.environ["DSN"]; m=re.search(r"/([^/?]+)(?:\?|$)", d.split("@")[-1]); print(m.group(1) if m else "")')

echo "db=$DB"
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:presence:user:3' >/dev/null
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:vip:autoreply:3:48' >/dev/null

echo "== tables =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SHOW TABLES LIKE '%uto%';"
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SHOW TABLES LIKE '%vip%';"

echo "== VipAutoReply / ugb_vip_auto_reply =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SELECT * FROM ugb_vip_auto_reply WHERE user_id=3\G" 2>/dev/null || \
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SELECT * FROM VipAutoReply WHERE userId=3\G" 2>/dev/null || \
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SHOW TABLES;" | head -40

echo "== conv =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e \
  "SELECT id,directKey,status FROM Conversation WHERE directKey IN ('3:48','48:3');" 2>/dev/null || \
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e \
  "SELECT id,direct_key,status FROM conversation WHERE direct_key IN ('3:48','48:3');" 2>/dev/null || true
