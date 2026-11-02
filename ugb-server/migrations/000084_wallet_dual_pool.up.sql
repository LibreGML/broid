-- Dual-pool U币: welfare (daily cap 10) + paid (unlimited). balance_diamond kept as total.
ALTER TABLE `ugb_wallet`
  ADD COLUMN `balance_welfare` BIGINT NOT NULL DEFAULT 0 COMMENT '福利 U币' AFTER `balance_diamond`,
  ADD COLUMN `balance_paid` BIGINT NOT NULL DEFAULT 0 COMMENT '充值 U币' AFTER `balance_welfare`;

-- Backfill: REGISTER_BONUS remainder → welfare (capped by current total); rest → paid.
UPDATE `ugb_wallet` w
LEFT JOIN (
  SELECT user_id, SUM(delta) AS bonus
  FROM `ugb_asset_ledger`
  WHERE currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS'
  GROUP BY user_id
) b ON b.user_id = w.user_id
SET
  w.balance_welfare = LEAST(GREATEST(COALESCE(b.bonus, 0), 0), w.balance_diamond),
  w.balance_paid = w.balance_diamond - LEAST(GREATEST(COALESCE(b.bonus, 0), 0), w.balance_diamond);

CREATE TABLE IF NOT EXISTS `ugb_wallet_welfare_daily` (
  `user_id` BIGINT NOT NULL,
  `day_key` CHAR(10) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT 'Asia/Shanghai YYYY-MM-DD',
  `spent` BIGINT NOT NULL DEFAULT 0,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`, `day_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE `ugb_asset_ledger`
  ADD COLUMN `delta_welfare` BIGINT NOT NULL DEFAULT 0 AFTER `delta`,
  ADD COLUMN `delta_paid` BIGINT NOT NULL DEFAULT 0 AFTER `delta_welfare`,
  ADD COLUMN `balance_welfare_after` BIGINT NULL AFTER `balance_after`,
  ADD COLUMN `balance_paid_after` BIGINT NULL AFTER `balance_welfare_after`;

-- Legacy rows: treat historical delta as paid-pool movement.
UPDATE `ugb_asset_ledger`
SET delta_paid = delta, delta_welfare = 0
WHERE delta_welfare = 0 AND delta_paid = 0 AND delta <> 0;
