#!/usr/bin/env bash
set -euo pipefail
mysql() {
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" --default-character-set=utf8mb4 -e \"$1\"" 2>/dev/null
}

echo "== users =="
mysql "SELECT id, nickname FROM yougeban.user WHERE nickname LIKE '%墨林%' OR nickname LIKE '%邓铭%' OR nickname LIKE '%铭杰%';"

echo "== auto_reply config =="
mysql "SELECT * FROM yougeban.ugb_vip_auto_reply WHERE user_id IN (SELECT id FROM yougeban.user WHERE nickname LIKE '%墨林%');"
mysql "SELECT user_id, tier, expire_at FROM yougeban.ugb_vip_membership WHERE user_id IN (SELECT id FROM yougeban.user WHERE nickname LIKE '%墨林%');"

echo "== friendship / follow =="
# discover relation tables
mysql "SHOW TABLES FROM yougeban LIKE '%friend%';"
mysql "SHOW TABLES FROM yougeban LIKE '%follow%';"
mysql "SHOW TABLES FROM yougeban LIKE '%relation%';"
