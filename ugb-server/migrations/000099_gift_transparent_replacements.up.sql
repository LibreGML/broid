-- Schema 99: replace sparse scenic gifts with transparent-object SVGA.
-- Keeps price slots: 520 / 1314 / 5200 (sort 7 / 9 / 11).

UPDATE `ugb_gift` SET `status` = 0, `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `gift_code` IN (
  'cupid', 'pegasus', 'dream_castle',
  'magpie_bridge', 'meteor_shower', 'crystal_shoe'
);

INSERT INTO `ugb_gift` (`gift_code`, `name`, `price_diamond`, `icon_url`, `animation_url`, `sort_order`, `status`) VALUES
  ('cookie',   '曲奇饼',   520,  'svgassets/曲奇饼.png',   'svgassets/曲奇饼.svga',            7,  1),
  ('diamond',  '钻石',     1314, 'svgassets/钻石.png',     'svgassets/钻石.svga',              9,  1),
  ('carousel', '旋转木马', 5200, 'svgassets/旋转木马.png', 'svgassets/giftxuanzhuanmuma.svga', 11, 1)
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `price_diamond` = VALUES(`price_diamond`),
  `icon_url` = VALUES(`icon_url`),
  `animation_url` = VALUES(`animation_url`),
  `sort_order` = VALUES(`sort_order`),
  `status` = 1,
  `updated_at` = CURRENT_TIMESTAMP(3);
