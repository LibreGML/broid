#!/usr/bin/env bash
set -euo pipefail
echo "boost_sql_count=$(docker exec ugb-api sh -c 'strings /usr/local/bin/ugb-server | grep -F "TIMESTAMPADD(MINUTE, 45" | wc -l')"
docker logs ugb-api --since 15m 2>&1 | grep -E 'trends/quota|peer-privacy' | tail -n 10 || true
