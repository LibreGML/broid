UPDATE `ugb_gift` SET `status` = 0, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN ('magpie_bridge', 'meteor_shower', 'crystal_shoe');

UPDATE `ugb_gift` SET `status` = 1, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN ('cupid', 'pegasus', 'dream_castle');
