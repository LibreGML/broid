-- Data-driven connector params: openIn / jsBridge / bannerText / accentColor.
-- Client opens shops only via these primitives; new shops/types need no App update.

UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(
  COALESCE(`connector_params`, CAST('{}' AS JSON)),
  '$.openIn', 'NATIVE_SHELF',
  '$.jsBridge', 'mall_wallet',
  '$.accentColor', COALESCE(NULLIF(`theme_color`, ''), '#C77BFF')
)
WHERE `connector_type` = 'NATIVE_SHELF'
  AND (JSON_EXTRACT(`connector_params`, '$.openIn') IS NULL
       OR JSON_UNQUOTE(JSON_EXTRACT(`connector_params`, '$.openIn')) = '');

UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(
  COALESCE(`connector_params`, CAST('{}' AS JSON)),
  '$.openIn', 'SHELL_WEBVIEW',
  '$.jsBridge', 'none',
  '$.bannerText', IF(`kind` = 'DEMO', '演示品牌馆，非真实交易', COALESCE(JSON_UNQUOTE(JSON_EXTRACT(`connector_params`, '$.bannerText')), '')),
  '$.accentColor', COALESCE(NULLIF(`theme_color`, ''), '#C77BFF')
)
WHERE `connector_type` IN ('PLATFORM_H5', 'EXTERNAL_H5')
  AND (JSON_EXTRACT(`connector_params`, '$.openIn') IS NULL
       OR JSON_UNQUOTE(JSON_EXTRACT(`connector_params`, '$.openIn')) = '');

UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(
  COALESCE(`connector_params`, CAST('{}' AS JSON)),
  '$.openIn', 'SYSTEM_BROWSER',
  '$.jsBridge', 'none'
)
WHERE `connector_type` = 'EXTERNAL_BROWSER'
  AND (JSON_EXTRACT(`connector_params`, '$.openIn') IS NULL
       OR JSON_UNQUOTE(JSON_EXTRACT(`connector_params`, '$.openIn')) = '');

UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(
  COALESCE(`connector_params`, CAST('{}' AS JSON)),
  '$.openIn', 'NONE',
  '$.jsBridge', 'none'
)
WHERE `connector_type` = 'NONE'
  AND (JSON_EXTRACT(`connector_params`, '$.openIn') IS NULL
       OR JSON_UNQUOTE(JSON_EXTRACT(`connector_params`, '$.openIn')) = '');

-- Demo shops: ensure banner + accent from theme for cover gradient (no client demo_* codes).
UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_SET(
  COALESCE(`connector_params`, CAST('{}' AS JSON)),
  '$.bannerText', '演示品牌馆，非真实交易',
  '$.accentColor', COALESCE(NULLIF(`theme_color`, ''), '#C77BFF')
)
WHERE `kind` = 'DEMO'
  AND `deleted_at` IS NULL;
