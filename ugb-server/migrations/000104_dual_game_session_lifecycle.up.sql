-- Dual 1v1 session lifecycle: presence + soft-close columns; abandon stale rows.

ALTER TABLE `ugb_gomoku_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

ALTER TABLE `ugb_littlego_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

ALTER TABLE `ugb_mines_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

ALTER TABLE `ugb_fight_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

ALTER TABLE `ugb_pool_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

ALTER TABLE `ugb_drawguess_game`
  ADD COLUMN `host_last_seen_at` DATETIME(3) NULL AFTER `updated_at`,
  ADD COLUMN `guest_last_seen_at` DATETIME(3) NULL AFTER `host_last_seen_at`,
  ADD COLUMN `host_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `guest_last_seen_at`,
  ADD COLUMN `guest_absent` TINYINT(1) NOT NULL DEFAULT 0 AFTER `host_absent`,
  ADD COLUMN `soft_close_at` DATETIME(3) NULL AFTER `guest_absent`;

-- Historical dirty sessions: long-idle WAITING → EXPIRED; long-idle PLAYING → ABANDONED.
UPDATE `ugb_gomoku_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_littlego_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_mines_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_fight_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_pool_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_drawguess_game` SET `status`='EXPIRED' WHERE `status`='WAITING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);

UPDATE `ugb_gomoku_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_littlego_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_mines_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_fight_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_pool_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
UPDATE `ugb_drawguess_game` SET `status`='ABANDONED' WHERE `status`='PLAYING' AND `updated_at` < (UTC_TIMESTAMP(3) - INTERVAL 7 DAY);
