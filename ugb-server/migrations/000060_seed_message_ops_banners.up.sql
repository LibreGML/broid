-- Message tab ops cards (slot=message_ops). Clients resolve image_key to bundled assets.
INSERT INTO `ugb_home_banner` (`slot`, `title`, `subtitle`, `image_key`, `action`, `action_value`, `sort_order`, `status`)
SELECT 'message_ops', '活动中心', '限时福利进行中', 'home_hot_feature', 'web', 'ugb://activity', 10, 1
WHERE NOT EXISTS (
  SELECT 1 FROM `ugb_home_banner` WHERE `slot` = 'message_ops' AND `title` = '活动中心'
);
INSERT INTO `ugb_home_banner` (`slot`, `title`, `subtitle`, `image_key`, `action`, `action_value`, `sort_order`, `status`)
SELECT 'message_ops', '官方公告', '平台最新通知', 'home_hot_match', 'notice', '', 20, 1
WHERE NOT EXISTS (
  SELECT 1 FROM `ugb_home_banner` WHERE `slot` = 'message_ops' AND `title` = '官方公告'
);
INSERT INTO `ugb_home_banner` (`slot`, `title`, `subtitle`, `image_key`, `action`, `action_value`, `sort_order`, `status`)
SELECT 'message_ops', '安全中心', '保护你的账号安全', 'home_hot_song', 'web', 'ugb://safe', 30, 1
WHERE NOT EXISTS (
  SELECT 1 FROM `ugb_home_banner` WHERE `slot` = 'message_ops' AND `title` = '安全中心'
);
