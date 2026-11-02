CREATE TABLE IF NOT EXISTS `ugb_trend_comment` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `trend_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT NOT NULL,
  `content` VARCHAR(500) NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'NORMAL',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_trend_comment_trend_idx` (`trend_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
