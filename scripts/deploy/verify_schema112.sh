#!/usr/bin/env bash
set -euo pipefail
echo "== containers =="
docker ps --format '{{.Names}} {{.Status}}' | grep -E 'ugb|mysql|redis' || true
echo "== schema block_share / auto_reply =="
docker exec 1Panel-mysql-DAti mysql -uroot -e "SHOW COLUMNS FROM ugb.ugb_vip_privacy LIKE 'block_share'; SHOW TABLES FROM ugb LIKE 'ugb_vip_auto_reply';" 2>/dev/null \
  || docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "SHOW COLUMNS FROM ugb.ugb_vip_privacy LIKE '\''block_share'\''; SHOW TABLES FROM ugb LIKE '\''ugb_vip_auto_reply'\'';"'
echo "== api routes unauth =="
for path in /api/ugb/trends/quota /api/ugb/vip/auto-reply '/api/ugb/vip/peer-privacy?userId=2' /api/ugb/vip/privacy; do
  echo "-- $path"
  docker exec ugb-api wget -qS -O- "http://127.0.0.1:8080$path" 2>&1 | head -n 20 || true
  echo
done
