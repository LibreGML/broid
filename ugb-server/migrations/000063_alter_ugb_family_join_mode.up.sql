ALTER TABLE `ugb_family`
  ADD COLUMN `join_mode` VARCHAR(16) NOT NULL DEFAULT 'APPROVAL' AFTER `status`;

CREATE TABLE IF NOT EXISTS `ugb_family_join_request` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `family_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  `message` VARCHAR(200) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_family_join_req_uniq` (`family_id`, `user_id`),
  KEY `ugb_family_join_req_family_status_idx` (`family_id`, `status`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
