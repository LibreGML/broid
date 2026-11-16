#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SHOW TABLES FROM yougeban LIKE \"%user%\";
"' 2>/dev/null
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SELECT TABLE_NAME, COLUMN_NAME FROM information_schema.COLUMNS
 WHERE TABLE_SCHEMA=\"yougeban\" AND COLUMN_NAME IN (\"nickname\",\"display_id\",\"ugb_id\") LIMIT 40;
"' 2>/dev/null
