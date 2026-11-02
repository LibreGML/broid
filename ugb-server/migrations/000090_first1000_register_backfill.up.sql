-- Backfill first-1000 register welfare (+1000) for accounts that never received REGISTER_BONUS.
-- Idempotent via REGISTER_BONUS_W_{user_id} and OPS_SLOT_MARK MIGRATION_090_FIRST1000_BACKFILL.

-- Target set: earliest 1000 users by id, with neither legacy REGISTER_BONUS (>=1000 total)
-- nor welfare REGISTER_BONUS (delta_welfare >= 1000).
SET @need_count := (
  SELECT COUNT(1) FROM (
    SELECT u.id
    FROM (SELECT id FROM `User` ORDER BY id ASC LIMIT 1000) u
    LEFT JOIN (
      SELECT user_id, SUM(delta) AS bonus_sum, SUM(delta_welfare) AS bonus_w
      FROM ugb_asset_ledger
      WHERE currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS'
      GROUP BY user_id
    ) b ON b.user_id = u.id
    WHERE COALESCE(b.bonus_sum, 0) < 1000
      AND COALESCE(b.bonus_w, 0) < 1000
  ) t
);

INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT u.id, 0, 0, 0, 0, 0, NOW(3), NOW(3)
FROM (SELECT id FROM `User` ORDER BY id ASC LIMIT 1000) u
LEFT JOIN (
  SELECT user_id, SUM(delta) AS bonus_sum, SUM(delta_welfare) AS bonus_w
  FROM ugb_asset_ledger
  WHERE currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS'
  GROUP BY user_id
) b ON b.user_id = u.id
WHERE COALESCE(b.bonus_sum, 0) < 1000
  AND COALESCE(b.bonus_w, 0) < 1000
ON DUPLICATE KEY UPDATE user_id = VALUES(user_id);

INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 1000, 1000, 0,
       COALESCE(w.balance_diamond, 0) + 1000,
       COALESCE(w.balance_welfare, 0) + 1000,
       COALESCE(w.balance_paid, 0),
       'REGISTER_BONUS', CONCAT('REGISTER_BONUS_W_', u.id), NULL, UTC_TIMESTAMP(3)
FROM (SELECT id FROM `User` ORDER BY id ASC LIMIT 1000) u
INNER JOIN ugb_wallet w ON w.user_id = u.id
LEFT JOIN (
  SELECT user_id, SUM(delta) AS bonus_sum, SUM(delta_welfare) AS bonus_w
  FROM ugb_asset_ledger
  WHERE currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS'
  GROUP BY user_id
) b ON b.user_id = u.id
WHERE COALESCE(b.bonus_sum, 0) < 1000
  AND COALESCE(b.bonus_w, 0) < 1000
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger l
    WHERE l.user_id = u.id AND l.currency = 'DIAMOND'
      AND l.biz_type = 'REGISTER_BONUS' AND l.delta_welfare >= 1000
  );

UPDATE ugb_wallet w
INNER JOIN ugb_asset_ledger l
  ON l.user_id = w.user_id
 AND l.biz_type = 'REGISTER_BONUS'
 AND l.biz_id = CONCAT('REGISTER_BONUS_W_', w.user_id)
 AND l.delta_welfare >= 1000
INNER JOIN (
  SELECT id FROM `User` ORDER BY id ASC LIMIT 1000
) u ON u.id = w.user_id
SET w.balance_welfare = w.balance_welfare + 1000,
    w.balance_diamond = w.balance_diamond + 1000,
    w.updated_at = NOW(3)
WHERE w.balance_welfare = l.balance_welfare_after - 1000
  AND w.balance_diamond = l.balance_after - 1000;

UPDATE ugb_welfare_pool
SET register_slots_used = LEAST(1000, register_slots_used + COALESCE(@need_count, 0)),
    issued = issued + 1000 * COALESCE(@need_count, 0),
    updated_at = NOW(3)
WHERE id = 1
  AND COALESCE(@need_count, 0) > 0
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger
    WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_090_FIRST1000_BACKFILL'
  );

INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 0, 0, 0,
       COALESCE(w.balance_diamond, 0), COALESCE(w.balance_welfare, 0), COALESCE(w.balance_paid, 0),
       'OPS_SLOT_MARK', 'MIGRATION_090_FIRST1000_BACKFILL', NULL, UTC_TIMESTAMP(3)
FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id = u.id
WHERE u.id = (SELECT id FROM `User` ORDER BY id ASC LIMIT 1)
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger
    WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_090_FIRST1000_BACKFILL'
  )
LIMIT 1;
