#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
DELETE FROM yougeban.ugb_trend WHERE user_id=3 AND content LIKE \"[quota_test_fill]%\";
UPDATE yougeban.ugb_vip_membership SET expire_at=NULL, tier=\"PURPLE\" WHERE user_id=3;
SELECT COUNT(*) AS normal_cnt FROM yougeban.ugb_trend WHERE user_id=3 AND status=\"NORMAL\";
SELECT user_id, tier, expire_at FROM yougeban.ugb_vip_membership WHERE user_id=3;
"' 2>/dev/null
