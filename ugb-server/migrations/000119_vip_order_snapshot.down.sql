ALTER TABLE `ugb_recharge_order`
  DROP KEY `ugb_recharge_order_refund_idx`,
  DROP COLUMN `refund_state`,
  DROP COLUMN `vip_days_snapshot`,
  DROP COLUMN `vip_tier_snapshot`;
