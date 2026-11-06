-- Reverse is lossy for new codes; re-enable classic seed set only.
UPDATE `ugb_gift` SET `status` = 0, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN (
  'clover','purple_rose','heart_balloon','heart_bear','elf','drift_bottle',
  'cupid','happy_carriage','pegasus','red_supercar','dream_castle','lv_bag'
);

UPDATE `ugb_gift` SET `status` = 1, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN ('rose','heart','cake','rocket','crown');
