CREATE TABLE IF NOT EXISTS `ugb_conversation_clear` (
  `user_id` BIGINT NOT NULL,
  `conversation_id` BIGINT NOT NULL,
  `cleared_at` DATETIME(3) NOT NULL,
  PRIMARY KEY (`user_id`, `conversation_id`),
  KEY `ugb_conversation_clear_conv_idx` (`conversation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
