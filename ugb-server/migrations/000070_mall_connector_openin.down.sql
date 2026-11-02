-- Best-effort rollback: strip normalized openIn fields (shops remain usable via type fallback).
UPDATE `ugb_mall_shop`
SET `connector_params` = JSON_REMOVE(
  `connector_params`,
  '$.openIn',
  '$.jsBridge',
  '$.bannerText',
  '$.accentColor'
)
WHERE JSON_EXTRACT(`connector_params`, '$.openIn') IS NOT NULL
   OR JSON_EXTRACT(`connector_params`, '$.jsBridge') IS NOT NULL
   OR JSON_EXTRACT(`connector_params`, '$.bannerText') IS NOT NULL
   OR JSON_EXTRACT(`connector_params`, '$.accentColor') IS NOT NULL;
