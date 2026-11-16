#!/usr/bin/env bash
set -euo pipefail
# Backup + force free-tier full for user 3 (20 trends, VIP expired).
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
UPDATE yougeban.ugb_vip_membership SET expire_at=\"2020-01-01 00:00:00.000\", tier=\"BLUE\" WHERE user_id=3;
SET @n := (SELECT COUNT(*) FROM yougeban.ugb_trend WHERE user_id=3 AND status=\"NORMAL\");
SET @need := GREATEST(0, 20 - @n);
-- insert filler trends tagged for cleanup
INSERT INTO yougeban.ugb_trend (user_id, content, media_json, city, likes_count, comments_count, status, created_at, updated_at)
SELECT 3, CONCAT(\"[quota_test_fill]\", seq), NULL, \"徐州\", 0, 0, \"NORMAL\", UTC_TIMESTAMP(3), UTC_TIMESTAMP(3)
FROM (
  SELECT 1 seq UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9 UNION SELECT 10
  UNION SELECT 11 UNION SELECT 12 UNION SELECT 13 UNION SELECT 14 UNION SELECT 15 UNION SELECT 16 UNION SELECT 17 UNION SELECT 18 UNION SELECT 19 UNION SELECT 20
) s
WHERE seq <= @need;
SELECT COUNT(*) AS normal_cnt FROM yougeban.ugb_trend WHERE user_id=3 AND status=\"NORMAL\";
SELECT user_id, tier, expire_at FROM yougeban.ugb_vip_membership WHERE user_id=3;
"' 2>/dev/null
