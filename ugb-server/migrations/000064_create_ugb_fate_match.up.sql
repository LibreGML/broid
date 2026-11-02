CREATE TABLE IF NOT EXISTS `ugb_fate_daily` (
  `user_id` BIGINT NOT NULL,
  `day_key` CHAR(8) NOT NULL COMMENT 'yyyyMMdd Asia/Shanghai',
  `used` INT NOT NULL DEFAULT 0,
  `daily_limit` INT NOT NULL DEFAULT 10,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`, `day_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_fate_match_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `peer_id` BIGINT NOT NULL,
  `conversation_id` BIGINT NULL,
  `day_key` CHAR(8) NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_fate_log_user_created` (`user_id`, `created_at`),
  KEY `idx_fate_log_user_day` (`user_id`, `day_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
