-- Merchant apply inbox + hub without official store; richer demo shops.

CREATE TABLE IF NOT EXISTS `ugb_mall_merchant_apply` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL DEFAULT 0,
  `brand_name` VARCHAR(128) NOT NULL,
  `contact_name` VARCHAR(64) NOT NULL,
  `contact_phone` VARCHAR(32) NOT NULL,
  `category` VARCHAR(64) NOT NULL DEFAULT '',
  `city` VARCHAR(64) NOT NULL DEFAULT '',
  `collect_pref` VARCHAR(32) NOT NULL DEFAULT 'SELF',
  -- SELF | PLATFORM | UNSURE
  `remark` VARCHAR(512) NOT NULL DEFAULT '',
  `status` VARCHAR(32) NOT NULL DEFAULT 'PENDING',
  -- PENDING | CONTACTED | REJECTED | APPROVED
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_apply_status_idx` (`status`, `created_at`),
  KEY `ugb_mall_apply_user_idx` (`user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Official store remains for legacy catalog/buy, but hidden from Hub.
UPDATE `ugb_mall_shop`
SET `status` = 'OFF', `updated_at` = NOW(3)
WHERE `shop_code` = 'ugb_official';

-- Refresh demo shops as "instance" brand stores with dedicated H5 pages.
UPDATE `ugb_mall_shop`
SET `kind` = 'DEMO',
    `name` = '星野潮玩',
    `slogan` = '手办 · 盲盒 · 亚克力',
    `category_tags` = '["潮玩","手办"]',
    `theme_color` = '#FF6B9D',
    `status` = 'ON',
    `deleted_at` = NULL,
    `sort_order` = 10,
    `collect_mode` = 'NONE',
    `connector_type` = 'PLATFORM_H5',
    `connector_params` = CAST('{"entryUrl":"file:///android_asset/h5/shop_toy.html"}' AS JSON),
    `logo_url` = 'img/ugb_mall_product_plush.png',
    `cover_url` = 'img/ugb_mall_product_plush.png',
    `updated_at` = NOW(3)
WHERE `shop_code` = 'demo_toy';

UPDATE `ugb_mall_shop`
SET `kind` = 'DEMO',
    `name` = '南山礼遇',
    `slogan` = '国货礼盒 · 节庆伴手礼',
    `category_tags` = '["国货","礼盒"]',
    `theme_color` = '#C45C26',
    `status` = 'ON',
    `deleted_at` = NULL,
    `sort_order` = 20,
    `collect_mode` = 'NONE',
    `connector_type` = 'PLATFORM_H5',
    `connector_params` = CAST('{"entryUrl":"file:///android_asset/h5/shop_guohuo.html"}' AS JSON),
    `logo_url` = 'img/mall_box.png',
    `cover_url` = 'img/mall_box.png',
    `updated_at` = NOW(3)
WHERE `shop_code` = 'demo_guohuo';

INSERT INTO `ugb_mall_shop`
  (`shop_code`, `merchant_id`, `kind`, `name`, `slogan`, `logo_url`, `cover_url`, `category_tags`,
   `theme_color`, `status`, `is_seed`, `sort_order`, `collect_mode`, `connector_type`, `connector_params`)
SELECT 'demo_wine', NULL, 'DEMO', '云岫酒庄', '白酒 · 礼盒甄选',
       'img/mall_cup.png', 'img/mall_cup.png', '["酒水","礼盒"]',
       '#8B1E3F', 'ON', 1, 30, 'NONE', 'PLATFORM_H5',
       CAST('{"entryUrl":"file:///android_asset/h5/shop_wine.html"}' AS JSON)
WHERE NOT EXISTS (SELECT 1 FROM `ugb_mall_shop` WHERE `shop_code` = 'demo_wine');

INSERT INTO `ugb_mall_shop`
  (`shop_code`, `merchant_id`, `kind`, `name`, `slogan`, `logo_url`, `cover_url`, `category_tags`,
   `theme_color`, `status`, `is_seed`, `sort_order`, `collect_mode`, `connector_type`, `connector_params`)
SELECT 'demo_plush', NULL, 'DEMO', '软萌造物', '玩偶 · 家居周边',
       'img/ugb_mall_product_stand.png', 'img/ugb_mall_product_earbuds.png', '["潮玩","家居"]',
       '#5B8DEF', 'ON', 1, 40, 'NONE', 'PLATFORM_H5',
       CAST('{"entryUrl":"file:///android_asset/h5/shop_plush.html"}' AS JSON)
WHERE NOT EXISTS (SELECT 1 FROM `ugb_mall_shop` WHERE `shop_code` = 'demo_plush');

UPDATE `ugb_mall_shop`
SET `name` = '品牌招商位',
    `slogan` = '提交入驻申请，商务将尽快联系您',
    `status` = 'ON',
    `deleted_at` = NULL,
    `sort_order` = 100,
    `updated_at` = NOW(3)
WHERE `shop_code` = 'coming_brand';
