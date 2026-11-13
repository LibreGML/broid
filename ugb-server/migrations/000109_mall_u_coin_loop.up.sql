-- 周边商家 U币闭环（ADR 0009）：
--  * 店铺：佣金基点 commission_bps + 是否允许福利 U币 allow_welfare（OFFICIAL 默认允许）
--  * 商品：详情 description
--  * 订单：数量/金额快照/双池扣款拆分/佣金/应付/地址/幂等 request_id/退款
--  * 多地址表 ugb_mall_user_address（从单行 ugb_mall_address 迁入并设为默认）
--  * 商家应付台账 ugb_mall_merchant_payable（PENDING|SETTLED|REVERSED，冲正行 reversal_of）
--  * 入驻申请：驳回原因 / 审核人 / 审核后生成的 merchant_id、shop_id
--  * UGB 商城（ugb_official）重新上线；Hub 仍排除 OFFICIAL

ALTER TABLE `ugb_mall_shop`
  ADD COLUMN `commission_bps` INT NOT NULL DEFAULT 0 AFTER `collect_mode`,
  ADD COLUMN `allow_welfare` TINYINT(1) NOT NULL DEFAULT 0 AFTER `commission_bps`;

UPDATE `ugb_mall_shop`
SET `allow_welfare` = 1, `status` = 'ON', `name` = 'UGB 商城', `slogan` = 'U币兑换官方周边',
    `deleted_at` = NULL, `updated_at` = NOW(3)
WHERE `shop_code` = 'ugb_official';

ALTER TABLE `ugb_mall_product`
  ADD COLUMN `description` VARCHAR(2000) NOT NULL DEFAULT '' AFTER `subtitle`;

ALTER TABLE `ugb_mall_order`
  ADD COLUMN `qty` INT NOT NULL DEFAULT 1 AFTER `product_title`,
  ADD COLUMN `amount_u` BIGINT NOT NULL DEFAULT 0 AFTER `amount`,
  ADD COLUMN `welfare_debit` BIGINT NOT NULL DEFAULT 0 AFTER `amount_u`,
  ADD COLUMN `paid_debit` BIGINT NOT NULL DEFAULT 0 AFTER `welfare_debit`,
  ADD COLUMN `commission_bps` INT NOT NULL DEFAULT 0 AFTER `paid_debit`,
  ADD COLUMN `payable_fen` BIGINT NOT NULL DEFAULT 0 AFTER `commission_bps`,
  ADD COLUMN `address_id` BIGINT NULL AFTER `payable_fen`,
  ADD COLUMN `request_id` VARCHAR(64) NULL AFTER `address_id`,
  ADD COLUMN `refunded_at` DATETIME(3) NULL AFTER `receiver_detail`,
  ADD COLUMN `refund_reason` VARCHAR(255) NOT NULL DEFAULT '' AFTER `refunded_at`,
  ADD COLUMN `shipped_at` DATETIME(3) NULL AFTER `refund_reason`,
  ADD UNIQUE KEY `ugb_mall_order_user_req_uk` (`user_id`, `request_id`),
  ADD KEY `ugb_mall_order_status_idx` (`status`, `created_at`);

UPDATE `ugb_mall_order` SET `amount_u` = `amount` WHERE `amount_u` = 0 AND `pay_currency` = 'DIAMOND';

CREATE TABLE IF NOT EXISTS `ugb_mall_user_address` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `name` VARCHAR(64) NOT NULL DEFAULT '',
  `phone` VARCHAR(32) NOT NULL DEFAULT '',
  `region` VARCHAR(128) NOT NULL DEFAULT '',
  `detail` VARCHAR(255) NOT NULL DEFAULT '',
  `is_default` TINYINT(1) NOT NULL DEFAULT 0,
  `deleted_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_user_address_user_idx` (`user_id`, `deleted_at`, `is_default`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `ugb_mall_user_address` (`user_id`, `name`, `phone`, `region`, `detail`, `is_default`, `created_at`, `updated_at`)
SELECT a.`user_id`, a.`name`, a.`phone`, a.`region`, a.`detail`, 1, a.`updated_at`, a.`updated_at`
FROM `ugb_mall_address` a
WHERE TRIM(a.`name`) <> '' AND TRIM(a.`detail`) <> ''
  AND NOT EXISTS (SELECT 1 FROM `ugb_mall_user_address` u WHERE u.`user_id` = a.`user_id`);

CREATE TABLE IF NOT EXISTS `ugb_mall_merchant_payable` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT NOT NULL,
  `shop_id` BIGINT NOT NULL,
  `merchant_id` BIGINT NOT NULL DEFAULT 0,
  `amount_fen` BIGINT NOT NULL,
  `commission_fen` BIGINT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  `settled_at` DATETIME(3) NULL,
  `settle_ref` VARCHAR(128) NOT NULL DEFAULT '',
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `kind` VARCHAR(16) NOT NULL DEFAULT 'ORDER',
  -- ORDER：下单应付（正数）；REVERSAL：已结算后退款的冲正行（负数，reversal_of 指向原行）
  `reversal_of` BIGINT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  -- 一单至多一条 ORDER 行 + 一条 REVERSAL 行（退款只发生一次）
  UNIQUE KEY `ugb_mall_payable_order_kind_uk` (`order_id`, `kind`),
  KEY `ugb_mall_payable_shop_idx` (`shop_id`, `status`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE `ugb_mall_merchant_apply`
  ADD COLUMN `reject_reason` VARCHAR(255) NOT NULL DEFAULT '' AFTER `status`,
  ADD COLUMN `reviewed_by` VARCHAR(64) NOT NULL DEFAULT '' AFTER `reject_reason`,
  ADD COLUMN `reviewed_at` DATETIME(3) NULL AFTER `reviewed_by`,
  ADD COLUMN `merchant_id` BIGINT NULL AFTER `reviewed_at`,
  ADD COLUMN `shop_id` BIGINT NULL AFTER `merchant_id`;

ALTER TABLE `ugb_mall_merchant`
  ADD COLUMN `user_id` BIGINT NOT NULL DEFAULT 0 AFTER `id`,
  ADD COLUMN `apply_id` BIGINT NULL AFTER `user_id`;
