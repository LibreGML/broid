ALTER TABLE `ugb_asset_ledger`
  DROP COLUMN `delta_welfare`,
  DROP COLUMN `delta_paid`,
  DROP COLUMN `balance_welfare_after`,
  DROP COLUMN `balance_paid_after`;

DROP TABLE IF EXISTS `ugb_wallet_welfare_daily`;

ALTER TABLE `ugb_wallet`
  DROP COLUMN `balance_welfare`,
  DROP COLUMN `balance_paid`;
