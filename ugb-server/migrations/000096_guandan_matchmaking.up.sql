-- 掼蛋真·2v2 + 通用匹配骨架（docs/specs/guandan-2v2.md §6 · ADR 0007）。仅新建 ugb_ 表。
CREATE TABLE IF NOT EXISTS `ugb_match_queue_lock` (
  `game_type` VARCHAR(16) NOT NULL,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`game_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO `ugb_match_queue_lock` (`game_type`) VALUES ('GUANDAN'), ('FIGHT');

CREATE TABLE IF NOT EXISTS `ugb_match_ticket` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `game_type` VARCHAR(16) NOT NULL,
  `mode` VARCHAR(16) NOT NULL,
  `party_id` BIGINT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'QUEUED',
  `game_id` BIGINT NULL,
  `last_seen_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_match_ticket_queue` (`game_type`, `status`, `mode`, `id`),
  KEY `idx_match_ticket_user` (`user_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_match_party` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `game_type` VARCHAR(16) NOT NULL,
  `leader_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'OPEN',
  `game_id` BIGINT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_match_party_leader` (`leader_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_match_party_member` (
  `party_id` BIGINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'INVITED',
  `ready` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`party_id`, `user_id`),
  KEY `idx_match_party_member_user` (`user_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_match_room` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(8) NOT NULL,
  `game_type` VARCHAR(16) NOT NULL,
  `host_id` BIGINT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'OPEN',
  `game_id` BIGINT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_match_room_code` (`code`, `status`),
  KEY `idx_match_room_host` (`host_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_match_room_seat` (
  `room_id` BIGINT NOT NULL,
  `seat` TINYINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `ready` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`room_id`, `seat`),
  UNIQUE KEY `uk_match_room_seat_user` (`room_id`, `user_id`),
  KEY `idx_match_room_seat_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_guandan_game` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `match_ref` VARCHAR(32) NOT NULL DEFAULT '',
  `level_rank` INT NOT NULL DEFAULT 2,
  `status` VARCHAR(16) NOT NULL DEFAULT 'READY',
  `winner_team` TINYINT NULL,
  `state_json` MEDIUMTEXT NULL,
  `version` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_guandan_game_status` (`status`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_guandan_player` (
  `game_id` BIGINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `seat` TINYINT NOT NULL,
  `team` TINYINT NOT NULL,
  `hand_count` INT NOT NULL DEFAULT 0,
  `active` TINYINT(1) NOT NULL DEFAULT 1,
  PRIMARY KEY (`game_id`, `seat`),
  UNIQUE KEY `uk_guandan_player_user` (`game_id`, `user_id`),
  KEY `idx_guandan_player_active` (`user_id`, `active`, `game_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
