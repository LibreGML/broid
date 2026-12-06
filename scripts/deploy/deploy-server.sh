#!/usr/bin/env bash
# Linux equivalent of deploy-server.ps1 / ugb-server/deploy/deploy.ps1
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib/ssh.sh
source "$ROOT/scripts/deploy/lib/ssh.sh"
# shellcheck source=lib/smoke.sh
source "$ROOT/scripts/deploy/lib/smoke.sh"

PACKAGE_ONLY=0
ROLLBACK_ON_FAIL=1
while [[ $# -gt 0 ]]; do
  case "$1" in
    --package-only) PACKAGE_ONLY=1; shift ;;
    --no-rollback) ROLLBACK_ON_FAIL=0; shift ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

SERVER_ROOT="$ROOT/ugb-server"
DEPLOY_DIR="$SERVER_ROOT/deploy"
# xxd 不是所有最小化 runner/容器都带（Debian slim 镜像就没有）；改用 od + tr 生成同样的 8 位十六进制。
RELEASE="$(date +%Y%m%d-%H%M%S)-$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n' | head -c 8)"
STAGE="$SERVER_ROOT/bin/releases/$RELEASE"
mkdir -p "$STAGE"

echo "AUTO-DEPLOY: ugb-server release=$RELEASE"

# Schema constants from embed.go
embed="$SERVER_ROOT/migrations/embed.go"
read_const() {
  local name="$1"
  local v
  v="$(sed -n "s/.*${name}[[:space:]]*uint[[:space:]]*=[[:space:]]*\\([0-9][0-9]*\\).*/\\1/p" "$embed" | head -n1)"
  [[ -n "$v" ]] || { echo "Missing schema constant: $name" >&2; exit 1; }
  echo "$v"
}
SCHEMA_TARGET="$(read_const LatestVersion)"
SCHEMA_SOURCE_MIN="$(read_const MinMigrationVersion)"
SCHEMA_MIN="$(read_const MinRuntimeVersion)"
SCHEMA_MAX="$(read_const MaxRuntimeVersion)"

ARCHIVE="$STAGE/ugb-server.tgz"
tar -czf "$ARCHIVE" \
  --exclude='.env' --exclude='.env.*' --exclude='certs' --exclude='bin' --exclude='*/bin' \
  --exclude='*.exe' --exclude='*.pem' --exclude='*.key' --exclude='*.p12' --exclude='*.pfx' \
  --exclude='*.crt' --exclude='*.cer' --exclude='id_rsa*' --exclude='id_ed25519*' \
  -C "$SERVER_ROOT" go.mod go.sum cmd internal migrations assets .dockerignore

# Forbid dangerous archive members
while IFS= read -r member; do
  [[ -z "$member" ]] && continue
  case "$member" in
    go.mod|go.sum|.dockerignore|cmd/*|internal/*|migrations/*|assets/*) ;;
    *) echo "Forbidden archive member: $member" >&2; exit 1 ;;
  esac
  if echo "$member" | grep -Eq '(^|/)\.\.(/|$)|(^|/)\.env|(^|/)certs(/|$)|(^|/)bin(/|$)|id_rsa|id_ed25519|\.(exe|pem|key|p12|pfx|crt|cer)$'; then
    echo "Forbidden archive member: $member" >&2
    exit 1
  fi
done < <(tar -tzf "$ARCHIVE")

for f in Dockerfile.ugb docker-compose.yml lb.conf nginx-main.conf ugb-api.conf ugb_deploy.sh ugb-paths.sh; do
  # normalize LF
  sed 's/\r$//' "$DEPLOY_DIR/$f" >"$STAGE/$f"
done

cat >"$STAGE/metadata" <<EOF
release=$RELEASE
schema_target=$SCHEMA_TARGET
schema_source_min=$SCHEMA_SOURCE_MIN
schema_min=$SCHEMA_MIN
schema_max=$SCHEMA_MAX
EOF

(
  cd "$STAGE"
  sha256sum ugb-server.tgz Dockerfile.ugb docker-compose.yml lb.conf nginx-main.conf ugb-api.conf ugb_deploy.sh ugb-paths.sh metadata >SHA256SUMS
)

echo "Release package: $STAGE"
if [[ "$PACKAGE_ONLY" -eq 1 ]]; then
  exit 0
fi

ugb_ssh_setup
REMOTE="/opt/200gb-ssd/ugb-server/releases/$RELEASE/staging"
ugb_ssh "umask 077; mkdir -p '$REMOTE'"

payload=(ugb-server.tgz Dockerfile.ugb docker-compose.yml lb.conf nginx-main.conf ugb-api.conf ugb_deploy.sh ugb-paths.sh metadata SHA256SUMS)
for f in "${payload[@]}"; do
  ugb_scp "$STAGE/$f" "${UGB_SSH_TARGET}:$REMOTE/$f"
done

# 远程命令用退出码区分阶段：3=预检失败（校验和/发布包不完整）、1=部署失败、255=SSH/网络。
# 只有「确认已开始并失败」的部署才回滚（#47 MAJ-03）：锁繁忙、网络失败、预检失败
# 都可能发生在健康版本上，自动回滚会把它们降级。分开退出码，不猜。
REMOTE_CMD="cd '$REMOTE' || exit 3
sha256sum -c SHA256SUMS >/dev/null || exit 3
bash ./ugb_deploy.sh --release '$RELEASE'"

rc=0
attempts=0
while :; do
  attempts=$((attempts + 1))
  set +e
  out="$(ugb_ssh "$REMOTE_CMD" 2>&1)"
  rc=$?
  set -e
  echo "$out"
  if [[ $rc -eq 0 ]]; then
    break
  fi
  if [[ $rc -eq 255 ]]; then
    echo "SSH/网络失败（exit=255）：未确认部署开始，不自动回滚" >&2
    exit 5
  fi
  if [[ $rc -eq 3 ]]; then
    echo "远程预检失败（校验和/发布包不完整）：未执行部署，不自动回滚" >&2
    exit 3
  fi
  if echo "$out" | grep -qiE 'deploy\.lock|Another UGB deployment is running|lock.*busy|already running'; then
    if [[ $attempts -ge 5 ]]; then
      echo "远程部署锁持续繁忙：未执行切换，不回滚健康版本（exit=4）" >&2
      exit 4
    fi
    echo "Remote deploy lock busy (attempt $attempts/5); sleeping..." >&2
    sleep $((attempts * 20))
    continue
  fi
  break
done

if [[ $rc -ne 0 ]]; then
  echo "Remote deployment failed (exit=$rc)" >&2
  if [[ "$ROLLBACK_ON_FAIL" -eq 1 ]]; then
    echo "Attempting rollback of the failed deploy..." >&2
    ugb_ssh "bash /opt/200gb-ssd/ugb-server/deploy/ugb_deploy.sh --rollback" || true
  fi
  exit $rc
fi

ugb_ready_check "https://minip.jsxzygb.com/ugb-api"
echo "OK ugb-server deployed release=$RELEASE"
echo "release_id=$RELEASE"
