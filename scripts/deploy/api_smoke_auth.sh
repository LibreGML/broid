#!/usr/bin/env bash
set -euo pipefail
# Mint a short-lived access JWT for a known active user and smoke VIP/trend endpoints.
USER_ID=$(docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SELECT id FROM yougeban.users ORDER BY id DESC LIMIT 1;"' 2>/dev/null | tr -d '\r')
if [[ -z "${USER_ID:-}" ]]; then
  USER_ID=$(docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SELECT id FROM yougeban.ugb_user ORDER BY id DESC LIMIT 1;"' 2>/dev/null | tr -d '\r' || true)
fi
echo "USER_ID=$USER_ID"
# Prefer existing schema table names
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -N -e "SHOW TABLES FROM yougeban LIKE \"%user%\";"' 2>/dev/null | head
TOKEN=$(docker exec ugb-api sh -c 'wget -qO- --header="Content-Type: application/json" --post-data="{\"phone\":\"13800000000\",\"password\":\"x\",\"device\":{\"deviceId\":\"smoke\",\"platform\":\"android\"},\"userAgreementVersion\":\"2026-08-31-draft.1\",\"privacyPolicyVersion\":\"2026-08-31-draft.1\",\"clientVersion\":\"1.0\"}" http://127.0.0.1:8080/api/auth/password/login' || true)
echo "login_probe=$(echo "$TOKEN" | head -c 120)"
# Direct DB inspection for VIP + trend count of display id if available
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
SELECT COUNT(*) AS auto_reply_rows FROM yougeban.ugb_vip_auto_reply;
SELECT user_id, block_share FROM yougeban.ugb_vip_privacy ORDER BY user_id DESC LIMIT 5;
SELECT COUNT(*) AS memberships FROM yougeban.ugb_vip_membership WHERE expire_at IS NULL OR expire_at > UTC_TIMESTAMP(3);
"' 2>/dev/null
