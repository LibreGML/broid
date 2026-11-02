CREATE TABLE IF NOT EXISTS `ugb_littlego_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `black_user_id` BIGINT NOT NULL,
  `white_user_id` BIGINT NOT NULL,
  `board` VARCHAR(81) NOT NULL DEFAULT '',
  `turn_user_id` BIGINT NOT NULL,
  `black_captures` INT NOT NULL DEFAULT 0,
  `white_captures` INT NOT NULL DEFAULT 0,
  `ko_row` INT NOT NULL DEFAULT -1,
  `ko_col` INT NOT NULL DEFAULT -1,
  `move_count` INT NOT NULL DEFAULT 0,
  `last_row` INT NOT NULL DEFAULT -1,
  `last_col` INT NOT NULL DEFAULT -1,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_littlego_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_littlego_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_mines_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `turn_user_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `state_json` MEDIUMTEXT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_mines_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_mines_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_cards_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `turn_user_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `state_json` MEDIUMTEXT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_cards_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_cards_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_fight_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `turn_user_id` BIGINT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `state_json` MEDIUMTEXT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_fight_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_fight_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_drawguess_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT NOT NULL DEFAULT 0,
  `host_user_id` BIGINT NOT NULL,
  `guest_user_id` BIGINT NOT NULL,
  `turn_user_id` BIGINT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'WAITING',
  `winner_user_id` BIGINT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `state_json` MEDIUMTEXT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_drawguess_conv` (`conversation_id`, `status`, `id`),
  KEY `idx_drawguess_pair` (`host_user_id`, `guest_user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
