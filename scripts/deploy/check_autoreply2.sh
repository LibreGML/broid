#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
SELECT user_id, enabled, text, scope, updated_at FROM yougeban.ugb_vip_auto_reply WHERE user_id=3;
SELECT user_id, block_share FROM yougeban.ugb_vip_privacy WHERE user_id IN (3,52,57);
"' 2>/dev/null
docker logs ugb-api --since 20m 2>&1 | grep auto-reply | tail -n 15
