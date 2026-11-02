CREATE TABLE IF NOT EXISTS `ugb_gomoku_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `black_user_id` BIGINT NOT NULL,
  `white_user_id` BIGINT NOT NULL,
  `board` VARCHAR(256) NOT NULL DEFAULT '',
  `turn_user_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `last_row` INT NOT NULL DEFAULT -1,
  `last_col` INT NOT NULL DEFAULT -1,
  `move_count` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_gomoku_conv` (`conversation_id`, `id`),
  KEY `idx_gomoku_black` (`black_user_id`, `id`),
  KEY `idx_gomoku_white` (`white_user_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
