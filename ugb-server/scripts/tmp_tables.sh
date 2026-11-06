#!/bin/bash
set -euo pipefail
DSN=$(grep '^UGB_MYSQL_DSN=' /opt/200gb-ssd/ugb-server/.env | cut -d= -f2-)
USER=$(printf '%s' "$DSN" | sed -n 's#^\([^:]*\):.*#\1#p')
PASS=$(printf '%s' "$DSN" | sed -n 's#^[^:]*:\([^@]*\)@.*#\1#p')
DB=$(printf '%s' "$DSN" | sed -n 's#.*/\([^?]*\).*#\1#p')
docker exec 1Panel-mysql-hSHU mysql -u"$USER" -p"$PASS" "$DB" -e "SHOW TABLES LIKE '%party%'; SHOW TABLES LIKE '%room%';"
