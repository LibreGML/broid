CREATE TABLE IF NOT EXISTS `ugb_message_reaction` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `message_id` BIGINT NOT NULL,
  `conversation_id` BIGINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `emoji` VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_ugb_msg_react_user_emoji` (`message_id`, `user_id`, `emoji`),
  KEY `idx_ugb_msg_react_message` (`message_id`),
  KEY `idx_ugb_msg_react_conversation` (`conversation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
