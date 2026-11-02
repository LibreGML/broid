UPDATE `ugb_home_banner`
SET `title` = '公会', `subtitle` = '一起组队开黑', `action` = 'h5', `action_value` = 'guild.html'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_feature';

UPDATE `ugb_home_banner`
SET `title` = '随缘匹配', `subtitle` = '遇见有缘人', `action` = 'native', `action_value` = 'fate_match'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_match';

UPDATE `ugb_home_banner`
SET `title` = '创建房间', `subtitle` = '开一间语聊房', `action` = 'native', `action_value` = 'create_room'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_song';
