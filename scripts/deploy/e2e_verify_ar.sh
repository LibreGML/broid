#!/usr/bin/env bash
set -euo pipefail
MID=$(docker ps -qf name=1Panel-mysql)
RID=$(docker ps -qf name=1Panel-redis)
MPASS=$(docker exec "$MID" printenv MYSQL_ROOT_PASSWORD)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
DB=yougeban

echo "== msg 875 content =="
docker exec "$MID" mysql -uroot -p"$MPASS" "$DB" --default-character-set=utf8mb4 -e \
  "SELECT id,senderId,contentJson,deliveryStatus FROM MessageRecord WHERE id=875\G"

echo "== redis autoreply keys =="
docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning KEYS '*autoreply*'

echo "== prefix from api =="
docker exec ugb-api printenv | grep -iE 'REDIS_PREFIX|KEY_PREFIX|UGB_ENV|ENVIRONMENT' || true
