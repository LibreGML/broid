#!/usr/bin/env bash
set -euo pipefail
mysql() {
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" --default-character-set=utf8mb4 -e \"$1\"" 2>/dev/null
}

echo "== friendship 3 <-> 48 =="
mysql "DESCRIBE yougeban.friendship;"
mysql "SELECT * FROM yougeban.friendship WHERE (user_id=3 AND friend_id=48) OR (user_id=48 AND friend_id=3) OR (user_a=3 AND user_b=48) OR (user_a=48 AND user_b=3) LIMIT 20;" 2>/dev/null || true
mysql "SELECT * FROM yougeban.friendship WHERE user_id IN (3,48) OR friend_id IN (3,48) LIMIT 20;" 2>/dev/null || true

echo "== follow mutual =="
mysql "DESCRIBE yougeban.follow;"
mysql "SELECT * FROM yougeban.follow WHERE (follower_id=3 AND followee_id=48) OR (follower_id=48 AND followee_id=3) OR (user_id=3 AND target_id=48) OR (user_id=48 AND target_id=3) LIMIT 20;" 2>/dev/null || true
mysql "SELECT * FROM yougeban.follow WHERE follower_id IN (3,48) OR followee_id IN (3,48) LIMIT 20;" 2>/dev/null || true

echo "== redis cooldown =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$REDIS_PASS" --no-auth-warning KEYS '*autoreply*' 2>/dev/null || \
docker exec 1Panel-redis-EqEZ sh -c 'redis-cli -a "$REDIS_PASSWORD" --no-auth-warning KEYS "*autoreply*"' 2>/dev/null || \
docker exec ugb-api sh -c 'printenv | grep -i redis'
# try from api container via redis-cli if any
docker exec ugb-api sh -c 'command -v redis-cli; printenv UGB_REDIS_PASSWORD UGB_REDIS_ADDR UGB_REDIS_PREFIX 2>/dev/null | head'

echo "== presence keys =="
docker exec 1Panel-redis-EqEZ sh -c 'redis-cli -a "$REDIS_PASSWORD" --no-auth-warning KEYS "*presence*" | head -n 30' 2>/dev/null || true
docker exec 1Panel-redis-EqEZ sh -c 'redis-cli -a "$REDIS_PASSWORD" --no-auth-warning KEYS "*online*" | head -n 30' 2>/dev/null || true

echo "== recent auto-reply / callback logs =="
docker logs ugb-api --since 2h 2>&1 | grep -iE 'auto-reply|autoreply|CallbackAfterSend|afterSend' | tail -n 40
