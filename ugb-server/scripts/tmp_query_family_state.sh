#!/usr/bin/env bash
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
userpass="${DSN%%@*}"
user="${userpass%%:*}"
pass="${userpass#*:}"
rest="${DSN#*@tcp(}"
dbandopts="${rest#*/}"
db="${dbandopts%%\?*}"
docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" -e "
SELECT version, dirty FROM ugb_schema_migrations;
SELECT COUNT(*) AS ugb_family_tables FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='ugb_family';
SELECT COUNT(*) AS family_convs FROM Conversation WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%';
"
