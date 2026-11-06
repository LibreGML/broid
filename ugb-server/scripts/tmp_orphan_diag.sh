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

echo '=== User status ==='
q "SELECT status, COUNT(*) c FROM User GROUP BY status;"
echo '=== orphan trends (no User row) ==='
q "SELECT COUNT(*) orphan_trends FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id WHERE u.id IS NULL;"
echo '=== orphan trend authors ==='
q "SELECT t.user_id, COUNT(*) c FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id WHERE u.id IS NULL GROUP BY t.user_id ORDER BY c DESC LIMIT 30;"
echo '=== non-ACTIVE users with trends ==='
q "SELECT u.status, COUNT(DISTINCT t.id) trends, COUNT(DISTINCT u.id) users FROM ugb_trend t JOIN User u ON u.id=t.user_id WHERE u.status<>'ACTIVE' GROUP BY u.status;"
echo '=== OPEN rooms per owner >1 ==='
q "SELECT ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId HAVING c>1 ORDER BY c DESC LIMIT 40;"
echo '=== OPEN rooms total ==='
q "SELECT COUNT(*) open_rooms FROM PartyRoom WHERE status='OPEN';"
echo '=== orphan FAMILY ConversationMember ==='
q "SELECT COUNT(*) orphan_family_members FROM ConversationMember cm JOIN Conversation c ON c.id=cm.conversationId LEFT JOIN User u ON u.id=cm.userId WHERE c.type='FAMILY' AND u.id IS NULL;"
echo '=== FAMILY members of non-ACTIVE users ==='
q "SELECT u.status, COUNT(*) c FROM ConversationMember cm JOIN Conversation c ON c.id=cm.conversationId JOIN User u ON u.id=cm.userId WHERE c.type='FAMILY' AND u.status<>'ACTIVE' GROUP BY u.status;"
echo '=== orphan family join requests ==='
q "SELECT COUNT(*) FROM ugb_family_join_request r LEFT JOIN User u ON u.id=r.user_id WHERE u.id IS NULL;"
echo '=== families owned by missing/non-ACTIVE ==='
q "SELECT 'missing' kind, COUNT(*) c FROM ugb_family f LEFT JOIN User u ON u.id=f.owner_user_id WHERE u.id IS NULL AND f.status<>'DISSOLVED'
UNION ALL
SELECT CONCAT('owner_',u.status), COUNT(*) FROM ugb_family f JOIN User u ON u.id=f.owner_user_id WHERE u.status<>'ACTIVE' AND f.status<>'DISSOLVED' GROUP BY u.status;"
echo '=== PartyMember ACTIVE of missing users ==='
q "SELECT COUNT(*) FROM PartyMember pm LEFT JOIN User u ON u.id=pm.userId WHERE pm.status='ACTIVE' AND u.id IS NULL;"
echo '=== sample missing user ids from trends/members ==='
q "SELECT DISTINCT x.uid FROM (
  SELECT t.user_id uid FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id WHERE u.id IS NULL
  UNION
  SELECT cm.userId FROM ConversationMember cm LEFT JOIN User u ON u.id=cm.userId WHERE u.id IS NULL
  UNION
  SELECT pm.userId FROM PartyMember pm LEFT JOIN User u ON u.id=pm.userId WHERE u.id IS NULL
) x LIMIT 50;"
