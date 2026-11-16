#!/usr/bin/env bash
set -euo pipefail
Q="$1"
docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" -e \"
SELECT id, nickname, display_id FROM yougeban.ugb_user WHERE display_id LIKE '%${Q}%' OR nickname LIKE '%${Q}%' LIMIT 10;
SELECT id, nickname FROM yougeban.users WHERE id=3 OR nickname LIKE '%墨%' LIMIT 10;
\"" 2>/dev/null || docker exec 1Panel-mysql-DAti sh -c "mysql -uroot -p\"\$MYSQL_ROOT_PASSWORD\" -e \"SHOW TABLES FROM yougeban LIKE '%user%';\"" 2>/dev/null
