CREATE TABLE IF NOT EXISTS `ugb_gift_record` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `record_no` VARCHAR(64) NOT NULL,
  `room_id` BIGINT UNSIGNED NOT NULL,
  `sender_user_id` BIGINT UNSIGNED NOT NULL,
  `receiver_member_id` BIGINT UNSIGNED NULL,
  `gift_id` BIGINT UNSIGNED NOT NULL,
  `gift_name` VARCHAR(64) NOT NULL,
  `gift_count` INT UNSIGNED NOT NULL,
  `unit_price` INT UNSIGNED NOT NULL,
  `total_diamond` BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_gift_record_no_uq` (`record_no`),
  KEY `ugb_gift_record_room_idx` (`room_id`, `created_at`),
  KEY `ugb_gift_record_sender_idx` (`sender_user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
