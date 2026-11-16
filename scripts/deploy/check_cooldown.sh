#!/usr/bin/env bash
set -euo pipefail
RID=$(docker ps -qf name=1Panel-redis)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
RDB=$(docker exec ugb-api printenv UGB_REDIS_DB)
PREFIX=$(docker exec ugb-api printenv UGB_REDIS_KEY_PREFIX || true)
echo "db=$RDB prefix=$PREFIX"
docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" KEYS '*autoreply*'
docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n "$RDB" TTL 'ugb:production:v1:vip:autoreply:3:48'
