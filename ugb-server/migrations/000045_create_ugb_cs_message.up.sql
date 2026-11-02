CREATE TABLE IF NOT EXISTS `ugb_cs_message` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NULL,
  `guest_id` VARCHAR(64) NULL,
  `role` VARCHAR(16) NOT NULL,
  `content` VARCHAR(2000) NOT NULL,
  `category` VARCHAR(32) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_cs_message_user_idx` (`user_id`, `id`),
  KEY `ugb_cs_message_guest_idx` (`guest_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
