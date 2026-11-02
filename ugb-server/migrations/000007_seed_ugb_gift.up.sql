-- Seed the starter gift catalog. Icons/animations stay empty until UGB-owned
-- media is uploaded (wemogu assets are forbidden). ON DUPLICATE keeps the
-- migration idempotent for replayed environments.
INSERT INTO `ugb_gift` (`gift_code`, `name`, `price_diamond`, `icon_url`, `animation_url`, `sort_order`, `status`) VALUES
  ('rose',   '玫瑰',   1,   '', '', 1, 1),
  ('heart',  '爱心',   10,  '', '', 2, 1),
  ('cake',   '蛋糕',   30,  '', '', 3, 1),
  ('rocket', '火箭',   100, '', '', 4, 1)
ON DUPLICATE KEY UPDATE `name` = VALUES(`name`), `price_diamond` = VALUES(`price_diamond`), `sort_order` = VALUES(`sort_order`);
