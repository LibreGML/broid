-- Cash checkout kinds: RECHARGE (U币) vs VIP (membership). Same WeChat notify pipeline.
ALTER TABLE `ugb_recharge_order`
  ADD COLUMN `product_kind` VARCHAR(16) NOT NULL DEFAULT 'RECHARGE' AFTER `user_id`,
  ADD COLUMN `vip_plan_id` VARCHAR(32) NULL AFTER `package_code`;

ALTER TABLE `ugb_recharge_order`
  MODIFY COLUMN `package_id` BIGINT NOT NULL DEFAULT 0;
