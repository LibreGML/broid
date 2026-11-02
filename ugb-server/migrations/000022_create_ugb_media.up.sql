CREATE TABLE IF NOT EXISTS `ugb_media` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `owner_user_id` BIGINT NOT NULL,
  `kind` VARCHAR(16) NOT NULL,
  `path` VARCHAR(200) NOT NULL,
  `mime` VARCHAR(60) NOT NULL,
  `size` INT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'NORMAL',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_media_owner_idx` (`owner_user_id`, `id`),
  UNIQUE KEY `ugb_media_path_key` (`path`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
