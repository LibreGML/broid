CREATE TABLE IF NOT EXISTS `ugb_user_remark` (
  `owner_user_id` BIGINT NOT NULL,
  `peer_user_id` BIGINT NOT NULL,
  `remark` VARCHAR(64) NOT NULL DEFAULT '',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`owner_user_id`, `peer_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
