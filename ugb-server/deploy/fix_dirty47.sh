#!/usr/bin/env bash
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
if [ -z "$DSN" ]; then
  echo "UGB_MYSQL_DSN missing" >&2
  exit 1
fi
userpass="${DSN%%@*}"
user="${userpass%%:*}"
pass="${userpass#*:}"
rest="${DSN#*@tcp(}"
dbandopts="${rest#*/}"
db="${dbandopts%%\?*}"
docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" -e "UPDATE ugb_schema_migrations SET version=46, dirty=0 WHERE version=47 AND dirty=1; SELECT version, dirty FROM ugb_schema_migrations;"
