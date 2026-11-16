#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib/ssh.sh
source "$ROOT/scripts/deploy/lib/ssh.sh"
# shellcheck source=lib/smoke.sh
source "$ROOT/scripts/deploy/lib/smoke.sh"

OFFICE="$ROOT/ugb-office"
PROXY_SRC="$ROOT/server-handoff/site-minip/proxy/ugb.conf"
PROXY_DST="/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb.conf"
APK_PROXY_SRC="$ROOT/server-handoff/site-minip/proxy/ugb-apk-download.conf"
APK_PROXY_DST="/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb-apk-download.conf"
SITE_INDEX="/opt/1panel/www/sites/minip.jsxzygb.com/index"
STAMP="$(date +%Y%m%d-%H%M%S)"

echo "AUTO-DEPLOY: ugb-office static (site root /) stamp=$STAMP"
cd "$OFFICE"
# shellcheck source=../ci/npm-cn.sh
source "$ROOT/scripts/ci/npm-cn.sh"
# Always refresh deps in CD — CI job workspace is not reused.
ugb_npm_ci
npm run build
test -f dist/index.html

TGZ="$(mktemp /tmp/ugb-office-XXXX.tgz)"
tar -czf "$TGZ" -C dist .

PUBLISH="$(mktemp /tmp/ugb-office-publish-XXXX.sh)"
cat >"$PUBLISH" <<EOF
#!/usr/bin/env bash
set -euo pipefail
RELEASE='$STAMP'
SITE_INDEX='$SITE_INDEX'
OFFICE_HOME=/opt/200gb-ssd/ugb-office
mkdir -p "\$OFFICE_HOME/releases/\$RELEASE"
tar -xzf /tmp/ugb-office-dist.tgz -C "\$OFFICE_HOME/releases/\$RELEASE"
ln -sfn "\$OFFICE_HOME/releases/\$RELEASE" "\$OFFICE_HOME/current"
mkdir -p "\$SITE_INDEX/download"
rsync -a --delete \
  --exclude 'ugb-admin' \
  --exclude 'download' \
  --exclude '404.html' \
  "\$OFFICE_HOME/current/" "\$SITE_INDEX/"
install -m 644 /tmp/ugb.conf '$PROXY_DST'
install -m 644 /tmp/ugb-apk-download.conf '$APK_PROXY_DST'
OR=\$(docker ps --format '{{.Names}}' | grep -m1 '1Panel-openresty' || true)
if [[ -n "\$OR" ]]; then
  docker exec "\$OR" nginx -t
  docker exec "\$OR" nginx -s reload
fi
rm -f /tmp/ugb-office-dist.tgz /tmp/ugb.conf /tmp/ugb-apk-download.conf /tmp/ugb-office-publish.sh
CODE=\$(curl -sS -o /dev/null -w "%{http_code}" https://minip.jsxzygb.com/ || true)
TITLE=\$(curl -sS https://minip.jsxzygb.com/ | tr -d '\n' | sed -n 's/.*<title>\([^<]*\)<\/title>.*/\1/p' | head -c 80)
echo "HTTP_\$CODE title=\$TITLE"
case "\$CODE" in 200|304) exit 0 ;; *) exit 1 ;; esac
EOF
sed -i 's/\r$//' "$PUBLISH"

ugb_ssh_setup
ugb_scp "$TGZ" "${UGB_SSH_TARGET}:/tmp/ugb-office-dist.tgz"
ugb_scp "$PROXY_SRC" "${UGB_SSH_TARGET}:/tmp/ugb.conf"
ugb_scp "$APK_PROXY_SRC" "${UGB_SSH_TARGET}:/tmp/ugb-apk-download.conf"
ugb_scp "$PUBLISH" "${UGB_SSH_TARGET}:/tmp/ugb-office-publish.sh"
ugb_ssh "bash /tmp/ugb-office-publish.sh"
rm -f "$TGZ" "$PUBLISH"
ugb_http_expect "https://minip.jsxzygb.com/"
echo "OK ugb-office published release=$STAMP"
