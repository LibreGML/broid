ALTER TABLE `ugb_trend_comment`
  DROP KEY `ugb_trend_comment_parent_idx`,
  DROP COLUMN `reply_to_user_id`,
  DROP COLUMN `parent_id`;
