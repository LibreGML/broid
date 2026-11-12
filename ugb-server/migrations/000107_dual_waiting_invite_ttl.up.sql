-- Align batch WAITING expiry with InviteTTL (10m). Migration 106 used 30m.
UPDATE `ugb_gomoku_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
UPDATE `ugb_littlego_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
UPDATE `ugb_mines_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
UPDATE `ugb_pool_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
UPDATE `ugb_drawguess_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
UPDATE `ugb_fight_game` SET `status`='EXPIRED', `soft_close_at`=NULL
  WHERE `status`='WAITING' AND `created_at` < (UTC_TIMESTAMP(3) - INTERVAL 10 MINUTE);
