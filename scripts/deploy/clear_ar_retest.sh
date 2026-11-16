#!/usr/bin/env bash
set -euo pipefail
RID=$(docker ps -qf name=1Panel-redis)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n 1 DEL \
  'ugb:production:v1:vip:autoreply:3:48' \
  'ugb:production:v1:presence:user:3'
echo "presence TTL=$(docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n 1 TTL 'ugb:production:v1:presence:user:3')"
echo "cooldown TTL=$(docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n 1 TTL 'ugb:production:v1:vip:autoreply:3:48')"
