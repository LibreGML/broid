-- Rollback CUCU-aligned categories (best-effort; does not restore room titles).
UPDATE `PartyCategory` SET `enabled`=1, `updatedAt`=UTC_TIMESTAMP(3)
WHERE `id` IN ('CITY_WALK','EXHIBITION','MUSIC','CHAT');

UPDATE `PartyCategory` SET `enabled`=0, `updatedAt`=UTC_TIMESTAMP(3)
WHERE `id` IN ('SING','GODDESS','PAIPAI','GOD','EXPAND');
