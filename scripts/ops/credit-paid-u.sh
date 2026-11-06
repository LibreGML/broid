#!/usr/bin/env bash
# Usage: credit-paid-u.sh <phone> <amount> [biz_id]
set -euo pipefail
PHONE="${1:?phone}"
AMT="${2:?amount}"
BIZ="${3:-OPS_ADJ_PAID_$(date +%Y%m%d%H%M%S)_$$}"
ENV_FILE=/opt/200gb-ssd/ugb-server/.env
DSN=$(awk -F= '/^UGB_MYSQL_DSN=/{sub(/^UGB_MYSQL_DSN=/,""); print; exit}' "$ENV_FILE" | tr -d '\r' | sed 's/^"//;s/"$//')
user=$(printf '%s' "$DSN" | sed -n 's#^\([^:]*\):.*#\1#p')
pass=$(printf '%s' "$DSN" | sed -n 's#^[^:]*:\([^@]*\)@.*#\1#p')
db=$(printf '%s' "$DSN" | sed -n 's#^[^/]*/\([^?]*\).*#\1#p')
docker exec -i 1Panel-mysql-hSHU mysql -u"$user" -p"$pass" "$db" --default-character-set=utf8mb4 <<SQL
SET @uid := (SELECT id FROM \`User\` WHERE phone = '${PHONE}' LIMIT 1);
SELECT IFNULL(@uid, 0) AS resolved_uid;
SELECT IF(@uid IS NULL OR @uid = 0, 1/0, 0);
START TRANSACTION;
INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
SELECT @uid, 0, 0, 0, 0, 0, NOW(3), NOW(3)
WHERE NOT EXISTS (SELECT 1 FROM ugb_wallet WHERE user_id = @uid);
SELECT balance_welfare, balance_paid, balance_diamond INTO @w, @p, @d
  FROM ugb_wallet WHERE user_id = @uid FOR UPDATE;
UPDATE ugb_wallet
  SET balance_paid = balance_paid + ${AMT},
      balance_diamond = balance_diamond + ${AMT},
      total_charged = total_charged + ${AMT},
      updated_at = NOW(3)
  WHERE user_id = @uid;
INSERT INTO ugb_asset_ledger
  (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, created_at)
VALUES
  (@uid, 'DIAMOND', ${AMT}, 0, ${AMT}, @w + @p + ${AMT}, @w, @p + ${AMT}, 'OPS_ADJUST', '${BIZ}', UTC_TIMESTAMP(3));
SELECT @uid AS user_id, balance_welfare, balance_paid, balance_diamond FROM ugb_wallet WHERE user_id = @uid;
COMMIT;
SQL
echo "OK phone=${PHONE} amount=${AMT} biz=${BIZ}"
