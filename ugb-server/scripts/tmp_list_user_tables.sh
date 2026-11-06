#!/usr/bin/env bash
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
userpass="${DSN%%@*}"; user="${userpass%%:*}"; pass="${userpass#*:}"
rest="${DSN#*@tcp(}"; dbandopts="${rest#*/}"; db="${dbandopts%%\?*}"
docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" -N -e "
SELECT TABLE_NAME, COLUMN_NAME
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND COLUMN_NAME REGEXP 'user_id|userId|owner_user_id|ownerUserId|target_user|sender|host_user|guest_user|black_user|white_user|actor_user'
ORDER BY TABLE_NAME, COLUMN_NAME;
"
