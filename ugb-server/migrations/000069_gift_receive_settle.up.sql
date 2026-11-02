ALTER TABLE `ugb_gift_record`
  ADD COLUMN `receiver_user_id` BIGINT UNSIGNED NULL AFTER `receiver_member_id`,
  ADD COLUMN `credited_silver` BIGINT UNSIGNED NOT NULL DEFAULT 0 AFTER `total_diamond`,
  ADD KEY `ugb_gift_record_receiver_idx` (`receiver_user_id`, `created_at`);
