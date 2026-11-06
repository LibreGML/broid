#!/usr/bin/env bash
# 清理 DISABLED 账号：动态/圈子/语聊房/关联 ugb_ 数据；每人只留一间 OPEN 语聊房；最后物理删 User。
set -euo pipefail
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
userpass="${DSN%%@*}"
user="${userpass%%:*}"
pass="${userpass#*:}"
rest="${DSN#*@tcp(}"
dbandopts="${rest#*/}"
db="${dbandopts%%\?*}"
MYSQL=(docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" --default-character-set=utf8mb4)
q() { "${MYSQL[@]}" -e "$1"; }

echo "== BEFORE =="
q "SELECT status, COUNT(*) c FROM User GROUP BY status;"
q "SELECT COUNT(*) disabled_trends FROM ugb_trend t JOIN User u ON u.id=t.user_id WHERE u.status='DISABLED';"
q "SELECT ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId;"

# 允许语句失败继续（某些 ugb_ 表可能无行/无列），但核心步骤用 set -e 外的显式处理
run_sql() {
  local sql="$1"
  if ! "${MYSQL[@]}" -e "$sql"; then
    echo "WARN skip: $sql" >&2
  fi
}

echo "== 1 trends =="
q "
DROP TEMPORARY TABLE IF EXISTS tmp_ghost;
CREATE TEMPORARY TABLE tmp_ghost (id BIGINT PRIMARY KEY);
INSERT INTO tmp_ghost SELECT id FROM User WHERE status='DISABLED';
SELECT COUNT(*) ghost_users FROM tmp_ghost;

DROP TEMPORARY TABLE IF EXISTS tmp_ghost_trends;
CREATE TEMPORARY TABLE tmp_ghost_trends AS
SELECT t.id FROM ugb_trend t INNER JOIN tmp_ghost g ON g.id=t.user_id;

DELETE c FROM ugb_trend_comment c INNER JOIN tmp_ghost_trends x ON x.id=c.trend_id;
DELETE l FROM ugb_trend_like l INNER JOIN tmp_ghost_trends x ON x.id=l.trend_id;
DELETE t FROM ugb_trend t INNER JOIN tmp_ghost_trends x ON x.id=t.id;
DELETE c FROM ugb_trend_comment c INNER JOIN tmp_ghost g ON g.id=c.user_id;
DELETE l FROM ugb_trend_like l INNER JOIN tmp_ghost g ON g.id=l.user_id;
SELECT ROW_COUNT();
"

echo "== 2 kick from circles (ConversationMember + CircleMember) =="
q "
DROP TEMPORARY TABLE IF EXISTS tmp_ghost;
CREATE TEMPORARY TABLE tmp_ghost (id BIGINT PRIMARY KEY);
INSERT INTO tmp_ghost SELECT id FROM User WHERE status='DISABLED';

DELETE cm FROM ConversationMember cm INNER JOIN tmp_ghost g ON g.id=cm.userId;
DELETE cm FROM CircleMember cm INNER JOIN tmp_ghost g ON g.id=cm.userId;
DELETE r FROM ugb_family_join_request r INNER JOIN tmp_ghost g ON g.id=r.user_id;

-- 幽灵当群主的圈子：有 ACTIVE 成员则移交，否则解散
UPDATE ugb_family f
INNER JOIN tmp_ghost g ON g.id=f.owner_user_id
LEFT JOIN (
  SELECT cm.conversationId AS cid, MIN(cm.userId) AS new_owner
  FROM ConversationMember cm
  INNER JOIN User u ON u.id=cm.userId AND u.status='ACTIVE'
  GROUP BY cm.conversationId
) x ON x.cid=f.conversation_id
SET f.owner_user_id = IFNULL(x.new_owner, f.owner_user_id),
    f.status = IF(x.new_owner IS NULL, 'DISSOLVED', f.status),
    f.updated_at = UTC_TIMESTAMP(3)
WHERE f.status <> 'DISSOLVED';

UPDATE ugb_family f
LEFT JOIN (
  SELECT conversationId, COUNT(*) cnt FROM ConversationMember GROUP BY conversationId
) m ON m.conversationId=f.conversation_id
SET f.member_count = IFNULL(m.cnt, 0), f.updated_at = UTC_TIMESTAMP(3)
WHERE f.status='ACTIVE';
"

echo "== 3 close ghost-owned OPEN rooms + leave ghost party members =="
q "
DROP TEMPORARY TABLE IF EXISTS tmp_ghost;
CREATE TEMPORARY TABLE tmp_ghost (id BIGINT PRIMARY KEY);
INSERT INTO tmp_ghost SELECT id FROM User WHERE status='DISABLED';

DROP TEMPORARY TABLE IF EXISTS tmp_close_rooms;
CREATE TEMPORARY TABLE tmp_close_rooms (id BIGINT PRIMARY KEY);

INSERT INTO tmp_close_rooms
SELECT pr.id FROM PartyRoom pr INNER JOIN tmp_ghost g ON g.id=pr.ownerUserId WHERE pr.status='OPEN';

UPDATE PartyRoom pr INNER JOIN tmp_close_rooms x ON x.id=pr.id
SET pr.status='CLOSED', pr.closedAt=UTC_TIMESTAMP(3), pr.updatedAt=UTC_TIMESTAMP(3), pr.revision=pr.revision+1;

UPDATE PartyMember pm INNER JOIN tmp_close_rooms x ON x.id=pm.roomId
SET pm.status='LEFT', pm.handRaised=0, pm.roomMuted=0, pm.leftAt=UTC_TIMESTAMP(3), pm.updatedAt=UTC_TIMESTAMP(3)
WHERE pm.status='ACTIVE';

UPDATE PartySeat ps INNER JOIN tmp_close_rooms x ON x.id=ps.roomId
SET ps.occupantMemberId=NULL, ps.occupiedAt=NULL, ps.muted=0, ps.updatedAt=UTC_TIMESTAMP(3);

UPDATE PartyMember pm INNER JOIN tmp_ghost g ON g.id=pm.userId
SET pm.status='LEFT', pm.handRaised=0, pm.roomMuted=0, pm.leftAt=UTC_TIMESTAMP(3), pm.updatedAt=UTC_TIMESTAMP(3)
WHERE pm.status='ACTIVE';

DELETE v FROM ugb_room_visit v INNER JOIN tmp_ghost g ON g.id=v.user_id;
DELETE f FROM ugb_room_favorite f INNER JOIN tmp_ghost g ON g.id=f.user_id;
DELETE v FROM ugb_room_visit v INNER JOIN tmp_close_rooms x ON x.id=v.room_id;
"

echo "== 4 one OPEN room per owner (keep newest) =="
q "
DROP TEMPORARY TABLE IF EXISTS tmp_keep;
CREATE TEMPORARY TABLE tmp_keep (id BIGINT PRIMARY KEY);
INSERT INTO tmp_keep
SELECT CAST(SUBSTRING_INDEX(GROUP_CONCAT(id ORDER BY createdAt DESC, id DESC), ',', 1) AS UNSIGNED)
FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId;

DROP TEMPORARY TABLE IF EXISTS tmp_dup_close;
CREATE TEMPORARY TABLE tmp_dup_close (id BIGINT PRIMARY KEY);
INSERT INTO tmp_dup_close
SELECT pr.id FROM PartyRoom pr
LEFT JOIN tmp_keep k ON k.id=pr.id
WHERE pr.status='OPEN' AND k.id IS NULL;

UPDATE PartyRoom pr INNER JOIN tmp_dup_close x ON x.id=pr.id
SET pr.status='CLOSED', pr.closedAt=UTC_TIMESTAMP(3), pr.updatedAt=UTC_TIMESTAMP(3), pr.revision=pr.revision+1;

UPDATE PartyMember pm INNER JOIN tmp_dup_close x ON x.id=pm.roomId
SET pm.status='LEFT', pm.handRaised=0, pm.roomMuted=0, pm.leftAt=UTC_TIMESTAMP(3), pm.updatedAt=UTC_TIMESTAMP(3)
WHERE pm.status='ACTIVE';

UPDATE PartySeat ps INNER JOIN tmp_dup_close x ON x.id=ps.roomId
SET ps.occupantMemberId=NULL, ps.occupiedAt=NULL, ps.muted=0, ps.updatedAt=UTC_TIMESTAMP(3);

DELETE v FROM ugb_room_visit v INNER JOIN tmp_dup_close x ON x.id=v.room_id;
SELECT COUNT(*) still_open FROM PartyRoom WHERE status='OPEN';
SELECT ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId;
"

echo "== 5 purge ugb_ rows for ghost users =="
# 逐表清理，缺表/缺列则跳过
purge_uid() {
  local table="$1" col="$2"
  run_sql "DELETE t FROM \`${table}\` t INNER JOIN User u ON u.id=t.\`${col}\` WHERE u.status='DISABLED';"
}

for pair in \
  "ugb_auth_session:user_id" \
  "ugb_auth_refresh_retry:user_id" \
  "ugb_user_password:user_id" \
  "ugb_user_ext:user_id" \
  "ugb_user_avatar:user_id" \
  "ugb_user_background:user_id" \
  "ugb_user_photo:user_id" \
  "ugb_user_notice:user_id" \
  "ugb_user_item:user_id" \
  "ugb_user_task:user_id" \
  "ugb_user_domain_lock:user_id" \
  "ugb_user_remark:owner_user_id" \
  "ugb_user_remark:peer_user_id" \
  "ugb_wallet:user_id" \
  "ugb_vip_membership:user_id" \
  "ugb_asset_ledger:user_id" \
  "ugb_diamond_ledger:user_id" \
  "ugb_signin_log:user_id" \
  "ugb_social_read_cursor:user_id" \
  "ugb_legal_consent:user_id" \
  "ugb_chat_sticker:user_id" \
  "ugb_conversation_clear:user_id" \
  "ugb_cs_message:user_id" \
  "ugb_message_reaction:user_id" \
  "ugb_fate_daily:user_id" \
  "ugb_fate_match_log:user_id" \
  "ugb_mall_address:user_id" \
  "ugb_mall_order:user_id" \
  "ugb_mall_merchant_apply:user_id" \
  "ugb_mall_platform_payment:user_id" \
  "ugb_recharge_order:user_id" \
  "ugb_gift_record:sender_user_id" \
  "RefreshSession:userId" \
  "UserPreference:userId" \
  "UserProfileRevision:userId" \
  "LegalConsent:userId" \
  "Notification:userId" \
  "FriendRequest:fromUserId" \
  "FriendRequest:toUserId" \
  "MatchAction:userId" \
  "MatchAction:targetUserId" \
  "ExternalAuthIdentity:userId" \
  "PointAccount:userId" \
  "AuditLog:userId"
 do
  purge_uid "${pair%%:*}" "${pair##*:}"
done

# gift receiver nullable
run_sql "UPDATE ugb_gift_record SET receiver_user_id=NULL WHERE receiver_user_id IN (SELECT id FROM User WHERE status='DISABLED');"
run_sql "UPDATE ugb_user_notice SET actor_user_id=NULL WHERE actor_user_id IN (SELECT id FROM User WHERE status='DISABLED');"
run_sql "UPDATE ugb_media SET owner_user_id=0 WHERE owner_user_id IN (SELECT id FROM User WHERE status='DISABLED');"

echo "== 6 delete DISABLED User rows =="
q "DELETE FROM User WHERE status='DISABLED'; SELECT ROW_COUNT() deleted_users;"

echo "== AFTER =="
q "SELECT status, COUNT(*) c FROM User GROUP BY status;"
q "SELECT id, nickname, phone, publicId FROM User ORDER BY id;"
q "SELECT COUNT(*) trends FROM ugb_trend; SELECT COUNT(*) orphan_trends FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id WHERE u.id IS NULL;"
q "SELECT id, ownerUserId, title, status, createdAt FROM PartyRoom WHERE status='OPEN' ORDER BY ownerUserId, id DESC;"
q "SELECT ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId HAVING c<>1;"
q "SELECT f.id, f.name, f.owner_user_id, f.status, f.member_count FROM ugb_family f ORDER BY f.id;"
q "SELECT COUNT(*) ghost_cm FROM ConversationMember cm LEFT JOIN User u ON u.id=cm.userId WHERE u.id IS NULL;"
echo DONE
