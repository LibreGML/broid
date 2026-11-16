#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
SELECT id, HEX(nickname), nickname FROM yougeban.user WHERE id IN (3,52,57);
SHOW TABLES FROM yougeban LIKE \"%message%\";
SHOW TABLES FROM yougeban LIKE \"%conv%\";
"' 2>/dev/null
