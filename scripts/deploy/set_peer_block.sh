#!/usr/bin/env bash
set -euo pipefail
# Enable block_share for all active VIP users so C2C peers observing them get FLAG_SECURE.
docker exec 1Panel-mysql-DAti sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "
INSERT INTO yougeban.ugb_vip_privacy (user_id, hide_online, hide_popularity, allow_view_fans, block_share)
SELECT user_id, 0, 0, 0, 1 FROM yougeban.ugb_vip_membership
 WHERE expire_at IS NULL OR expire_at > UTC_TIMESTAMP(3)
ON DUPLICATE KEY UPDATE block_share=1;
SELECT u.id, u.nickname, p.block_share
  FROM yougeban.user u
  JOIN yougeban.ugb_vip_privacy p ON p.user_id=u.id
 WHERE p.block_share=1
 LIMIT 20;
"' 2>/dev/null
