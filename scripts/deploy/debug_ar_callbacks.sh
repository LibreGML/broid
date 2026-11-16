#!/usr/bin/env bash
set -euo pipefail
echo "== image =="
docker exec ugb-api printenv UGB_IMAGE
echo "== callback hits last 6h =="
docker logs ugb-api --since 6h 2>&1 | grep -iE 'im callback|/api/integrations/im/callback|after-send|auto-reply|business_validation' | tail -n 80
echo "== api-2 =="
docker logs ugb-api-2 --since 6h 2>&1 | grep -iE 'im callback|/api/integrations/im/callback|after-send|auto-reply|business_validation' | tail -n 40
echo "== http path callback =="
docker logs ugb-api --since 6h 2>&1 | grep 'integrations/im' | tail -n 40
docker logs ugb-api-2 --since 6h 2>&1 | grep 'integrations/im' | tail -n 40
echo "== recent http from 48 or chat =="
docker logs ugb-api --since 1h 2>&1 | grep -E 'path":"/api/' | grep -iE 'chat|im/|message|outbound' | tail -n 30
