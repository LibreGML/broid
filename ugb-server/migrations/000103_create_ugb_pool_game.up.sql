CREATE TABLE IF NOT EXISTS `ugb_pool_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `turn_user_id` BIGINT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `state_json` MEDIUMTEXT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_pool_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_pool_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
