#!/usr/bin/env bash
set -euo pipefail
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
echo "== before =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 GET ugb:production:v1:presence:user:3 || true
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 DEL ugb:production:v1:presence:user:3
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 DEL ugb:production:v1:vip:autoreply:3:48
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 DEL 'ugb:local:v1:vip:autoreply:3:48'
echo "== after presence =="
docker exec 1Panel-redis-EqEZ redis-cli -a "$RPASS" --no-auth-warning -n 1 GET ugb:production:v1:presence:user:3 || true
echo "== auto_reply row =="
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SELECT user_id, enabled, text, scope FROM yougeban.ugb_vip_auto_reply WHERE user_id=3;"' 2>/dev/null
