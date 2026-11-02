# Daily dual-pool wallet reconcile skeleton (product coding plan §6.2).
# Usage: scripts\ops\reconcile-wallet.ps1 [-ConnectionEnv SERVER_HANDOFF_DSN]
param(
  [string]$MysqlContainer = "ugb-mysql",
  [string]$Database = "yougeban"
)

$ErrorActionPreference = "Stop"
Write-Host "Wallet reconcile: compare ugb_wallet totals vs last ledger after (manual DBA run on prod)."
Write-Host @"
Suggested SQL:

-- Per-user drift (welfare+paid vs diamond)
SELECT user_id, balance_welfare, balance_paid, balance_diamond,
       (balance_welfare + balance_paid) AS sum_pools
FROM ugb_wallet
WHERE balance_diamond <> balance_welfare + balance_paid
LIMIT 100;

-- Welfare pool ceiling
SELECT total, issued, frozen, register_slots_used,
       (total - frozen - issued) AS remaining
FROM ugb_welfare_pool WHERE id = 1;

-- Recent VIP gift claims
SELECT * FROM ugb_vip_tier_gift_claim ORDER BY claimed_at DESC LIMIT 20;
"@
Write-Host "Container hint: docker exec -i $MysqlContainer mysql -uroot -p $Database"
exit 0
