#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
SELECT * FROM yougeban.ugb_vip_privacy WHERE user_id IN (52,57,3)\G
SELECT user_id, tier, expire_at IS NULL AS permanent, expire_at FROM yougeban.ugb_vip_membership WHERE user_id IN (52,57,3)\G
"' 2>/dev/null
