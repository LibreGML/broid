-- 回退到上线前生产价 999（仅 crown；其它礼物不动）。
UPDATE `ugb_gift`
SET `price_diamond` = 999,
    `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` = 'crown';
