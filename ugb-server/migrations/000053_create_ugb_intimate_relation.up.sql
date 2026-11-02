CREATE TABLE IF NOT EXISTS `ugb_intimate_relation` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_low_id` BIGINT NOT NULL COMMENT 'min(userA,userB) for uniqueness',
  `user_high_id` BIGINT NOT NULL COMMENT 'max(userA,userB)',
  `relation_type` VARCHAR(16) NOT NULL COMMENT 'couple|bestie|bro|buddy',
  `status` VARCHAR(16) NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING|ACTIVE|REJECTED|DISSOLVED',
  `requester_id` BIGINT NOT NULL,
  `responder_id` BIGINT NOT NULL,
  `conversation_id` BIGINT NULL,
  `invite_message_id` BIGINT NULL,
  `accepted_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_intimate_pair_idx` (`user_low_id`, `user_high_id`, `relation_type`),
  KEY `ugb_intimate_requester_idx` (`requester_id`, `status`),
  KEY `ugb_intimate_responder_idx` (`responder_id`, `status`),
  KEY `ugb_intimate_status_idx` (`status`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
