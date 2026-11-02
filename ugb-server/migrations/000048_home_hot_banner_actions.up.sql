-- 精选运营三卡：补齐可点击动作说明（客户端已按 image_key 硬绑定；此处同步文案与 action 字段）。
UPDATE `ugb_home_banner`
SET `title` = '桐声', `subtitle` = '公会大厅', `action` = 'h5', `action_value` = 'guild.html'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_feature';

UPDATE `ugb_home_banner`
SET `title` = '心动配对', `subtitle` = '快速找CP', `action` = 'native', `action_value` = 'fate_match'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_match';

UPDATE `ugb_home_banner`
SET `title` = '声动语聊', `subtitle` = '创建我的房间', `action` = 'native', `action_value` = 'create_room'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_song';
