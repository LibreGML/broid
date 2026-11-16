#!/usr/bin/env bash
set -euo pipefail

MID=$(docker ps -qf name=1Panel-mysql)
RID=$(docker ps -qf name=1Panel-redis)
MPASS=$(docker exec "$MID" printenv MYSQL_ROOT_PASSWORD)
RPASS=$(docker exec ugb-api printenv UGB_REDIS_PASSWORD)
DB=yougeban
HASH='$2a$10$hrjXzTiDMvx.Kj1VE8qcM.V01mNlRNPS7oVzAPfaWO0ivc1wllzjO'

echo "== set temp password user 48 =="
docker exec "$MID" mysql -uroot -p"$MPASS" "$DB" -e \
  "INSERT INTO ugb_user_password (user_id,password_hash,updated_at) VALUES (48,'$HASH',UTC_TIMESTAMP(3))
   ON DUPLICATE KEY UPDATE password_hash='$HASH', updated_at=UTC_TIMESTAMP(3);"

echo "== clear presence/cooldown =="
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:presence:user:3' >/dev/null
docker exec "$RID" redis-cli -a "$RPASS" DEL 'ugb:production:v1:vip:autoreply:3:48' >/dev/null

echo "== login 48 =="
LOGIN=$(curl -fsS -X POST 'https://minip.jsxzygb.com/ugb-api/api/auth/password/login' \
  -H 'Content-Type: application/json' \
  -d '{"phone":"18952131771","password":"TempArTest#48","device":"adb-e2e","userAgreementVersion":"2026-08-31-draft.1","privacyPolicyVersion":"2026-08-31-draft.1","clientVersion":"e2e-1"}' || true)
echo "login_raw=$LOGIN"
if [[ -z "$LOGIN" ]]; then
  LOGIN=$(curl -sS -X POST 'https://minip.jsxzygb.com/ugb-api/api/auth/password/login' \
    -H 'Content-Type: application/json' \
    -d '{"phone":"18952131771","password":"TempArTest#48","device":"adb-e2e","userAgreementVersion":"2026-08-31-draft.1","privacyPolicyVersion":"2026-08-31-draft.1","clientVersion":"e2e-1"}')
  echo "login_raw2=$LOGIN"
fi
echo "$LOGIN" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("user", d.get("data",d).get("user",{}).get("id")); print("token_len", len(d.get("data",d).get("accessToken","")))'
TOKEN=$(echo "$LOGIN" | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d.get("data",d).get("accessToken",""))')
test -n "$TOKEN"

CID=42
CLIENT="e2e-ar-$(date +%s)"
echo "== outbound 48->3 conv=$CID client=$CLIENT =="
OUT=$(curl -sS -X POST "https://minip.jsxzygb.com/ugb-api/api/conversations/$CID/messages/outbound" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d "{\"text\":\"e2e auto-reply probe $CLIENT\",\"clientMsgId\":\"$CLIENT\",\"targetUserId\":\"3\",\"type\":\"TEXT\"}")
echo "outbound_raw=$OUT"
echo "$OUT" | python3 -c 'import sys,json; d=json.load(sys.stdin); data=d.get("data",d) if isinstance(d,dict) else {}; m=(data or {}).get("message",{}) if isinstance(data,dict) else {}; print("msgId", m.get("id"), "delivery", m.get("deliveryStatus"), "env", bool((data or {}).get("envelopeJson")), "err", d.get("code"), d.get("message"))'

echo "== wait for auto-reply goroutine =="
sleep 3

echo "== logs =="
docker logs ugb-api --since 2m 2>&1 | grep -iE 'auto-reply' | tail -30 || true
docker logs ugb-api-2 --since 2m 2>&1 | grep -iE 'auto-reply' | tail -30 || true

echo "== messages in conv =="
docker exec "$MID" mysql -N -uroot -p"$MPASS" "$DB" -e \
  "SELECT id,senderId,LEFT(contentJson,100),deliveryStatus,createdAt FROM MessageRecord WHERE conversationId=$CID ORDER BY id DESC LIMIT 6;"

echo "== cooldown =="
docker exec "$RID" redis-cli -a "$RPASS" TTL 'ugb:production:v1:vip:autoreply:3:48' 2>/dev/null | tail -1
