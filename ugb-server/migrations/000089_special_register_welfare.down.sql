-- Non-destructive: leave credited welfare in place; only clear the migration mark.
DELETE FROM ugb_asset_ledger
WHERE biz_type = 'OPS_SLOT_MARK' AND biz_id = 'MIGRATION_089_SPECIAL_REGISTER';
