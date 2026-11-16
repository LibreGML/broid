#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
DESCRIBE yougeban.conversation;
SELECT * FROM yougeban.conversation WHERE owner_user_id=3 OR peer_user_id=3 OR user_id=3 LIMIT 5\G
"' 2>/dev/null | head -n 80
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 -e "
SHOW COLUMNS FROM yougeban.conversation;
SELECT * FROM yougeban.conversation LIMIT 1\G
"' 2>/dev/null | head -n 60
