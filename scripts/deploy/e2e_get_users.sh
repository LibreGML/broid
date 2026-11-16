#!/usr/bin/env bash
set -euo pipefail
MID=$(docker ps -qf name=1Panel-mysql)
MPASS=$(docker exec "$MID" printenv MYSQL_ROOT_PASSWORD)
DB=yougeban
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SHOW TABLES LIKE '%ser%';"
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SELECT id,nickname,phone FROM User WHERE id IN (3,48)\G" 2>/dev/null || \
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "SELECT id,nickname,mobile FROM ugb_user WHERE id IN (3,48)\G" 2>/dev/null || \
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e "DESC User;" 2>/dev/null | head -30
