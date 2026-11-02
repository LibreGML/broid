-- Fate daily: paid unlock for unlimited matches (5 U-coin / Shanghai day).
ALTER TABLE ugb_fate_daily
  ADD COLUMN unlimited_unlocked TINYINT(1) NOT NULL DEFAULT 0 AFTER daily_limit;
