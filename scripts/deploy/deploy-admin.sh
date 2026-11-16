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
set -euo pipefail
RELEASE='$STAMP'
SITE_INDEX='$SITE_INDEX'
ADMIN_HOME=/opt/200gb-ssd/ugb-admin
mkdir -p "\$ADMIN_HOME/releases/\$RELEASE/ugb-admin" "\$SITE_INDEX"
tar -xzf /tmp/ugb-admin-dist.tgz -C "\$ADMIN_HOME/releases/\$RELEASE/ugb-admin"
ln -sfn "\$ADMIN_HOME/releases/\$RELEASE" "\$ADMIN_HOME/current"
rm -rf "\$SITE_INDEX/ugb-admin"
cp -a "\$ADMIN_HOME/current/ugb-admin" "\$SITE_INDEX/ugb-admin"
install -m 644 /tmp/ugb-admin.conf '$PROXY_DST'
OR=\$(docker ps --format '{{.Names}}' | grep -m1 '1Panel-openresty' || true)
if [[ -n "\$OR" ]]; then
  docker exec "\$OR" nginx -t
  docker exec "\$OR" nginx -s reload
fi
rm -f /tmp/ugb-admin-dist.tgz /tmp/ugb-admin.conf /tmp/ugb-admin-publish.sh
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
