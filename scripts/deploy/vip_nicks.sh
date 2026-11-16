#!/usr/bin/env bash
set -euo pipefail
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SELECT id, nickname FROM yougeban.user WHERE id IN (3,52,57);
SELECT conversation_id, user_a, user_b FROM yougeban.ugb_conversation WHERE user_a IN (3,52,57) OR user_b IN (3,52,57) LIMIT 20;
"' 2>/dev/null
# try alternate conversation table names
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SHOW TABLES FROM yougeban LIKE \"%conv%\"; SHOW TABLES FROM yougeban LIKE \"%chat%\";"' 2>/dev/null | head
