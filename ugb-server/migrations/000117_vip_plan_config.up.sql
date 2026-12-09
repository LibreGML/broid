-- 会员定价配置：管理端可改，APP 每次进入会员中心读最新值（不再写死在代码里）。
-- 为什么落表而不是继续写死：蓝钻/红钻/金钻/紫钻的价格是运营参数，改价不该发版；
-- 一次改价必须同时影响「APP 展示」与「支付下单金额校验」，两边读同一行才可能对账一致。
CREATE TABLE IF NOT EXISTS `ugb_vip_plan` (
  `id` VARCHAR(32) NOT NULL,
  `tier` VARCHAR(16) NOT NULL,
  `name` VARCHAR(32) NOT NULL,
  `subtitle` VARCHAR(64) NOT NULL DEFAULT '',
  `days` INT NOT NULL DEFAULT 0,
  `price_fen` INT NOT NULL DEFAULT 0,
  `price_yuan` INT NOT NULL DEFAULT 0,
  `price_diamond` BIGINT NOT NULL DEFAULT 0,
  `price_u` BIGINT NOT NULL DEFAULT 0,
  `gift_u` BIGINT NOT NULL DEFAULT 0,
  `tag` VARCHAR(16) NOT NULL DEFAULT '',
  `recommend` TINYINT(1) NOT NULL DEFAULT 0,
  `sort` INT NOT NULL DEFAULT 0,
  `enabled` TINYINT(1) NOT NULL DEFAULT 1,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_vip_plan_sort_idx` (`enabled`, `sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 种子 = 改造前写死在 internal/vip allPlans() 的四档，改价前价格保持不变。
INSERT INTO `ugb_vip_plan`
  (`id`, `tier`, `name`, `subtitle`, `days`, `price_fen`, `price_yuan`, `price_diamond`, `price_u`, `gift_u`, `tag`, `recommend`, `sort`, `enabled`)
VALUES
  ('blue_7',      'BLUE',   '蓝钻', '7天会员',   7,   5800,  58,  580,  580,  580,  '尝鲜', 1, 10, 1),
  ('red_30',      'RED',    '红钻', '30天会员',  30,  9800,  98,  980,  980,  980,  '',     0, 20, 1),
  ('gold_365',    'GOLD',   '金钻', '365天会员', 365, 29800, 298, 2980, 2980, 2980, '',     0, 30, 1),
  ('purple_life', 'PURPLE', '紫钻', '终身会员',  0,   69800, 698, 6980, 6980, 6980, '永久', 0, 40, 1)
ON DUPLICATE KEY UPDATE `id` = `id`;
