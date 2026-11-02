-- Best-effort reverse; production uses forward-only migrate.
UPDATE `ugb_mall_product` SET `shop_id` = 0;
UPDATE `ugb_mall_order` SET `shop_id` = 0;
ALTER TABLE `ugb_mall_order` DROP KEY `ugb_mall_order_shop_idx`, DROP COLUMN `pay_channel`, DROP COLUMN `shop_id`;
ALTER TABLE `ugb_mall_product` DROP KEY `ugb_mall_product_shop_idx`, DROP COLUMN `shop_id`;
DROP TABLE IF EXISTS `ugb_mall_platform_payment`;
DROP TABLE IF EXISTS `ugb_mall_settlement_order`;
DROP TABLE IF EXISTS `ugb_mall_shop`;
DROP TABLE IF EXISTS `ugb_mall_merchant`;
