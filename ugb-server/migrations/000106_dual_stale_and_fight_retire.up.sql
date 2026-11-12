-- Force-close stale dual sessions (incl. ALTER-bumped updated_at / presence-revived rows).
-- Retire open fight (标枪) sessions — game removed from 一起玩.

UPDATE `ugb_gomoku_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_littlego_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_mines_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_pool_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_drawguess_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);

UPDATE `ugb_gomoku_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_littlego_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_mines_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_pool_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);
UPDATE `ugb_drawguess_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status`='PLAYING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 30 MINUTE);

-- 标枪已下架：所有未终态对局一律中止
UPDATE `ugb_fight_game` SET `status`='ABANDONED', `soft_close_at`=NULL
  WHERE `status` IN ('WAITING', 'PLAYING');
