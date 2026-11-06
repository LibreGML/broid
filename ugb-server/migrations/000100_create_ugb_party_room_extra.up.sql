-- 语聊房扩展：壁纸与 PartyRoom.coverUrl（头像/封面）分离；禁改 Nest PartyRoom 表结构。
CREATE TABLE IF NOT EXISTS `ugb_party_room_extra` (
  `room_id` BIGINT NOT NULL,
  `wallpaper_url` VARCHAR(500) NULL,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
