#!/usr/bin/env bash
set -euo pipefail
# Keep VIP expired; ensure >20 NORMAL trends for cleanup dialog.
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
INSERT INTO yougeban.ugb_trend (user_id, content, media_json, city, likes_count, comments_count, status, created_at, updated_at)
VALUES (3, \"[quota_test_fill]EXTRA\", NULL, \"徐州\", 0, 0, \"NORMAL\", UTC_TIMESTAMP(3), UTC_TIMESTAMP(3));
UPDATE yougeban.ugb_vip_membership SET expire_at=\"2020-01-01 00:00:00.000\", tier=\"BLUE\" WHERE user_id=3;
SELECT COUNT(*) AS normal_cnt FROM yougeban.ugb_trend WHERE user_id=3 AND status=\"NORMAL\";
"' 2>/dev/null
