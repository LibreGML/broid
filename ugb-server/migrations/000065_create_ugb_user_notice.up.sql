CREATE TABLE IF NOT EXISTS `ugb_user_notice` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '接收方',
  `category` VARCHAR(32) NOT NULL DEFAULT 'SOCIAL',
  `event_type` VARCHAR(48) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `content` TEXT NOT NULL,
  `actor_user_id` BIGINT NULL,
  `ref_type` VARCHAR(32) NULL,
  `ref_id` VARCHAR(64) NULL,
  `extra_json` JSON NULL,
  `read_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_ugb_user_notice_user_created` (`user_id`, `created_at`),
  KEY `idx_ugb_user_notice_user_read` (`user_id`, `read_at`),
  KEY `idx_ugb_user_notice_dedupe` (`user_id`, `event_type`, `actor_user_id`, `ref_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
