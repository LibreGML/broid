-- 104 ALTER bumped updated_at via ON UPDATE; re-clean open dual sessions by created_at.

UPDATE `ugb_gomoku_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);
UPDATE `ugb_littlego_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);
UPDATE `ugb_mines_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);
UPDATE `ugb_fight_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);
UPDATE `ugb_pool_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);
UPDATE `ugb_drawguess_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 HOUR);

UPDATE `ugb_gomoku_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
UPDATE `ugb_littlego_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
UPDATE `ugb_mines_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
UPDATE `ugb_fight_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
UPDATE `ugb_pool_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
UPDATE `ugb_drawguess_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 1 DAY)
    AND `host_last_seen_at` IS NULL AND `guest_last_seen_at` IS NULL;
