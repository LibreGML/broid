-- Four-drill membership + per-tier gift claim + vip orders + welfare pool.

ALTER TABLE `ugb_vip_membership`
  ADD COLUMN `source` VARCHAR(16) NOT NULL DEFAULT 'PAID' COMMENT 'PAID|TRIAL|OPS' AFTER `expire_at`;

-- Map legacy VIP/SVIP → new drills (active rows keep expire_at).
UPDATE `ugb_vip_membership` SET `tier` = 'RED' WHERE `tier` = 'VIP';
UPDATE `ugb_vip_membership` SET `tier` = 'GOLD' WHERE `tier` = 'SVIP';

CREATE TABLE IF NOT EXISTS `ugb_vip_tier_gift_claim` (
  `user_id` BIGINT NOT NULL,
  `tier` VARCHAR(16) NOT NULL COMMENT 'BLUE|RED|GOLD|PURPLE',
  `amount` BIGINT NOT NULL DEFAULT 0,
  `order_request_id` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT '',
  `claimed_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`, `tier`),
  KEY `idx_vip_gift_claim_req` (`order_request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Active members: mark current tier gift as claimed (amount 0) so renew does not re-gift.
INSERT IGNORE INTO `ugb_vip_tier_gift_claim` (`user_id`, `tier`, `amount`, `order_request_id`, `claimed_at`)
SELECT m.user_id, m.tier, 0, 'MIGRATION_CLAIM', UTC_TIMESTAMP(3)
FROM `ugb_vip_membership` m
WHERE m.tier IN ('BLUE','RED','GOLD','PURPLE')
  AND (m.expire_at IS NULL OR m.expire_at > UTC_TIMESTAMP(3));

CREATE TABLE IF NOT EXISTS `ugb_vip_order` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `request_id` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `plan_id` VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `tier` VARCHAR(16) NOT NULL,
  `price_u` BIGINT NOT NULL,
  `gift_amount` BIGINT NOT NULL DEFAULT 0,
  `gift_granted` TINYINT(1) NOT NULL DEFAULT 0,
  `gift_remaining` BIGINT NOT NULL DEFAULT 0 COMMENT 'unspent gifted paid U for refund clawback',
  `welfare_debit` BIGINT NOT NULL DEFAULT 0,
  `paid_debit` BIGINT NOT NULL DEFAULT 0,
  `tier_before` VARCHAR(16) NOT NULL DEFAULT 'NONE',
  `tier_after` VARCHAR(16) NOT NULL,
  `expire_before` DATETIME(3) NULL,
  `expire_after` DATETIME(3) NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'PAID' COMMENT 'PAID|REFUNDED',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_vip_order_request` (`user_id`, `request_id`),
  KEY `idx_vip_order_user_created` (`user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_welfare_pool` (
  `id` TINYINT NOT NULL PRIMARY KEY DEFAULT 1,
  `total` BIGINT NOT NULL DEFAULT 500000000,
  `issued` BIGINT NOT NULL DEFAULT 0,
  `frozen` BIGINT NOT NULL DEFAULT 298000000,
  `register_slots_used` INT NOT NULL DEFAULT 0 COMMENT 'first 1000 register grants',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `ugb_welfare_pool` (`id`, `total`, `issued`, `frozen`, `register_slots_used`)
VALUES (1, 500000000, 0, 298000000, 0)
ON DUPLICATE KEY UPDATE id = id;
