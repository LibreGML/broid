-- Mall platform: merchant/shop hub, product/order shop_id, platform payment stub, seed shops.

CREATE TABLE IF NOT EXISTS `ugb_mall_merchant` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(128) NOT NULL,
  `license_no` VARCHAR(64) NOT NULL DEFAULT '',
  `contact_name` VARCHAR(64) NOT NULL DEFAULT '',
  `contact_phone` VARCHAR(32) NOT NULL DEFAULT '',
  `status` VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mall_shop` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `shop_code` VARCHAR(64) NOT NULL,
  `merchant_id` BIGINT NULL,
  `kind` VARCHAR(32) NOT NULL,
  `name` VARCHAR(128) NOT NULL,
  `slogan` VARCHAR(255) NOT NULL DEFAULT '',
  `logo_url` VARCHAR(512) NOT NULL DEFAULT '',
  `cover_url` VARCHAR(512) NOT NULL DEFAULT '',
  `category_tags` VARCHAR(255) NOT NULL DEFAULT '',
  `theme_color` VARCHAR(16) NOT NULL DEFAULT '#C77BFF',
  `status` VARCHAR(16) NOT NULL DEFAULT 'ON',
  `is_seed` TINYINT(1) NOT NULL DEFAULT 0,
  `sort_order` INT NOT NULL DEFAULT 100,
  `collect_mode` VARCHAR(16) NOT NULL,
  `connector_type` VARCHAR(32) NOT NULL,
  `connector_params` JSON NOT NULL,
  `deleted_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_mall_shop_code_uk` (`shop_code`),
  KEY `ugb_mall_shop_hub_idx` (`status`, `deleted_at`, `sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mall_settlement_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `merchant_id` BIGINT NOT NULL,
  `amount_fen` BIGINT NOT NULL,
  `tier_code` VARCHAR(64) NOT NULL DEFAULT 'DEFAULT',
  `status` VARCHAR(32) NOT NULL DEFAULT 'PENDING',
  `paid_at` DATETIME(3) NULL,
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_settle_merchant_idx` (`merchant_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mall_platform_payment` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `shop_id` BIGINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `order_id` BIGINT NOT NULL,
  `channel` VARCHAR(16) NOT NULL,
  `amount_fen` BIGINT NOT NULL,
  `status` VARCHAR(32) NOT NULL DEFAULT 'CREATED',
  `provider_trade_no` VARCHAR(64) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_pp_shop_user_idx` (`shop_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE `ugb_mall_product`
  ADD COLUMN `shop_id` BIGINT NOT NULL DEFAULT 0 AFTER `id`,
  ADD KEY `ugb_mall_product_shop_idx` (`shop_id`, `status`, `sort_order`);

ALTER TABLE `ugb_mall_order`
  ADD COLUMN `shop_id` BIGINT NOT NULL DEFAULT 0 AFTER `user_id`,
  ADD COLUMN `pay_channel` VARCHAR(32) NOT NULL DEFAULT 'WALLET' AFTER `pay_currency`,
  ADD KEY `ugb_mall_order_shop_idx` (`shop_id`, `created_at`);

INSERT INTO `ugb_mall_shop`
  (`shop_code`, `merchant_id`, `kind`, `name`, `slogan`, `logo_url`, `cover_url`, `category_tags`,
   `theme_color`, `status`, `is_seed`, `sort_order`, `collect_mode`, `connector_type`, `connector_params`)
VALUES
  ('ugb_official', NULL, 'OFFICIAL', 'UGB官方周边店', '钻石兑换实物周边',
   'img/ugb_mall_product_plush.png', 'img/ugb_mall_product_earbuds.png', '["官方","周边"]',
   '#C77BFF', 'ON', 1, 10, 'WALLET', 'NATIVE_SHELF',
   CAST('{"entryUrl":"file:///android_asset/h5/mall.html","shelfShopId":""}' AS JSON)),
  ('demo_toy', NULL, 'DEMO', '演示·潮玩馆', '招商演示品牌馆，非真实交易',
   'img/ugb_mall_product_plush.png', 'img/ugb_mall_product_plush.png', '["潮玩","演示"]',
   '#FF7AB8', 'ON', 1, 20, 'NONE', 'PLATFORM_H5',
   CAST('{"entryUrl":"file:///android_asset/h5/mall_demo_shop.html#demo_toy"}' AS JSON)),
  ('demo_guohuo', NULL, 'DEMO', '演示·国货礼盒馆', '招商演示品牌馆，非真实交易',
   'img/mall_box.png', 'img/mall_box.png', '["国货","演示"]',
   '#E8A87C', 'ON', 1, 30, 'NONE', 'PLATFORM_H5',
   CAST('{"entryUrl":"file:///android_asset/h5/mall_demo_shop.html#demo_guohuo"}' AS JSON)),
  ('coming_brand', NULL, 'COMING_SOON', '品牌馆筹备中', '高品质厂商即将入驻',
   '', '', '["即将开业"]',
   '#8A8199', 'ON', 1, 90, 'NONE', 'NONE',
   CAST('{}' AS JSON));

UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(`connector_params`, '$.shelfShopId', CAST(`id` AS CHAR))
WHERE `shop_code` = 'ugb_official';

UPDATE `ugb_mall_product` p
INNER JOIN `ugb_mall_shop` s ON s.shop_code = 'ugb_official'
SET p.shop_id = s.id
WHERE p.shop_id = 0;

UPDATE `ugb_mall_order` o
INNER JOIN `ugb_mall_shop` s ON s.shop_code = 'ugb_official'
SET o.shop_id = s.id, o.pay_channel = IF(o.pay_channel = '' OR o.pay_channel IS NULL, 'WALLET', o.pay_channel)
WHERE o.shop_id = 0;
