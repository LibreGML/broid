#!/usr/bin/env bash
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
userpass="${DSN%%@*}"; user="${userpass%%:*}"; pass="${userpass#*:}"
rest="${DSN#*@tcp(}"; dbandopts="${rest#*/}"; db="${dbandopts%%\?*}"
q(){ docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" --default-character-set=utf8mb4 -e "$1"; }
echo 'Users:'; q "SELECT id,nickname,status FROM User ORDER BY id;"
echo 'Open rooms:'; q "SELECT id,ownerUserId,title,status FROM PartyRoom WHERE status='OPEN';"
echo 'Open per owner:'; q "SELECT ownerUserId,COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId;"
echo 'Families:'; q "SELECT id,name,owner_user_id,status,member_count FROM ugb_family;"
echo 'Family members:'; q "SELECT f.id family_id,f.name,cm.userId,u.nickname,u.status FROM ugb_family f LEFT JOIN ConversationMember cm ON cm.conversationId=f.conversation_id LEFT JOIN User u ON u.id=cm.userId ORDER BY f.id,cm.userId;"
echo 'Trends authors:'; q "SELECT t.id,t.user_id,u.nickname,u.status,LEFT(t.content,30) c FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id ORDER BY t.id DESC LIMIT 20;"
echo 'DISABLED count:'; q "SELECT COUNT(*) FROM User WHERE status='DISABLED';"
