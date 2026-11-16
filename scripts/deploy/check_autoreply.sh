#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SELECT user_id, enabled, text, scope FROM yougeban.ugb_vip_auto_reply ORDER BY updated_at DESC LIMIT 10;
SELECT user_id, block_share FROM yougeban.ugb_vip_privacy WHERE block_share=1 ORDER BY user_id;
"' 2>/dev/null
