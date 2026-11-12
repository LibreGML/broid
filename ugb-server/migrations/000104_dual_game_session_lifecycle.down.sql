ALTER TABLE `ugb_gomoku_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;

ALTER TABLE `ugb_littlego_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;

ALTER TABLE `ugb_mines_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;

ALTER TABLE `ugb_fight_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;

ALTER TABLE `ugb_pool_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;

ALTER TABLE `ugb_drawguess_game`
  DROP COLUMN `host_last_seen_at`,
  DROP COLUMN `guest_last_seen_at`,
  DROP COLUMN `host_absent`,
  DROP COLUMN `guest_absent`,
  DROP COLUMN `soft_close_at`;
