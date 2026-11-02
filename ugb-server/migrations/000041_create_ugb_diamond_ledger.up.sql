CREATE TABLE IF NOT EXISTS `ugb_diamond_ledger` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `title` VARCHAR(128) NOT NULL,
  `delta` BIGINT NOT NULL,
  `balance_after` BIGINT NOT NULL DEFAULT 0,
  `biz_type` VARCHAR(32) NOT NULL DEFAULT 'OTHER',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_diamond_ledger_user_idx` (`user_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
