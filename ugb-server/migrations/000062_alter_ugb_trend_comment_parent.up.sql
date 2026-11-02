ALTER TABLE `ugb_trend_comment`
  ADD COLUMN `parent_id` BIGINT UNSIGNED NULL AFTER `user_id`,
  ADD COLUMN `reply_to_user_id` BIGINT NULL AFTER `parent_id`,
  ADD KEY `ugb_trend_comment_parent_idx` (`parent_id`);
