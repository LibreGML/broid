#!/usr/bin/env bash
set -euo pipefail
mysql() {
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" --default-character-set=utf8mb4 -N -e \"$1\"" 2>/dev/null
}
echo "== schema =="
mysql "SHOW COLUMNS FROM yougeban.ugb_vip_privacy LIKE 'block_share';"
mysql "SHOW TABLES FROM yougeban LIKE 'ugb_vip_auto_reply';"
echo "== ensure VIP peers block_share=1 =="
mysql "INSERT INTO yougeban.ugb_vip_privacy (user_id, hide_online, hide_popularity, allow_view_fans, block_share)
SELECT user_id, 0, 0, 0, 1 FROM yougeban.ugb_vip_membership
 WHERE (expire_at IS NULL OR expire_at > UTC_TIMESTAMP(3)) AND user_id IN (52,57)
ON DUPLICATE KEY UPDATE block_share=1;"
mysql "SELECT user_id, block_share FROM yougeban.ugb_vip_privacy WHERE user_id IN (3,52,57);"
echo "== auto_reply rows =="
mysql "SELECT user_id, enabled, text, scope FROM yougeban.ugb_vip_auto_reply ORDER BY updated_at DESC LIMIT 5;"
echo "== boost SQL presence in binary =="
docker exec ugb-api sh -c 'strings /usr/local/bin/ugb-server | grep -F "TIMESTAMPADD(MINUTE, 45" | head -n 2 || true'
echo "== recent API =="
docker logs ugb-api --since 30m 2>&1 | grep -E 'trends/quota|peer-privacy|auto-reply|vip/privacy' | tail -n 20 || true
