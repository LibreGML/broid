CREATE TABLE IF NOT EXISTS `ugb_trend_like` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `trend_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_trend_like_uq` (`trend_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
