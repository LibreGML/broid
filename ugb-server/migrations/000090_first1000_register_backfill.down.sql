-- Soft reverse: remove OPS mark only. Wallet credits are intentionally not clawed back.
DELETE FROM ugb_asset_ledger
WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_090_FIRST1000_BACKFILL';
