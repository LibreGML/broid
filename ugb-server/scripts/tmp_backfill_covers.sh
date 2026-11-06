#!/bin/bash
set -euo pipefail
DSN=$(grep '^UGB_MYSQL_DSN=' /opt/200gb-ssd/ugb-server/.env | cut -d= -f2-)
USER=$(printf '%s' "$DSN" | sed -n 's#^\([^:]*\):.*#\1#p')
PASS=$(printf '%s' "$DSN" | sed -n 's#^[^:]*:\([^@]*\)@.*#\1#p')
DB=$(printf '%s' "$DSN" | sed -n 's#.*/\([^?]*\).*#\1#p')
docker exec 1Panel-mysql-hSHU mysql -u"$USER" -p"$PASS" "$DB" -e "
UPDATE PartyRoom SET coverUrl='/api/party/media/room-covers/room_cover_goddess_01.png' WHERE status='OPEN' AND category='GODDESS' AND (coverUrl IS NULL OR coverUrl='');
UPDATE PartyRoom SET coverUrl='/api/party/media/room-covers/room_cover_sing_01.png' WHERE status='OPEN' AND category='SING' AND (coverUrl IS NULL OR coverUrl='');
UPDATE PartyRoom SET coverUrl='/api/party/media/room-covers/room_cover_guys_01.png' WHERE status='OPEN' AND category IN ('GOD','EXPAND') AND (coverUrl IS NULL OR coverUrl='');
UPDATE PartyRoom SET coverUrl='/api/party/media/room-covers/room_cover_portrait_b.png' WHERE status='OPEN' AND category IN ('PAIPAI','CP') AND (coverUrl IS NULL OR coverUrl='');
UPDATE PartyRoom SET coverUrl='/api/party/media/room-covers/room_cover_portrait_a.png' WHERE status='OPEN' AND (coverUrl IS NULL OR coverUrl='');
SELECT id,category,LEFT(coverUrl,60) AS cover FROM PartyRoom WHERE status='OPEN' ORDER BY id DESC LIMIT 12;
"
