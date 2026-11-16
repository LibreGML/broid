#!/usr/bin/env bash
set -euo pipefail
echo "== env =="
docker exec ugb-api printenv | grep -iE 'MYSQL|DB_|DSN|SCHEMA|UGB_' | sort
echo "== quota unauth =="
docker exec ugb-api wget -qS -O- http://127.0.0.1:8080/api/ugb/trends/quota 2>&1 | head -n 30 || true
echo
echo "== privacy unauth =="
docker exec ugb-api wget -qS -O- http://127.0.0.1:8080/api/ugb/vip/privacy 2>&1 | head -n 30 || true
echo
echo "== auto-reply unauth =="
docker exec ugb-api wget -qS -O- http://127.0.0.1:8080/api/ugb/vip/auto-reply 2>&1 | head -n 30 || true
echo
echo "== peer-privacy unauth =="
docker exec ugb-api wget -qS -O- 'http://127.0.0.1:8080/api/ugb/vip/peer-privacy?userId=2' 2>&1 | head -n 30 || true
echo
echo "== mysql dbs =="
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SHOW DATABASES;"' 2>/dev/null | head -n 40
echo "== look columns =="
DB=$(docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SHOW DATABASES;"' 2>/dev/null | grep -E 'ugb|yougeban|gemorin' | head -n1 || true)
echo "DB=$DB"
if [[ -n "${DB:-}" ]]; then
  docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" -N -e \"SHOW COLUMNS FROM \\\`$DB\\\`.ugb_vip_privacy LIKE 'block_share'; SHOW TABLES FROM \\\`$DB\\\` LIKE 'ugb_vip_auto_reply';\""
fi
