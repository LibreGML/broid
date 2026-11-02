-- 皇冠礼物：展示价与扣款价统一为 99999 U币（服务端 ugb_gift.price_diamond 权威计价）。
INSERT INTO `ugb_gift` (`gift_code`, `name`, `price_diamond`, `icon_url`, `animation_url`, `sort_order`, `status`)
VALUES ('crown', '皇冠', 99999, '', '', 8, 1)
ON DUPLICATE KEY UPDATE
  `name` = '皇冠',
  `price_diamond` = 99999,
  `status` = 1,
  `updated_at` = CURRENT_TIMESTAMP(3);
