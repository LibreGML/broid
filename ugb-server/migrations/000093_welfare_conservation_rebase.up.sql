-- Schema 93: rebuild welfare balances to the fixed 5亿 plan + conservation.
-- Plan (§5 / §14):
--   total=500_000_000, frozen=298_000_000 (locked remainder after full allocation)
--   first 1000 users × 1000 = 1_000_000
--   17705202222 / 15061713434 each 100_001_000 (1亿 + 注册1000)
--   company test budget 1_000_000 sits in available (not pre-credited)
--   18952131770: welfare=1000, paid=0
-- Invariant after rebase: issued == SUM(ugb_wallet.balance_welfare)

-- Idempotent marker
SET @already := (
  SELECT COUNT(1) FROM ugb_asset_ledger
  WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_093_WELFARE_REBASE'
);

-- Ensure every user has a wallet row
INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT u.id, 0, 0, 0, 0, 0, NOW(3), NOW(3)
FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id = u.id
WHERE w.user_id IS NULL
  AND @already = 0;

-- Snapshot prior welfare for audit ledgers
DROP TEMPORARY TABLE IF EXISTS tmp_welfare_rebase_093;
CREATE TEMPORARY TABLE tmp_welfare_rebase_093 AS
SELECT w.user_id,
       w.balance_welfare AS old_welfare,
       w.balance_paid AS old_paid,
       w.balance_diamond AS old_diamond
FROM ugb_wallet w
WHERE @already = 0;

-- Zero all welfare; keep paid (cash) except §14 phone cleared below
UPDATE ugb_wallet
SET balance_welfare = 0,
    balance_diamond = balance_paid,
    updated_at = NOW(3)
WHERE @already = 0;

-- §14: 18952131770 葛墨林 — paid cleared; register 1000 applied with first-1000 below
UPDATE ugb_wallet w
INNER JOIN `User` u ON u.id = w.user_id AND u.phone = '18952131770'
SET w.balance_paid = 0,
    w.balance_diamond = 0,
    w.updated_at = NOW(3)
WHERE @already = 0;

-- First 1000 registrants (by id, inclusive): exactly 1000 welfare
UPDATE ugb_wallet w
INNER JOIN (
  SELECT id FROM `User` ORDER BY id ASC LIMIT 1000
) u ON u.id = w.user_id
SET w.balance_welfare = 1000,
    w.balance_diamond = w.balance_paid + 1000,
    w.updated_at = NOW(3)
WHERE @already = 0;

-- Special ops phones: 1亿 + 注册1000 = 100_001_000 welfare each
UPDATE ugb_wallet w
INNER JOIN `User` u ON u.id = w.user_id
  AND u.phone IN ('17705202222', '15061713434')
SET w.balance_welfare = 100001000,
    w.balance_diamond = w.balance_paid + 100001000,
    w.updated_at = NOW(3)
WHERE @already = 0;

-- Ensure REGISTER_BONUS ledger markers (delta_welfare>=1000) so EnsureRegisterWelfareBonus won't re-grant
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 1000, 1000, 0,
       w.balance_diamond, w.balance_welfare, w.balance_paid,
       'REGISTER_BONUS', CONCAT('REGISTER_BONUS_W_', u.id), NULL, UTC_TIMESTAMP(3)
FROM (
  SELECT id FROM `User` ORDER BY id ASC LIMIT 1000
) u
INNER JOIN ugb_wallet w ON w.user_id = u.id
WHERE @already = 0
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger l
    WHERE l.user_id = u.id AND l.currency = 'DIAMOND'
      AND l.biz_type = 'REGISTER_BONUS' AND l.delta_welfare >= 1000
  );

-- Ensure OPS_WELFARE markers for specials (idempotent; amount already in wallet)
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 0, 0, 0,
       w.balance_diamond, w.balance_welfare, w.balance_paid,
       'OPS_WELFARE', CONCAT('SPECIAL_1E8_', u.phone), NULL, UTC_TIMESTAMP(3)
FROM `User` u
INNER JOIN ugb_wallet w ON w.user_id = u.id
WHERE @already = 0
  AND u.phone IN ('17705202222', '15061713434')
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger l
    WHERE l.user_id = u.id AND l.currency = 'DIAMOND'
      AND l.biz_type = 'OPS_WELFARE' AND l.biz_id = CONCAT('SPECIAL_1E8_', u.phone)
  );

-- Sync pool counters to absolute truth
SET @sum_w := (SELECT COALESCE(SUM(balance_welfare), 0) FROM ugb_wallet);
SET @slots := (
  SELECT COUNT(1) FROM (
    SELECT id FROM `User` ORDER BY id ASC LIMIT 1000
  ) t
);

UPDATE ugb_welfare_pool
SET total = 500000000,
    frozen = 298000000,
    issued = @sum_w,
    register_slots_used = LEAST(1000, @slots),
    updated_at = NOW(3)
WHERE id = 1
  AND @already = 0;

-- Per-user audit: absolute rebase deltas
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT w.user_id, 'DIAMOND',
       (w.balance_diamond - COALESCE(s.old_diamond, 0)),
       (w.balance_welfare - COALESCE(s.old_welfare, 0)),
       (w.balance_paid - COALESCE(s.old_paid, 0)),
       w.balance_diamond, w.balance_welfare, w.balance_paid,
       'OPS_REBASE', CONCAT('MIGRATION_093_U_', w.user_id), NULL, UTC_TIMESTAMP(3)
FROM ugb_wallet w
LEFT JOIN tmp_welfare_rebase_093 s ON s.user_id = w.user_id
WHERE @already = 0
  AND (
    w.balance_welfare <> COALESCE(s.old_welfare, 0)
    OR w.balance_paid <> COALESCE(s.old_paid, 0)
    OR w.balance_diamond <> COALESCE(s.old_diamond, 0)
  );

-- Marker row (user_id = earliest user)
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 0, 0, 0,
       COALESCE(w.balance_diamond, 0), COALESCE(w.balance_welfare, 0), COALESCE(w.balance_paid, 0),
       'OPS_SLOT_MARK', 'MIGRATION_093_WELFARE_REBASE', NULL, UTC_TIMESTAMP(3)
FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id = u.id
WHERE u.id = (SELECT id FROM `User` ORDER BY id ASC LIMIT 1)
  AND @already = 0
  AND NOT EXISTS (
    SELECT 1 FROM ugb_asset_ledger
    WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_093_WELFARE_REBASE'
  )
LIMIT 1;

DROP TEMPORARY TABLE IF EXISTS tmp_welfare_rebase_093;
