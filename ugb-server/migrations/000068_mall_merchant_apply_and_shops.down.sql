DROP TABLE IF EXISTS `ugb_mall_merchant_apply`;
UPDATE `ugb_mall_shop` SET `status` = 'ON' WHERE `shop_code` = 'ugb_official';
DELETE FROM `ugb_mall_shop` WHERE `shop_code` IN ('demo_wine', 'demo_plush');
