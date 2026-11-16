#!/usr/bin/env bash
set -euo pipefail
mysql() {
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" --default-character-set=utf8mb4 -N -e \"$1\"" 2>/dev/null
}

echo "== mutual follow 3/48 =="
mysql "SELECT followerId, followingId FROM yougeban.Follow WHERE (followerId=3 AND followingId=48) OR (followerId=48 AND followingId=3);"
mysql "SELECT userAId, userBId, status FROM yougeban.friendship WHERE (userAId=3 AND userBId=48) OR (userAId=48 AND userBId=3);"

echo "== redis via ugb-api env =="
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
RADDR=$(docker exec ugb-api printenv UGB_REDIS_ADDR)
RPREFIX=$(docker exec ugb-api printenv UGB_REDIS_PREFIX || true)
echo "addr=$RADDR prefix=$RPREFIX"
# redis is hostname inside compose network; use 1Panel redis with password from ugb-api
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning KEYS '*autoreply*' || true
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning KEYS '*presence*3*' || true
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning KEYS '*presence*' | head -n 40 || true
# try common key patterns
docker exec ugb-api printenv | grep -iE 'REDIS|PREFIX|PRESENCE' | sort

echo "== presence key for user 3 =="
# discover key format from code/binary
docker exec ugb-api sh -c 'strings /usr/local/bin/ugb-server | grep -E "presence|online" | head -n 30'

echo "== logs =="
docker logs ugb-api --since 3h 2>&1 | grep -iE 'auto-reply|autoreply' | tail -n 50 || true
docker logs ugb-api-2 --since 3h 2>&1 | grep -iE 'auto-reply|autoreply' | tail -n 30 || true
