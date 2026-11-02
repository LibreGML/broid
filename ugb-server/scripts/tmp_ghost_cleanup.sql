-- Ghost cleanup: DISABLED users disappear; one OPEN party room per host.
SET NAMES utf8mb4;

SELECT 'BEFORE_USER' AS step, status, COUNT(*) c FROM User GROUP BY status;
SELECT 'BEFORE_OPEN' AS step, ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId;
SELECT 'BEFORE_TRENDS_DISABLED' AS step, COUNT(*) c FROM ugb_trend t JOIN User u ON u.id=t.user_id WHERE u.status='DISABLED';

START TRANSACTION;

DROP TEMPORARY TABLE IF EXISTS tmp_ghost;
CREATE TEMPORARY TABLE tmp_ghost (id BIGINT PRIMARY KEY);
INSERT INTO tmp_ghost SELECT id FROM User WHERE status='DISABLED';
SELECT 'GHOST_COUNT' AS step, COUNT(*) c FROM tmp_ghost;

-- ========== 1) 动态 ==========
DROP TEMPORARY TABLE IF EXISTS tmp_ghost_trends;
CREATE TEMPORARY TABLE tmp_ghost_trends (id BIGINT PRIMARY KEY);
INSERT INTO tmp_ghost_trends SELECT t.id FROM ugb_trend t INNER JOIN tmp_ghost g ON g.id=t.user_id;

DELETE c FROM ugb_trend_comment c INNER JOIN tmp_ghost_trends x ON x.id=c.trend_id;
DELETE l FROM ugb_trend_like l INNER JOIN tmp_ghost_trends x ON x.id=l.trend_id;
DELETE t FROM ugb_trend t INNER JOIN tmp_ghost_trends x ON x.id=t.id;
DELETE c FROM ugb_trend_comment c INNER JOIN tmp_ghost g ON g.id=c.user_id;
DELETE l FROM ugb_trend_like l INNER JOIN tmp_ghost g ON g.id=l.user_id;

-- Nest Post 系（若有幽灵发帖）
DELETE pl FROM PostLike pl INNER JOIN tmp_ghost g ON g.id=pl.userId;
DELETE pf FROM PostFavorite pf INNER JOIN tmp_ghost g ON g.id=pf.userId;
DELETE pc FROM PostComment pc INNER JOIN tmp_ghost g ON g.id=pc.userId;
DELETE p FROM Post p INNER JOIN tmp_ghost g ON g.id=p.userId;

-- ========== 2) 圈子踢出 + 幽灵群主处理 ==========
DELETE cm FROM ConversationMember cm INNER JOIN tmp_ghost g ON g.id=cm.userId;
DELETE cm FROM CircleMember cm INNER JOIN tmp_ghost g ON g.id=cm.userId;
DELETE r FROM ugb_family_join_request r INNER JOIN tmp_ghost g ON g.id=r.user_id;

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

-- Nest Circle 成员已踢；群主行保留不影响 UGB 圈子（ugb_family）

-- ========== 3) 语聊房：关幽灵名下 OPEN + 幽灵离房 ==========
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

-- ========== 4) 每人只留一间 OPEN ==========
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

-- ========== 5) ugb_ 关联 ==========
DELETE t FROM ugb_auth_session t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_auth_refresh_retry t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_password t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_ext t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_avatar t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_background t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_photo t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_notice t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_item t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_task t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_domain_lock t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_user_remark t INNER JOIN tmp_ghost g ON g.id=t.owner_user_id;
DELETE t FROM ugb_user_remark t INNER JOIN tmp_ghost g ON g.id=t.peer_user_id;
DELETE t FROM ugb_wallet t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_vip_membership t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_asset_ledger t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_diamond_ledger t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_signin_log t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_social_read_cursor t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_legal_consent t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_chat_sticker t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_conversation_clear t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_cs_message t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_message_reaction t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_fate_daily t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_fate_match_log t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_mall_address t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_mall_merchant_apply t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_recharge_order t INNER JOIN tmp_ghost g ON g.id=t.user_id;
DELETE t FROM ugb_gift_record t INNER JOIN tmp_ghost g ON g.id=t.sender_user_id;
UPDATE ugb_gift_record t INNER JOIN tmp_ghost g ON g.id=t.receiver_user_id SET t.receiver_user_id=NULL;
UPDATE ugb_user_notice t INNER JOIN tmp_ghost g ON g.id=t.actor_user_id SET t.actor_user_id=NULL;
UPDATE ugb_media t INNER JOIN tmp_ghost g ON g.id=t.owner_user_id SET t.owner_user_id=0;

-- ========== 6) Nest 社交/会话附属（尽量清干净，再关 FK 删 User） ==========
DELETE t FROM Follow t INNER JOIN tmp_ghost g ON g.id=t.followerId;
DELETE t FROM Follow t INNER JOIN tmp_ghost g ON g.id=t.followingId;
DELETE t FROM BlockRelation t INNER JOIN tmp_ghost g ON g.id=t.blockerId;
DELETE t FROM BlockRelation t INNER JOIN tmp_ghost g ON g.id=t.blockedId;
DELETE t FROM Friendship t INNER JOIN tmp_ghost g ON g.id=t.userAId;
DELETE t FROM Friendship t INNER JOIN tmp_ghost g ON g.id=t.userBId;
DELETE t FROM FriendRequest t INNER JOIN tmp_ghost g ON g.id=t.fromUserId;
DELETE t FROM FriendRequest t INNER JOIN tmp_ghost g ON g.id=t.toUserId;
DELETE t FROM MatchAction t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM MatchAction t INNER JOIN tmp_ghost g ON g.id=t.targetUserId;
DELETE t FROM MatchPair t INNER JOIN tmp_ghost g ON g.id=t.userAId;
DELETE t FROM MatchPair t INNER JOIN tmp_ghost g ON g.id=t.userBId;
DELETE t FROM RefreshSession t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM UserPreference t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM UserProfileRevision t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM LegalConsent t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM Notification t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM ExternalAuthIdentity t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM PointAccount t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM PointLedgerEntry t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM PointLot t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM PointSpendOrder t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM PaymentOrder t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM MembershipEntitlement t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM MembershipPromotionUsage t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM MembershipPurchaseOrder t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM MerchantProfile t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM CreatorProfile t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM AuditLog t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM RecommendationExposure t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM RecommendationExposure t INNER JOIN tmp_ghost g ON g.id=t.targetUserId;
DELETE t FROM Report t INNER JOIN tmp_ghost g ON g.id=t.reporterId;
DELETE t FROM CallRecord t INNER JOIN tmp_ghost g ON g.id=t.callerId;
DELETE t FROM CallRecord t INNER JOIN tmp_ghost g ON g.id=t.calleeId;
DELETE t FROM ConversationAccess t INNER JOIN tmp_ghost g ON g.id=t.creatorId;
DELETE t FROM ConversationAccess t INNER JOIN tmp_ghost g ON g.id=t.requesterId;
DELETE t FROM CreatorMessageQuota t INNER JOIN tmp_ghost g ON g.id=t.creatorId;
DELETE t FROM CreatorMessageQuota t INNER JOIN tmp_ghost g ON g.id=t.requesterId;
DELETE t FROM ManualPointAdjustment t INNER JOIN tmp_ghost g ON g.id=t.userId;
DELETE t FROM ApplicationReview t INNER JOIN tmp_ghost g ON g.id=t.applicantId;

-- MessageRecord / PartyMember / PartyRoom 仍可能引用幽灵；关 FK 后删 User
SET FOREIGN_KEY_CHECKS=0;
DELETE u FROM User u INNER JOIN tmp_ghost g ON g.id=u.id;
SET FOREIGN_KEY_CHECKS=1;

COMMIT;

SELECT 'AFTER_USER' AS step, status, COUNT(*) c FROM User GROUP BY status;
SELECT 'AFTER_USERS' AS step, id, nickname, phone, publicId, status FROM User ORDER BY id;
SELECT 'AFTER_TRENDS' AS step, COUNT(*) trends FROM ugb_trend;
SELECT 'AFTER_ORPHAN_TRENDS' AS step, COUNT(*) c FROM ugb_trend t LEFT JOIN User u ON u.id=t.user_id WHERE u.id IS NULL;
SELECT 'AFTER_OPEN' AS step, id, ownerUserId, title, createdAt FROM PartyRoom WHERE status='OPEN' ORDER BY ownerUserId, id DESC;
SELECT 'AFTER_OPEN_DUP' AS step, ownerUserId, COUNT(*) c FROM PartyRoom WHERE status='OPEN' GROUP BY ownerUserId HAVING c<>1;
SELECT 'AFTER_FAMILY' AS step, id, name, owner_user_id, status, member_count FROM ugb_family ORDER BY id;
SELECT 'AFTER_GHOST_CM' AS step, COUNT(*) c FROM ConversationMember cm LEFT JOIN User u ON u.id=cm.userId WHERE u.id IS NULL;
SELECT 'AFTER_DISABLED' AS step, COUNT(*) c FROM User WHERE status='DISABLED';
