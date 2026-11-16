#!/usr/bin/env bash
set -euo pipefail

echo "== containers =="
docker ps --format '{{.Names}} {{.Image}} {{.Status}}'

echo "== openresty sites =="
docker exec 1Panel-openresty-DEtX sh -c 'find / -name "*.conf" 2>/dev/null | head -80'
docker exec 1Panel-openresty-DEtX sh -c 'grep -R "ugb-api\|integrations\|proxy_pass\|minip" /etc/nginx /usr/local/openresty 2>/dev/null | head -80'

echo "== callback http path in api logs 24h =="
docker logs ugb-api --since 24h 2>&1 | grep '"path":"/api/integrations/im/callback"' | tail -20 || true
docker logs ugb-api-2 --since 24h 2>&1 | grep '"path":"/api/integrations/im/callback"' | tail -20 || true
docker logs ugb-server --since 24h 2>&1 | grep '"path":"/api/integrations/im/callback"' | tail -20 || true

echo "== any callback mention =="
docker logs ugb-api --since 24h 2>&1 | grep -i callback | tail -30 || true
docker logs ugb-api-2 --since 24h 2>&1 | grep -i callback | tail -30 || true

echo "== chat prepare paths =="
docker logs ugb-api --since 6h 2>&1 | grep '"path":"/api/' | grep -iE 'chat|message|im/' | tail -40 || true
docker logs ugb-api-2 --since 6h 2>&1 | grep '"path":"/api/' | grep -iE 'chat|message|im/' | tail -40 || true

echo "== auto-reply / presence redis =="
RID=$(docker ps -qf name=1Panel-redis)
docker exec "$RID" redis-cli KEYS '*presence:user:3*'
docker exec "$RID" redis-cli KEYS '*autoreply*'
docker exec ugb-api printenv | grep -E 'UGB_IMAGE|CALLBACK|IM_|REDIS|PREFIX' | sort

echo "== force MaybeAutoReply via admin send test prep =="
# presence clear
docker exec "$RID" redis-cli DEL 'ugb:production:v1:presence:user:3' || true
docker exec "$RID" redis-cli DEL 'ugb:production:v1:vip:autoreply:3:48' || true
echo "presence ttl:"; docker exec "$RID" redis-cli TTL 'ugb:production:v1:presence:user:3'
