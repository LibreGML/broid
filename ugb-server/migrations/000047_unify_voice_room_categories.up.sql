-- 语聊房统一：只保留女神/男神分类作标签筛选；其余分类停用并把存量房间迁入。
-- PartyCategory / PartyRoom 为共享业务表，仅更新约定业务列，不改表结构。

UPDATE `PartyRoom`
SET `category` = 'GOD', `updatedAt` = UTC_TIMESTAMP(3)
WHERE UPPER(`category`) IN ('EXPAND', 'EXTENSION', 'KUOLIE', 'BOY', 'MALE', 'GOD_BOY');

UPDATE `PartyRoom`
SET `category` = 'GODDESS', `updatedAt` = UTC_TIMESTAMP(3)
WHERE UPPER(`category`) NOT IN ('GODDESS', 'GOD');

INSERT INTO `PartyCategory` (`id`, `label`, `visual`, `tone`, `sortOrder`, `enabled`, `createdAt`, `updatedAt`)
VALUES
  ('GODDESS', '女神', '', '', 20, 1, UTC_TIMESTAMP(3), UTC_TIMESTAMP(3)),
  ('GOD', '男神', '', '', 30, 1, UTC_TIMESTAMP(3), UTC_TIMESTAMP(3))
ON DUPLICATE KEY UPDATE
  `label` = VALUES(`label`),
  `enabled` = 1,
  `sortOrder` = VALUES(`sortOrder`),
  `updatedAt` = UTC_TIMESTAMP(3);

UPDATE `PartyCategory`
SET `enabled` = 1, `label` = '女神', `sortOrder` = 20, `updatedAt` = UTC_TIMESTAMP(3)
WHERE `id` = 'GODDESS';

UPDATE `PartyCategory`
SET `enabled` = 1, `label` = '男神', `sortOrder` = 30, `updatedAt` = UTC_TIMESTAMP(3)
WHERE `id` = 'GOD';

UPDATE `PartyCategory`
SET `enabled` = 0, `updatedAt` = UTC_TIMESTAMP(3)
WHERE `id` NOT IN ('GODDESS', 'GOD');

UPDATE `ugb_home_banner`
SET `title` = '声动语聊', `subtitle` = '热门房间等你来'
WHERE `slot` = 'home_hot' AND `image_key` = 'home_hot_song';
