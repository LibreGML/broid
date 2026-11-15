-- 会员：禁止分享 + 离线自动回复；动态额度由业务层按 VIP 状态强制。
ALTER TABLE `ugb_vip_privacy`
  ADD COLUMN `block_share` TINYINT(1) NOT NULL DEFAULT 0 AFTER `allow_view_fans`;

CREATE TABLE IF NOT EXISTS `ugb_vip_auto_reply` (
  `user_id` BIGINT NOT NULL,
  `enabled` TINYINT(1) NOT NULL DEFAULT 0,
  `text` VARCHAR(100) NOT NULL DEFAULT '',
  `scope` VARCHAR(16) NOT NULL DEFAULT 'STRANGERS',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
