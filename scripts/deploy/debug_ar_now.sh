#!/usr/bin/env bash
set -euo pipefail
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
echo "== presence 3 =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 GET ugb:production:v1:presence:user:3 || true
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 TTL ugb:production:v1:presence:user:3 || true
echo "== cooldown =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 KEYS '*autoreply*'
echo "== config =="
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SELECT user_id,enabled,text,scope FROM yougeban.ugb_vip_auto_reply WHERE user_id=3;"' 2>/dev/null
echo "== logs auto-reply =="
docker logs ugb-api --since 2h 2>&1 | grep -iE 'auto-reply' | tail -n 50
echo "== logs after-send reject =="
docker logs ugb-api --since 2h 2>&1 | grep -iE 'after-send|callback after' | tail -n 30
echo "== image =="
docker exec ugb-api printenv UGB_IMAGE
