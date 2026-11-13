ALTER TABLE `ugb_mall_merchant` DROP COLUMN `apply_id`, DROP COLUMN `user_id`;
ALTER TABLE `ugb_mall_merchant_apply`
  DROP COLUMN `shop_id`, DROP COLUMN `merchant_id`, DROP COLUMN `reviewed_at`,
  DROP COLUMN `reviewed_by`, DROP COLUMN `reject_reason`;
DROP TABLE IF EXISTS `ugb_mall_merchant_payable`;
DROP TABLE IF EXISTS `ugb_mall_user_address`;
ALTER TABLE `ugb_mall_order`
  DROP INDEX `ugb_mall_order_status_idx`,
  DROP INDEX `ugb_mall_order_user_req_uk`,
  DROP COLUMN `shipped_at`, DROP COLUMN `refund_reason`, DROP COLUMN `refunded_at`,
  DROP COLUMN `request_id`, DROP COLUMN `address_id`, DROP COLUMN `payable_fen`,
  DROP COLUMN `commission_bps`, DROP COLUMN `paid_debit`, DROP COLUMN `welfare_debit`,
  DROP COLUMN `amount_u`, DROP COLUMN `qty`;
ALTER TABLE `ugb_mall_product` DROP COLUMN `description`;
UPDATE `ugb_mall_shop` SET `status` = 'OFF' WHERE `shop_code` = 'ugb_official';
ALTER TABLE `ugb_mall_shop` DROP COLUMN `allow_welfare`, DROP COLUMN `commission_bps`;
