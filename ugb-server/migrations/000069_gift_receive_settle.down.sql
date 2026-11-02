ALTER TABLE `ugb_gift_record`
  DROP KEY `ugb_gift_record_receiver_idx`,
  DROP COLUMN `credited_silver`,
  DROP COLUMN `receiver_user_id`;
