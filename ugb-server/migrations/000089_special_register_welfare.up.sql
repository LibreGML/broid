-- Special §14 phones also count in first-1000 register grants (+1000 welfare each).
-- Idempotent via REGISTER_BONUS_W_{user_id} ledger rows.

INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT u.id, 0, 0, 0, 0, 0, NOW(3), NOW(3)
FROM `User` u
WHERE u.phone IN ('17705202222', '15061713434', '18952131770')
ON DUPLICATE KEY UPDATE user_id = VALUES(user_id);

-- Insert ledger first (predicted after-balances); skip if welfare REGISTER_BONUS already present.
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 1000, 1000, 0,
       COALESCE(w.balance_diamond, 0) + 1000,
       COALESCE(w.balance_welfare, 0) + 1000,
       COALESCE(w.balance_paid, 0),
       'REGISTER_BONUS', CONCAT('REGISTER_BONUS_W_', u.id), NULL, UTC_TIMESTAMP(3)
FROM `User` u
INNER JOIN ugb_wallet w ON w.user_id = u.id
WHERE u.phone IN ('17705202222', '15061713434', '18952131770')
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger l
    WHERE l.user_id = u.id AND l.currency = 'DIAMOND'
      AND l.biz_type = 'REGISTER_BONUS' AND l.delta_welfare >= 1000
  );

-- Apply wallet credit only when ledger after-balance is still ahead of wallet (first apply).
UPDATE ugb_wallet w
INNER JOIN `User` u ON u.id = w.user_id
INNER JOIN ugb_asset_ledger l
  ON l.user_id = u.id
 AND l.biz_type = 'REGISTER_BONUS'
 AND l.biz_id = CONCAT('REGISTER_BONUS_W_', u.id)
 AND l.delta_welfare >= 1000
SET w.balance_welfare = w.balance_welfare + 1000,
    w.balance_diamond = w.balance_diamond + 1000,
    w.updated_at = NOW(3)
WHERE u.phone IN ('17705202222', '15061713434', '18952131770')
  AND w.balance_welfare = l.balance_welfare_after - 1000
  AND w.balance_diamond = l.balance_after - 1000;

-- Account first-1000 slots + issued once.
UPDATE ugb_welfare_pool
SET register_slots_used = LEAST(1000, register_slots_used + (
      SELECT COUNT(1) FROM `User` u
      WHERE u.phone IN ('17705202222', '15061713434', '18952131770')
        AND EXISTS (
          SELECT 1 FROM ugb_asset_ledger l
          WHERE l.user_id = u.id AND l.biz_type = 'REGISTER_BONUS'
            AND l.biz_id = CONCAT('REGISTER_BONUS_W_', u.id) AND l.delta_welfare >= 1000
        )
    )),
    issued = issued + 1000 * (
      SELECT COUNT(1) FROM `User` u
      WHERE u.phone IN ('17705202222', '15061713434', '18952131770')
        AND EXISTS (
          SELECT 1 FROM ugb_asset_ledger l
          WHERE l.user_id = u.id AND l.biz_type = 'REGISTER_BONUS'
            AND l.biz_id = CONCAT('REGISTER_BONUS_W_', u.id) AND l.delta_welfare >= 1000
        )
    ),
    updated_at = NOW(3)
WHERE id = 1
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger
    WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_089_SPECIAL_REGISTER'
  );

INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 0, 0, 0,
       COALESCE(w.balance_diamond, 0), COALESCE(w.balance_welfare, 0), COALESCE(w.balance_paid, 0),
       'OPS_SLOT_MARK', 'MIGRATION_089_SPECIAL_REGISTER', NULL, UTC_TIMESTAMP(3)
FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id = u.id
WHERE u.phone = '18952131770'
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger
    WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_089_SPECIAL_REGISTER'
  )
LIMIT 1;
