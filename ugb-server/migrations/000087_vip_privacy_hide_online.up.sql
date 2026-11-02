-- VIP privacy: online stealth (在线隐身). Only meaningful while membership is active.
CREATE TABLE IF NOT EXISTS `ugb_vip_privacy` (
  `user_id` BIGINT NOT NULL,
  `hide_online` TINYINT(1) NOT NULL DEFAULT 0,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
