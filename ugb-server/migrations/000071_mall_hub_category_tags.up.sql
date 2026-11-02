-- Hub tabs are derived from ugb_mall_shop.category_tags (union across ON shops).
-- Backfill so every visible shop contributes at least one tag; coming → 「即将开业」.

-- Ensure coming placeholder always carries the hub tag (source of the Tab, not kind).
UPDATE `ugb_mall_shop`
SET `category_tags` = '["即将开业"]',
    `updated_at` = NOW(3)
WHERE `shop_code` = 'coming_brand';

UPDATE `ugb_mall_shop`
SET `category_tags` = '["即将开业"]',
    `updated_at` = NOW(3)
WHERE `kind` = 'COMING_SOON'
  AND `deleted_at` IS NULL
  AND (`category_tags` IS NULL OR TRIM(`category_tags`) = '' OR `category_tags` = '[]');

-- Any other ON shop still missing tags: generic 「品牌馆」 so they appear under a real tab.
UPDATE `ugb_mall_shop`
SET `category_tags` = '["品牌馆"]',
    `updated_at` = NOW(3)
WHERE `status` = 'ON'
  AND `deleted_at` IS NULL
  AND `kind` <> 'OFFICIAL'
  AND (`category_tags` IS NULL OR TRIM(`category_tags`) = '' OR `category_tags` = '[]');
