-- Ops special accounts (product §14). Idempotent via ledger biz_id.

-- 17705202222 / 15061713434: 1e8 welfare + permanent purple
INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT u.id, 100000000, 100000000, 0, 0, 0, NOW(3), NOW(3)
FROM `User` u
WHERE u.phone IN ('17705202222', '15061713434')
ON DUPLICATE KEY UPDATE
  balance_welfare = GREATEST(balance_welfare, 100000000),
  balance_diamond = GREATEST(balance_welfare, 100000000) + balance_paid,
  updated_at = NOW(3);

INSERT IGNORE INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
SELECT u.id, 'DIAMOND', 100000000, 100000000, 0, 100000000, 100000000, 0, 'OPS_WELFARE', CONCAT('SPECIAL_1E8_', u.phone), NULL, UTC_TIMESTAMP(3)
FROM `User` u
WHERE u.phone IN ('17705202222', '15061713434');

INSERT INTO ugb_vip_membership (user_id, tier, expire_at, source, created_at, updated_at)
SELECT u.id, 'PURPLE', NULL, 'OPS', NOW(3), NOW(3)
FROM `User` u
WHERE u.phone IN ('17705202222', '15061713434')
ON DUPLICATE KEY UPDATE tier = 'PURPLE', expire_at = NULL, source = 'OPS', updated_at = NOW(3);

INSERT IGNORE INTO ugb_vip_tier_gift_claim (user_id, tier, amount, order_request_id, claimed_at)
SELECT u.id, 'PURPLE', 0, 'OPS_SPECIAL', UTC_TIMESTAMP(3)
FROM `User` u
WHERE u.phone IN ('17705202222', '15061713434');

-- 18952131770: permanent purple, zero balances
INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT u.id, 0, 0, 0, 0, 0, NOW(3), NOW(3)
FROM `User` u
WHERE u.phone = '18952131770'
ON DUPLICATE KEY UPDATE
  balance_diamond = 0, balance_welfare = 0, balance_paid = 0, updated_at = NOW(3);

INSERT INTO ugb_vip_membership (user_id, tier, expire_at, source, created_at, updated_at)
SELECT u.id, 'PURPLE', NULL, 'OPS', NOW(3), NOW(3)
FROM `User` u
WHERE u.phone = '18952131770'
ON DUPLICATE KEY UPDATE tier = 'PURPLE', expire_at = NULL, source = 'OPS', updated_at = NOW(3);

INSERT IGNORE INTO ugb_vip_tier_gift_claim (user_id, tier, amount, order_request_id, claimed_at)
SELECT u.id, 'PURPLE', 0, 'OPS_SPECIAL', UTC_TIMESTAMP(3)
FROM `User` u
WHERE u.phone = '18952131770';

UPDATE ugb_welfare_pool
SET issued = issued + 200000000, updated_at = NOW(3)
WHERE id = 1 AND issued < 200000000;
