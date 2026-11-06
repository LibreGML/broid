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
q() { docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" --default-character-set=utf8mb4 -e "$1"; }

echo '=== ACTIVE users ==='
q "SELECT id, nickname, phone, publicId, status FROM User WHERE status='ACTIVE' ORDER BY id;"
echo '=== DISABLED users ==='
q "SELECT id, nickname, phone, publicId, status FROM User WHERE status='DISABLED' ORDER BY id;"
echo '=== OPEN rooms ==='
q "SELECT id, ownerUserId, title, status, createdAt FROM PartyRoom WHERE status='OPEN' ORDER BY ownerUserId, createdAt DESC, id DESC;"
echo '=== DISABLED trends ==='
q "SELECT t.id, t.user_id, LEFT(t.content,40) content FROM ugb_trend t JOIN User u ON u.id=t.user_id WHERE u.status='DISABLED';"
echo '=== DISABLED in FAMILY ==='
q "SELECT cm.conversationId, cm.userId, cm.role, u.nickname FROM ConversationMember cm JOIN Conversation c ON c.id=cm.conversationId JOIN User u ON u.id=cm.userId WHERE c.type='FAMILY' AND u.status='DISABLED';"
echo '=== families owned by DISABLED ==='
q "SELECT f.id, f.name, f.owner_user_id, f.conversation_id, f.status FROM ugb_family f JOIN User u ON u.id=f.owner_user_id WHERE u.status='DISABLED';"
