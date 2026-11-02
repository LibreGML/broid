ALTER TABLE `ugb_family`
  ADD COLUMN `conversation_id` BIGINT NULL AFTER `owner_user_id`,
  ADD KEY `ugb_family_conversation_idx` (`conversation_id`);
