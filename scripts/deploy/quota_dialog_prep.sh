#!/usr/bin/env bash
set -euo pipefail
# Prep free-tier quota dialog test for user 3: expire VIP temporarily + ensure 20 NORMAL trends.
# Restore script: quota_dialog_restore.sh
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
SHOW COLUMNS FROM yougeban.ugb_trend;
SELECT COUNT(*) AS cnt FROM yougeban.ugb_trend WHERE user_id=3 AND status=\"NORMAL\";
SELECT user_id, tier, expire_at FROM yougeban.ugb_vip_membership WHERE user_id=3;
"' 2>/dev/null
