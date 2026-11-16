#!/usr/bin/env bash
set -euo pipefail
mysql() {
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" -N -e \"$1\"" 2>/dev/null
}
echo "== tables =="
mysql "SHOW COLUMNS FROM yougeban.ugb_vip_privacy LIKE 'block_share';"
mysql "SHOW TABLES FROM yougeban LIKE 'ugb_vip_auto_reply';"
echo "== sample privacy =="
mysql "SELECT user_id, hide_online, hide_popularity, allow_view_fans, block_share FROM yougeban.ugb_vip_privacy ORDER BY updated_at DESC LIMIT 8;" || \
mysql "SELECT user_id, block_share FROM yougeban.ugb_vip_privacy ORDER BY user_id DESC LIMIT 8;"
echo "== auto_reply =="
mysql "SELECT user_id, enabled, LEFT(text,40), scope FROM yougeban.ugb_vip_auto_reply ORDER BY updated_at DESC LIMIT 8;" || true
echo "== active vip =="
mysql "SELECT user_id, tier, expire_at FROM yougeban.ugb_vip_membership WHERE expire_at IS NULL OR expire_at > UTC_TIMESTAMP(3) ORDER BY user_id DESC LIMIT 8;"
echo "== trend counts top =="
mysql "SELECT user_id, COUNT(*) c FROM yougeban.ugb_trend WHERE status='NORMAL' GROUP BY user_id ORDER BY c DESC LIMIT 8;" || \
mysql "SELECT user_id, COUNT(*) c FROM yougeban.trends WHERE status='NORMAL' GROUP BY user_id ORDER BY c DESC LIMIT 8;" || true
