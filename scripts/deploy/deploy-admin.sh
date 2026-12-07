#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib/ssh.sh
source "$ROOT/scripts/deploy/lib/ssh.sh"
# shellcheck source=lib/smoke.sh
source "$ROOT/scripts/deploy/lib/smoke.sh"

ADMIN="$ROOT/ugb-admin"
PROXY_SRC="$ROOT/server-handoff/site-minip/proxy/ugb-admin.conf"
PROXY_DST="/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb-admin.conf"
SITE_INDEX="/opt/1panel/www/sites/minip.jsxzygb.com/index"
STAMP="$(date +%Y%m%d-%H%M%S)"

echo "AUTO-DEPLOY: ugb-admin static (/ugb-admin/) stamp=$STAMP"
cd "$ADMIN"
# shellcheck source=../ci/npm-cn.sh
source "$ROOT/scripts/ci/npm-cn.sh"
if [[ ! -d node_modules ]]; then
  ugb_npm_ci
fi
npm run build
test -f dist/index.html

TGZ="$(mktemp /tmp/ugb-admin-XXXX.tgz)"
tar -czf "$TGZ" -C dist .

PUBLISH="$(mktemp /tmp/ugb-admin-publish-XXXX.sh)"
cat >"$PUBLISH" <<EOF
#!/usr/bin/env bash
# 发布顺序（#47 MAJ-02）：先校验新代理配置，再覆盖线上；任何一步失败都还原旧配置。
# 原实现先把配置写进 live include 目录再 nginx -t，校验失败就直接导致站点 502。
set -euo pipefail
RELEASE='$STAMP'
SITE_INDEX='$SITE_INDEX'
ADMIN_HOME=/opt/200gb-ssd/ugb-admin
NEW_CONF=/tmp/ugb-admin.conf.next
BACKUP_CONF=\${TMPDIR:-/tmp}/ugb-admin.conf.prev-\$RELEASE
OR=\$(docker ps --format '{{.Names}}' | grep -m1 '1Panel-openresty' || true)
restore_proxy() {
  local rc=\$?
  trap - EXIT
  if [[ \$rc -ne 0 ]]; then
    if [[ -f "\$BACKUP_CONF" ]]; then
      install -m 644 "\$BACKUP_CONF" '$PROXY_DST' || true
    else
      rm -f '$PROXY_DST' || true
    fi
    if [[ -n "\$OR" ]]; then
      docker exec "\$OR" nginx -t >/dev/null 2>&1 && docker exec "\$OR" nginx -s reload >/dev/null 2>&1 || true
    fi
    echo "publish failed (rc=\$rc) — proxy config restored" >&2
  fi
  rm -f /tmp/ugb-admin-dist.tgz /tmp/ugb-admin.conf /tmp/ugb-admin-publish.sh "\$BACKUP_CONF"
  exit \$rc
}
trap restore_proxy EXIT

mkdir -p "\$ADMIN_HOME/releases/\$RELEASE/ugb-admin" "\$SITE_INDEX"
tar -xzf /tmp/ugb-admin-dist.tgz -C "\$ADMIN_HOME/releases/\$RELEASE/ugb-admin"
ln -sfn "\$ADMIN_HOME/releases/\$RELEASE" "\$ADMIN_HOME/current"
rm -rf "\$SITE_INDEX/ugb-admin"
cp -a "\$ADMIN_HOME/current/ugb-admin" "\$SITE_INDEX/ugb-admin"

if [[ -f '$PROXY_DST' ]]; then cp -a '$PROXY_DST' "\$BACKUP_CONF"; fi
install -m 644 "\$NEW_CONF" '$PROXY_DST'
if [[ -n "\$OR" ]]; then
  # 先 nginx -t（失败则 trap 还原），通过后才 reload。
  docker exec "\$OR" nginx -t
  docker exec "\$OR" nginx -s reload
fi
CODE=\$(curl -sS -o /dev/null -w "%{http_code}" https://minip.jsxzygb.com/ugb-admin/ || true)
echo "HTTP_\$CODE"
case "\$CODE" in 200|304) exit 0 ;; *) exit 1 ;; esac
EOF
sed -i 's/\r$//' "$PUBLISH"

ugb_ssh_setup
ugb_scp "$TGZ" "${UGB_SSH_TARGET}:/tmp/ugb-admin-dist.tgz"
ugb_scp "$PROXY_SRC" "${UGB_SSH_TARGET}:/tmp/ugb-admin.conf"
ugb_scp "$PUBLISH" "${UGB_SSH_TARGET}:/tmp/ugb-admin-publish.sh"
ugb_ssh "bash /tmp/ugb-admin-publish.sh"
rm -f "$TGZ" "$PUBLISH"
ugb_http_expect "https://minip.jsxzygb.com/ugb-admin/"
echo "OK ugb-admin published release=$STAMP"
