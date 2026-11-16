#!/usr/bin/env bash
set -euo pipefail
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
RDB=$(docker exec ugb-api printenv UGB_REDIS_DB)
PREFIX=$(docker exec ugb-api printenv UGB_REDIS_PREFIX || echo '')
echo "redis_db=$RDB prefix='$PREFIX'"

echo "== keys db$RDB =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*autoreply*'
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*presence:user:3*'
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" GET 'ugb:local:v1:presence:user:3' || true
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" GET 'presence:user:3' || true
# list presence keys
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*presence:user:*' | head -n 50

echo "== cooldown 3->48 =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*autoreply:3:48*'
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*autoreply*'

echo "== privacy hide_online =="
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SELECT user_id, hide_online, block_share FROM yougeban.ugb_vip_privacy WHERE user_id=3;"' 2>/dev/null

echo "== follow rows any direction =="
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SELECT * FROM yougeban.follow WHERE followerId IN (3,48) OR followingId IN (3,48);
SELECT * FROM yougeban.friendship WHERE userAId IN (3,48) OR userBId IN (3,48);
"' 2>/dev/null

echo "== recent im callback =="
docker logs ugb-api --since 6h 2>&1 | grep -iE 'Callback|afterSend|invalid delivery|envelope|SendC2C|auto-reply send|friend check|cooldown' | tail -n 60
docker logs ugb-api-2 --since 6h 2>&1 | grep -iE 'Callback|afterSend|invalid delivery|envelope|SendC2C|auto-reply send|friend check|cooldown' | tail -n 40
