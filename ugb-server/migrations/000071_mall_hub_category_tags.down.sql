-- Best-effort revert of 071 tag backfill (does not restore pre-071 custom tags).
UPDATE `ugb_mall_shop`
SET `category_tags` = '',
    `updated_at` = NOW(3)
WHERE `shop_code` = 'coming_brand'
  AND `category_tags` = '["即将开业"]';

UPDATE `ugb_mall_shop`
SET `category_tags` = '',
    `updated_at` = NOW(3)
WHERE `kind` <> 'OFFICIAL'
  AND `category_tags` = '["品牌馆"]'
  AND `is_seed` = 1;
