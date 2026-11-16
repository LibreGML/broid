#!/usr/bin/env bash
set -euo pipefail
RID=$(docker ps -qf name=1Panel-redis)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
USER_ID="${1:-3}"
KEY="ugb:production:v1:presence:user:$USER_ID"
TTL=$(docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n 1 TTL "$KEY")
EXISTS=$(docker exec "$RID" redis-cli -a "$RPASS" --no-auth-warning -n 1 EXISTS "$KEY")
echo "user=$USER_ID exists=$EXISTS ttl=$TTL image=$(docker exec ugb-api printenv UGB_IMAGE)"
