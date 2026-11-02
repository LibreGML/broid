-- Purge UGB Family (圈子) Nest conversation rows + ugb_family* + related notices.
-- NEVER ALTER/DROP Nest Conversation / MessageRecord / Circle* schemas.
-- Prefer: go run ./cmd/familypurge (backup + TIM destroy). This SQL is the cascade core.
SET NAMES utf8mb4;

SELECT 'BEFORE_FAMILY_CONV' AS step, COUNT(*) c
FROM Conversation WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%';
SELECT 'BEFORE_UGB_FAMILY' AS step, COUNT(*) c FROM ugb_family;
SELECT 'BEFORE_JOIN' AS step, COUNT(*) c FROM ugb_family_join_request;

DROP TEMPORARY TABLE IF EXISTS tmp_family_conv;
CREATE TEMPORARY TABLE tmp_family_conv (id BIGINT PRIMARY KEY);
INSERT INTO tmp_family_conv
SELECT id FROM Conversation
WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%';

START TRANSACTION;

DELETE mr FROM MessageRecord mr INNER JOIN tmp_family_conv t ON t.id = mr.conversationId;
DELETE uc FROM ugb_conversation_clear uc INNER JOIN tmp_family_conv t ON t.id = uc.conversation_id;
DELETE cm FROM ConversationMember cm INNER JOIN tmp_family_conv t ON t.id = cm.conversationId;
DELETE c FROM Conversation c INNER JOIN tmp_family_conv t ON t.id = c.id;

DELETE FROM ugb_family_join_request;
DELETE FROM ugb_family;
DELETE FROM ugb_user_notice WHERE ref_type='family' OR event_type LIKE 'FAMILY_%';

COMMIT;

SELECT 'AFTER_FAMILY_CONV' AS step, COUNT(*) c
FROM Conversation WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%';
SELECT 'AFTER_UGB_FAMILY' AS step, COUNT(*) c FROM ugb_family;
