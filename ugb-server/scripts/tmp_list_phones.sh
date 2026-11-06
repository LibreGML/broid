#!/usr/bin/env bash
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
userpass="${DSN%%@*}"; user="${userpass%%:*}"; pass="${userpass#*:}"
rest="${DSN#*@tcp(}"; dbandopts="${rest#*/}"; db="${dbandopts%%\?*}"
docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" --default-character-set=utf8mb4 -e "
SELECT id, nickname, phone, publicId, status
FROM User
WHERE status='ACTIVE'
ORDER BY id;
"
