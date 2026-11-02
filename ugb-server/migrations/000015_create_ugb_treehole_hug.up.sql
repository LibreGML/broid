CREATE TABLE IF NOT EXISTS `ugb_treehole_hug` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `treehole_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_treehole_hug_uq` (`treehole_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
