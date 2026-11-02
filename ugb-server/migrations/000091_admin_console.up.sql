-- Web admin console: staff accounts, audit trail, moderation queues, CS config, party bans.

CREATE TABLE IF NOT EXISTS `ugb_admin_user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `display_name` VARCHAR(128) NOT NULL DEFAULT '',
  `roles` JSON NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
  `mfa_secret` VARCHAR(255) NULL,
  `last_login_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_admin_user_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_admin_audit` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `actor_id` BIGINT NOT NULL DEFAULT 0,
  `actor_name` VARCHAR(128) NOT NULL DEFAULT '',
  `action` VARCHAR(64) NOT NULL,
  `target` VARCHAR(255) NOT NULL DEFAULT '',
  `detail` TEXT NULL,
  `ip` VARCHAR(64) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_admin_audit_created` (`created_at`),
  KEY `ugb_admin_audit_actor` (`actor_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_media_audit` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `media_id` BIGINT NULL,
  `user_id` BIGINT NOT NULL DEFAULT 0,
  `biz` VARCHAR(32) NOT NULL DEFAULT '',
  `url` TEXT NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  `suggestion` VARCHAR(255) NOT NULL DEFAULT '',
  `decided_by` BIGINT NULL,
  `decided_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_media_audit_status` (`status`, `created_at`),
  KEY `ugb_media_audit_user` (`user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_report` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `reporter_id` BIGINT NOT NULL,
  `target_user_id` BIGINT NOT NULL,
  `reason` VARCHAR(255) NOT NULL DEFAULT '',
  `detail` TEXT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'OPEN',
  `handled_by` BIGINT NULL,
  `handled_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_report_status` (`status`, `created_at`),
  KEY `ugb_report_target` (`target_user_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_sensitive_word` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `word` VARCHAR(128) NOT NULL,
  `level` TINYINT NOT NULL DEFAULT 1,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_sensitive_word_word` (`word`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_cs_config` (
  `id` TINYINT NOT NULL PRIMARY KEY DEFAULT 1,
  `hours_json` JSON NOT NULL,
  `ai_enabled` TINYINT NOT NULL DEFAULT 0,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_party_room_ban` (
  `room_id` BIGINT NOT NULL,
  `reason` VARCHAR(255) NOT NULL DEFAULT '',
  `banned_by` BIGINT NOT NULL DEFAULT 0,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO `ugb_admin_user`
  (`username`, `password_hash`, `display_name`, `roles`, `status`)
VALUES
  ('admin', '$2a$10$Lw4RzNiTvd9bEbrmDH7Lne6e4xIf84w/AaZBmS.847scFGda21Oce', '超级管理员', CAST('["super_admin"]' AS JSON), 'ACTIVE');

INSERT INTO `ugb_cs_config` (`id`, `hours_json`, `ai_enabled`)
VALUES (1, CAST('{"timezone":"Asia/Shanghai","slots":[{"dow":1,"start":"09:00","end":"22:00"}]}' AS JSON), 0)
ON DUPLICATE KEY UPDATE id = id;
