-- Schema 97: replace gift catalog with 12 local SVGA gifts (fullscreen FX).
-- Old rows stay for ledger/gift-wall history; only status=1 is listed/sold.

UPDATE `ugb_gift` SET `status` = 0, `updated_at` = CURRENT_TIMESTAMP(3);

INSERT INTO `ugb_gift` (`gift_code`, `name`, `price_diamond`, `icon_url`, `animation_url`, `sort_order`, `status`) VALUES
  ('clover',          '四叶草',     1,     'svgassets/四叶草.png',       'svgassets/四叶草.svga',       1,  1),
  ('purple_rose',     '紫色玫瑰',   9,     'svgassets/紫色玫瑰.png',     'svgassets/紫色玫瑰.svga',     2,  1),
  ('heart_balloon',   '爱心气球',   19,    'svgassets/爱心气球.png',     'svgassets/爱心气球.svga',     3,  1),
  ('heart_bear',      '爱心熊熊',   52,    'svgassets/爱心熊熊.png',     'svgassets/爱心熊熊.svga',     4,  1),
  ('elf',             '小精灵',     99,    'svgassets/小精灵.png',       'svgassets/小精灵.svga',       5,  1),
  ('drift_bottle',    '爱的漂流瓶', 199,   'svgassets/爱的漂流瓶.png',   'svgassets/爱的漂流瓶.svga',   6,  1),
  ('cupid',           '丘比特',     520,   'svgassets/丘比特.png',       'svgassets/giftqiubite.svga',  7,  1),
  ('happy_carriage',  '幸福马车',   999,   'svgassets/幸福马车.png',     'svgassets/幸福马车.svga',     8,  1),
  ('pegasus',         '天马',       1314,  'svgassets/天马.png',         'svgassets/天马.svga',         9,  1),
  ('red_supercar',    '红色跑车',   3344,  'svgassets/红色跑车.png',     'svgassets/红色跑车.svga',     10, 1),
  ('dream_castle',    '梦幻城堡',   5200,  'svgassets/梦幻城堡.png',     'svgassets/giftmenghuanchengbao.svga', 11, 1),
  ('lv_bag',          'LV包',       99999, 'svgassets/LV包.png',         'svgassets/LV包.svga',         12, 1)
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `price_diamond` = VALUES(`price_diamond`),
  `icon_url` = VALUES(`icon_url`),
  `animation_url` = VALUES(`animation_url`),
  `sort_order` = VALUES(`sort_order`),
  `status` = 1,
  `updated_at` = CURRENT_TIMESTAMP(3);
