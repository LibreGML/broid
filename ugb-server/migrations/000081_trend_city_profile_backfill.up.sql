-- 旧动态无 city：用作者资料城市回填（与发帖 GPS 失败回退一致），便于同城 Tab 筛到。
-- 仅补 NULL/空串；已有定位城不改。后缀「市」去掉以对齐 SanitizeTrendCity/NormalizeCity。
UPDATE `ugb_trend` AS t
INNER JOIN `User` AS u ON u.id = t.user_id
SET t.city = CASE
  WHEN RIGHT(TRIM(u.city), 1) = '市' AND CHAR_LENGTH(TRIM(u.city)) > 1
    THEN LEFT(TRIM(u.city), CHAR_LENGTH(TRIM(u.city)) - 1)
  ELSE TRIM(u.city)
END
WHERE (t.city IS NULL OR TRIM(t.city) = '')
  AND u.city IS NOT NULL
  AND TRIM(u.city) <> '';
