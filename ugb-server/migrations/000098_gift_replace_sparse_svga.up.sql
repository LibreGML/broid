-- Schema 98: replace sparse-canvas gifts (丘比特/天马/梦幻城堡) with fuller scene SVGA.
UPDATE `ugb_gift` SET `status` = 0, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN ('cupid', 'pegasus', 'dream_castle');

INSERT INTO `ugb_gift` (`gift_code`, `name`, `price_diamond`, `icon_url`, `animation_url`, `sort_order`, `status`) VALUES
  ('magpie_bridge',  '鹊桥相会', 520,  'svgassets/鹊桥相会.png', 'svgassets/giftqueqiaoxianghui.svga', 7,  1),
  ('meteor_shower',  '流星雨',   1314, 'svgassets/流星雨.png',   'svgassets/giftliuxingyu.svga',      9,  1),
  ('crystal_shoe',   '水晶鞋',   5200, 'svgassets/水晶鞋.png',   'svgassets/水晶鞋.svga',             11, 1)
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `price_diamond` = VALUES(`price_diamond`),
  `icon_url` = VALUES(`icon_url`),
  `animation_url` = VALUES(`animation_url`),
  `sort_order` = VALUES(`sort_order`),
  `status` = 1,
  `updated_at` = CURRENT_TIMESTAMP(3);
