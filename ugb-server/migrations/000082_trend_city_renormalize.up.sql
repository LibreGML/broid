-- Re-normalize ugb_trend.city with the same suffix order as geo.NormalizeCity,
-- then clear labels that would fail SanitizeTrendCity (digits/markup/oversize).
-- Idempotent; GPS-accurate short names are unchanged.

UPDATE `ugb_trend`
SET `city` = TRIM(`city`)
WHERE `city` IS NOT NULL;

UPDATE `ugb_trend`
SET `city` = CASE
  WHEN `city` LIKE '%特别行政区' AND CHAR_LENGTH(`city`) > 5
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 5)
  WHEN `city` LIKE '%壮族自治区' AND CHAR_LENGTH(`city`) > 5
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 5)
  WHEN `city` LIKE '%回族自治区' AND CHAR_LENGTH(`city`) > 5
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 5)
  WHEN `city` LIKE '%维吾尔自治区' AND CHAR_LENGTH(`city`) > 6
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 6)
  WHEN `city` LIKE '%自治区' AND CHAR_LENGTH(`city`) > 3
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 3)
  WHEN `city` LIKE '%市' AND CHAR_LENGTH(`city`) > 1
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 1)
  WHEN `city` LIKE '%地区' AND CHAR_LENGTH(`city`) > 2
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 2)
  WHEN `city` LIKE '%盟' AND CHAR_LENGTH(`city`) > 1
    THEN LEFT(`city`, CHAR_LENGTH(`city`) - 1)
  ELSE `city`
END
WHERE `city` IS NOT NULL AND TRIM(`city`) <> '';

UPDATE `ugb_trend`
SET `city` = NULL
WHERE `city` IS NOT NULL
  AND (
    TRIM(`city`) = ''
    OR CHAR_LENGTH(`city`) > 32
    OR `city` REGEXP '[0-9<>&\"''/#\\\\]'
  );
