CREATE TABLE IF NOT EXISTS `ugb_mall_product` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `sku` VARCHAR(64) NOT NULL,
  `title` VARCHAR(128) NOT NULL,
  `subtitle` VARCHAR(255) NOT NULL DEFAULT '',
  `icon_url` VARCHAR(512) NOT NULL DEFAULT '',
  `price_diamond` BIGINT NOT NULL DEFAULT 0,
  `price_silver` BIGINT NOT NULL DEFAULT 0,
  `sold` INT NOT NULL DEFAULT 0,
  `stock` INT NOT NULL DEFAULT 9999,
  `status` VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
  `sort_order` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_mall_product_sku_uk` (`sku`),
  KEY `ugb_mall_product_status_sort_idx` (`status`, `sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mall_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_no` VARCHAR(32) NOT NULL,
  `user_id` BIGINT NOT NULL,
  `product_id` BIGINT NOT NULL,
  `product_title` VARCHAR(128) NOT NULL DEFAULT '',
  `pay_currency` VARCHAR(16) NOT NULL,
  `amount` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'PAID',
  `receiver_name` VARCHAR(64) NOT NULL DEFAULT '',
  `receiver_phone` VARCHAR(32) NOT NULL DEFAULT '',
  `receiver_region` VARCHAR(128) NOT NULL DEFAULT '',
  `receiver_detail` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_mall_order_no_uk` (`order_no`),
  KEY `ugb_mall_order_user_idx` (`user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mall_address` (
  `user_id` BIGINT NOT NULL,
  `name` VARCHAR(64) NOT NULL DEFAULT '',
  `phone` VARCHAR(32) NOT NULL DEFAULT '',
  `region` VARCHAR(128) NOT NULL DEFAULT '',
  `detail` VARCHAR(255) NOT NULL DEFAULT '',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `ugb_mall_product`
  (`sku`, `title`, `subtitle`, `icon_url`, `price_diamond`, `price_silver`, `sold`, `stock`, `status`, `sort_order`)
VALUES
  ('mall_cup', '【格鲁鸭】夏日系列 冰变色杯', '实物发货', 'img/mall_cup.png', 458, 44, 63, 9999, 'ACTIVE', 10),
  ('mall_box', '【甄选礼盒】冰箱贴×财神贴×野餐垫×拼图', '实物发货', 'img/mall_box.png', 2380, 238, 1, 9999, 'ACTIVE', 20),
  ('mall_star', '【格鲁鸭】奶油星枕', '实物发货', 'img/mall_product_star.png', 320, 30, 28, 9999, 'ACTIVE', 30),
  ('mall_mug', '【格鲁鸭】薄荷粉陶瓷杯', '实物发货', 'img/mall_product_mug_v2.png', 288, 27, 41, 9999, 'ACTIVE', 40),
  ('mall_earbuds', '【游个伴】蓝牙耳机礼盒', '实物发货', 'img/ugb_mall_product_earbuds.png', 1280, 120, 9, 9999, 'ACTIVE', 50),
  ('mall_plush', '【游个伴】软萌兔玩偶', '实物发货', 'img/ugb_mall_product_plush.png', 680, 65, 22, 9999, 'ACTIVE', 60),
  ('mall_stand', '【游个伴】亚克力手机支架', '实物发货', 'img/ugb_mall_product_stand.png', 198, 18, 35, 9999, 'ACTIVE', 70),
  ('mall_scent', '【格鲁鸭】香片', '实物发货', 'img/mall_cup.png', 169, 15, 12, 9999, 'ACTIVE', 80);
