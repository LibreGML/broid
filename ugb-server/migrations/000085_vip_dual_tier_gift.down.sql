DROP TABLE IF EXISTS `ugb_welfare_pool`;
DROP TABLE IF EXISTS `ugb_vip_order`;
DROP TABLE IF EXISTS `ugb_vip_tier_gift_claim`;

UPDATE `ugb_vip_membership` SET `tier` = 'VIP' WHERE `tier` = 'RED';
UPDATE `ugb_vip_membership` SET `tier` = 'SVIP' WHERE `tier` IN ('GOLD','PURPLE','BLUE');

ALTER TABLE `ugb_vip_membership` DROP COLUMN `source`;
