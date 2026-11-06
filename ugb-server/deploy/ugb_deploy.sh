#!/usr/bin/env bash
# Run from a verified release staging directory. Never copies application secrets.
set -Eeuo pipefail
umask 077
# shellcheck source=/dev/null
SOURCE_DIR=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
if [[ -f "$SOURCE_DIR/ugb-paths.sh" ]]; then
  # shellcheck disable=SC1091
  . "$SOURCE_DIR/ugb-paths.sh"
elif [[ -f /opt/200gb-ssd/ugb-server/deploy/ugb-paths.sh ]]; then
  # shellcheck disable=SC1091
  . /opt/200gb-ssd/ugb-server/deploy/ugb-paths.sh
fi
if declare -F ugb_resolve_home >/dev/null 2>&1; then
  RUN="$(ugb_resolve_home "${UGB_DEPLOY_RUN:-}")"
else
  RUN="${UGB_DEPLOY_RUN:-/opt/200gb-ssd/ugb-server}"
fi
export UGB_HOME="$RUN"
PROXY=${UGB_DEPLOY_PROXY:-/opt/1panel/www/sites/minip.jsxzygb.com/proxy/ugb-api.conf}
if [[ -z "${UGB_DEPLOY_OPENRESTY:-}" ]]; then
  OPENRESTY=$(docker ps --format '{{.Names}}' | grep -m1 '^1Panel-openresty' || true)
  OPENRESTY=${OPENRESTY:-1Panel-openresty-4mS7}
else
  OPENRESTY=$UGB_DEPLOY_OPENRESTY
fi
ENTRYPOINT=${UGB_DEPLOY_ENTRYPOINT:-$RUN/deploy/ugb_deploy.sh}
PUBLIC_READY=${UGB_DEPLOY_PUBLIC_READY:-https://minip.jsxzygb.com/ugb-api/ready}
RELEASES="$RUN/releases"
mkdir -p "$RELEASES"
exec 9>"$RUN/.deploy.lock"
flock -n 9 || { echo 'Another UGB deployment is running' >&2; exit 1; }
log(){ printf '[ugb-deploy] %s\n' "$*"; }
log "RUN=$RUN UGB_HOME=$UGB_HOME"
valid_id(){ [[ "$1" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$ && "$1" != *..* ]]; }
atomic(){ printf '%s\n' "$2" > "$1.tmp" && mv -f "$1.tmp" "$1"; }
public_ready(){ curl -fsS --max-time 10 "$PUBLIC_READY" | python3 -c 'import json,sys; d=json.load(sys.stdin); sys.exit(0 if d.get("data",{}).get("status")=="ready" else 1)'; }
wait_ready(){
  local body
  for _ in $(seq 1 40); do
    body=$(curl -fsS --max-time 3 http://127.0.0.1:8080/ready 2>/dev/null || true)
    if python3 -c 'import json,sys; d=json.load(sys.stdin); sys.exit(0 if d.get("data",{}).get("status")=="ready" else 1)' <<<"$body" 2>/dev/null; then return 0; fi
    sleep 3
  done
  return 1
}
running_api_image(){
  # Prefer Go replica labels (ugb-api). Pre-migration single container is still ugb-server.
  local img
  img=$(docker inspect --format '{{.Image}}' ugb-api 2>/dev/null || true)
  img=$(printf '%s' "$img" | tr -d '\r\n')
  if [[ -n "$img" ]]; then printf '%s' "$img"; return 0; fi
  img=$(docker inspect --format '{{.Image}}' ugb-server 2>/dev/null || true)
  img=$(printf '%s' "$img" | tr -d '\r\n')
  printf '%s' "$img"
}
set_image(){
  python3 - "$RUN/.env" "$1" <<'PY'
import os,sys
from pathlib import Path
p=Path(sys.argv[1]); lines=p.read_text().splitlines()
lines=[line for line in lines if not line.startswith('UGB_IMAGE=')]
tmp=p.with_name('.env.deploy-tmp')
with tmp.open('w') as f:
    os.chmod(tmp,0o600); f.write('\n'.join(lines+['UGB_IMAGE='+sys.argv[2]])+'\n')
os.replace(tmp,p)
PY
}
compose_up(){ (cd "$RUN" && UGB_HOME="$RUN" UGB_IMAGE="$1" docker compose up -d api api2 lb); }
label(){
  local value
  value=$(docker image inspect --format "{{ index .Config.Labels \"com.ugb.schema.$2\" }}" "$1") || return 1
  if [[ "$value" =~ ^[0-9]+$ ]]; then printf '%s' "$value"; else printf '72'; fi
}
compatible(){
  local min max schema
  min=$(cat "$1/schema-min") && max=$(cat "$1/schema-max") && schema=$(cat "$RUN/.schema-version") || return 1
  [[ "$min" =~ ^[0-9]+$ && "$max" =~ ^[0-9]+$ && "$schema" =~ ^[0-9]+$ ]] && (( schema >= min && schema <= max ))
}
protocol_compatible(){
  local floor version
  # Once optimistic retry is enabled, fallback must understand its bound intent.
  if [[ -f "$RUN/.chat-protocol-floor" ]]; then
    floor=$(cat "$RUN/.chat-protocol-floor") || return 1
    version=$(docker image inspect --format '{{ index .Config.Labels "com.ugb.chat.protocol" }}' "$1") || return 1
    [[ "$floor" =~ ^[0-9]+$ && "$version" =~ ^[0-9]+$ ]] && (( version >= floor )) || return 1
  fi
  if [[ -f "$RUN/.client-protocol-floor" ]]; then
    floor=$(cat "$RUN/.client-protocol-floor") || return 1
    version=$(docker image inspect --format '{{ index .Config.Labels "com.ugb.client.protocol" }}' "$1") || return 1
    [[ "$floor" =~ ^[0-9]+$ && "$version" =~ ^[0-9]+$ ]] && (( version >= floor )) || return 1
  fi
  if [[ -f "$RUN/.asset-protocol-floor" ]]; then
    floor=$(cat "$RUN/.asset-protocol-floor") || return 1
    version=$(docker image inspect --format '{{ index .Config.Labels "com.ugb.asset.protocol" }}' "$1") || return 1
    [[ "$floor" =~ ^[0-9]+$ && "$version" =~ ^[0-9]+$ ]] && (( version >= floor )) || return 1
  fi
  [[ -f "$RUN/.auth-protocol-floor" ]] || return 0
  floor=$(cat "$RUN/.auth-protocol-floor") || return 1
  version=$(docker image inspect --format '{{ index .Config.Labels "com.ugb.auth.protocol" }}' "$1") || return 1
  [[ "$floor" =~ ^[0-9]+$ && "$version" =~ ^[0-9]+$ ]] && (( version >= floor ))
}
restore(){
  local target="$1" dir image
  valid_id "$target" || { log 'Invalid rollback release'; return 1; }
  dir="$RELEASES/$target"
  [[ -f "$dir/image" && -f "$dir/docker-compose.yml" && ( -f "$dir/proxy.conf" || -f "$dir/proxy-absent" ) ]] || { log 'Rollback release is incomplete'; return 1; }
  compatible "$dir" || { log 'Rollback schema is incompatible'; return 1; }
  image=$(cat "$dir/image") || return 1
  docker image inspect "$image" >/dev/null || return 1
  protocol_compatible "$image" || { log 'Rollback security protocol is incompatible'; return 1; }
  install -m 0600 "$dir/docker-compose.yml" "$RUN/docker-compose.yml" || return 1
  if [[ -f "$dir/lb.conf" ]]; then install -m 0644 "$dir/lb.conf" "$RUN/lb.conf" || return 1; fi
  if [[ -f "$dir/nginx-main.conf" ]]; then install -m 0644 "$dir/nginx-main.conf" "$RUN/nginx-main.conf" || return 1; fi
  set_image "$image" || return 1
  compose_up "$image" || return 1
  wait_ready || { log 'Rollback API readiness failed'; return 1; }
  if [[ -f "$dir/proxy.conf" ]]; then install -m 0644 "$dir/proxy.conf" "$PROXY" || return 1
  elif [[ -f "$dir/proxy-absent" ]]; then rm -f "$PROXY" || return 1
  else log 'Rollback proxy snapshot is missing'; return 1; fi
  docker exec "$OPENRESTY" nginx -t || return 1
  docker exec "$OPENRESTY" nginx -s reload || return 1
  public_ready || { log 'Rollback public readiness failed'; return 1; }
  log "Rollback restored $target"
}
if [[ "${1:-}" == --rollback ]]; then
  current=$(cat "$RUN/.current-release" 2>/dev/null || true)
  target=${2:-$(cat "$RUN/.previous-release" 2>/dev/null || true)}
  [[ -n "$target" && "$target" != "$current" ]] || { log 'No different previous release is available'; exit 1; }
  if ! restore "$target"; then log 'ROLLBACK_FAILED'; exit 1; fi
  if [[ -n "$current" ]]; then atomic "$RUN/.previous-release" "$current"; fi
  atomic "$RUN/.current-release" "$target"
  atomic "$RUN/.last-good-image" "$(cat "$RELEASES/$target/image")"
  exit 0
fi
[[ "${1:-}" == --release && -n "${2:-}" ]] || { echo 'Usage: --release ID | --rollback [ID]' >&2; exit 1; }
id=$2
valid_id "$id" || { log 'Invalid release ID'; exit 1; }
STAGE="$RELEASES/$id/staging"
[[ "$PWD" == "$STAGE" && -f "$RUN/.env" && -f "$RUN/docker-compose.yml" ]] || { log 'Existing UGB runtime and verified staging are required'; exit 1; }
sha256sum -c SHA256SUMS
# Metadata is data, not sourced shell code.
read_meta(){ sed -n "s/^$1=//p" metadata; }
[[ "$(read_meta release)" == "$id" ]] || exit 1
target=$(read_meta schema_target); min=$(read_meta schema_min); max=$(read_meta schema_max)
source_min=$(read_meta schema_source_min)
[[ "$target" =~ ^[0-9]+$ && "$min" =~ ^[0-9]+$ && "$max" =~ ^[0-9]+$ && "$source_min" =~ ^[0-9]+$ ]] || exit 1
(( source_min <= target && min <= target && target <= max )) || exit 1
release="$RELEASES/$id"
[[ ! -e "$release/image" ]] || { log 'Release already used'; exit 1; }
old_image=$(running_api_image)
bootstrap=0
if [[ -z "$old_image" ]]; then
  # Fresh host / disaster reinstall: no running API to roll back to.
  log 'WARN: no running API image — disaster/first-boot bootstrap'
  bootstrap=1
fi
if [[ "$bootstrap" != 1 ]]; then
  protocol_compatible "$old_image" || { log 'Running image violates authentication rollback floor'; exit 1; }
  old_max=$(label "$old_image" max)
  # An additive migration must leave the rollback image able to start.
  # Recovery: if a prior attempt already applied `target` in MySQL while the
  # running image max still lags, allow a catch-up publish (target == max).
  if (( target > old_max )); then
    if (( target == max )); then
      log "WARN: target $target > running max $old_max — catch-up deploy (DB may already be at target)"
    else
      log 'Publish a compatible rollback baseline before advancing schema'
      exit 1
    fi
  fi
  if [[ ! -f "$RUN/.schema-version" ]]; then atomic "$RUN/.schema-version" "$(label "$old_image" target)"; fi
else
  if [[ ! -f "$RUN/.schema-version" ]]; then atomic "$RUN/.schema-version" "$target"; fi
fi
schema=$(cat "$RUN/.schema-version")
[[ "$schema" =~ ^[0-9]+$ ]] && (( schema <= target && schema >= source_min )) || { log 'Refusing migration downgrade or unsupported source schema'; exit 1; }
base="base-$id"; backup="$RELEASES/$base"
mkdir "$backup"
if [[ "$bootstrap" == 1 ]]; then
  printf 'BOOTSTRAP\n' > "$backup/image"
  printf '%s\n' "$min" > "$backup/schema-min"
  printf '%s\n' "$max" > "$backup/schema-max"
  touch "$backup/proxy-absent"
else
  printf '%s\n' "$old_image" > "$backup/image"
  label "$old_image" min > "$backup/schema-min"
  label "$old_image" max > "$backup/schema-max"
  if [[ -f "$PROXY" ]]; then cp "$PROXY" "$backup/proxy.conf"; else touch "$backup/proxy-absent"; fi
fi
cp "$RUN/docker-compose.yml" "$backup/docker-compose.yml"
if [[ -f "$RUN/lb.conf" ]]; then cp "$RUN/lb.conf" "$backup/lb.conf"; fi
if [[ -f "$RUN/nginx-main.conf" ]]; then cp "$RUN/nginx-main.conf" "$backup/nginx-main.conf"; fi
if [[ ! -f "$RUN/.current-release" ]]; then atomic "$RUN/.current-release" "$base"; fi
changed=0
failure(){
  local code=$? line=$1
  trap - ERR
  log "Deployment failed at line $line"
  if [[ "$changed" == 1 ]]; then
    if restore "$base"; then
      if ! atomic "$RUN/.current-release" "$base" || ! atomic "$RUN/.last-good-image" "$old_image" || ! atomic "$release/status" ROLLED_BACK; then
        log 'ROLLBACK_FAILED: could not persist restored release pointers'
      fi
    else atomic "$release/status" ROLLBACK_FAILED; log 'ROLLBACK_FAILED: preserve deployment state for recovery'; fi
  else atomic "$release/status" FAILED_BEFORE_SWITCH; fi
  exit "$code"
}
trap 'failure $LINENO' ERR
atomic "$release/status" BUILDING
mkdir "$release/src"
python3 - "$release/src" <<'PY'
import sys,tarfile
from pathlib import PurePosixPath
allowed={'go.mod','go.sum','.dockerignore','cmd','internal','migrations','assets'}
with tarfile.open('ugb-server.tgz','r:gz') as archive:
    for m in archive.getmembers():
        p=PurePosixPath(m.name)
        if p.is_absolute() or '..' in p.parts or not p.parts or p.parts[0] not in allowed or not (m.isfile() or m.isdir()):
            raise SystemExit('Unsafe archive member: '+m.name)
        if any(s.startswith('.env') or s=='certs' or s.startswith(('id_rsa','id_ed25519')) for s in p.parts) or p.suffix.lower() in {'.key','.pem','.p12','.pfx','.crt','.cer'}:
            raise SystemExit('Credential archive member: '+m.name)
    archive.extractall(sys.argv[1])
PY
image="ugb-server:$id"
docker build --build-arg "SCHEMA_MIN=$min" --build-arg "SCHEMA_MAX=$max" --build-arg "SCHEMA_TARGET=$target" -f Dockerfile.ugb -t "$image" "$release/src"
docker image inspect --format '{{.Id}}' "$image" > "$release/image"
protocol_compatible "$image" || { log 'Candidate authentication protocol is incompatible'; exit 1; }
# Publish and validate an asset-compatible baseline with activation off first.
# A durable database marker keeps v3 active when reverting its environment flag.
asset_activation=$(python3 - "$RUN/.env" <<'PY'
import re,shlex,sys
from pathlib import Path
value='false'
for line in Path(sys.argv[1]).read_text().splitlines():
    match=re.match(r'^\s*(?:export\s+)?UGB_SECURITY_ASSETS_V3\s*=\s*(.*)$',line)
    if match:
        parts=shlex.split(match.group(1),comments=True,posix=True)
        if len(parts)>1: raise SystemExit('Invalid asset activation configuration')
        value=(parts[0] if parts else '').lower()
if value in ('1','t','true'): print('true')
elif value in ('','0','f','false'): print('false')
else: raise SystemExit('Invalid asset activation configuration')
PY
) || { log 'Cannot validate asset activation configuration'; exit 1; }
if [[ "$asset_activation" == true ]]; then
  if [[ "$bootstrap" == 1 ]]; then
    log 'WARN: bootstrap — seeding asset-protocol-floor without prior rollback image'
    atomic "$RUN/.asset-protocol-floor" 1
  else
    asset_version=$(docker image inspect --format '{{ index .Config.Labels "com.ugb.asset.protocol" }}' "$old_image")
    [[ "$asset_version" =~ ^[0-9]+$ ]] && (( asset_version >= 1 )) || { log 'Publish an asset-compatible rollback baseline before activation'; exit 1; }
    atomic "$RUN/.asset-protocol-floor" 1
  fi
  protocol_compatible "$image" || { log 'Candidate asset protocol is incompatible'; exit 1; }
fi
printf '%s\n' "$min" > "$release/schema-min"; printf '%s\n' "$max" > "$release/schema-max"
cp docker-compose.yml "$release/docker-compose.yml"; cp ugb-api.conf "$release/proxy.conf"; cp lb.conf "$release/lb.conf"
if [[ -f nginx-main.conf ]]; then cp nginx-main.conf "$release/nginx-main.conf"; fi
(cd "$RUN" && UGB_IMAGE="$image" docker compose -f "$STAGE/docker-compose.yml" --project-directory "$RUN" config --quiet)
atomic "$release/status" MIGRATING
(cd "$RUN" && UGB_IMAGE="$image" docker compose -f "$STAGE/docker-compose.yml" --project-directory "$RUN" --profile tools run --rm migrate)
atomic "$RUN/.schema-version" "$target"
atomic "$release/status" SWITCHING
changed=1
install -m 0600 docker-compose.yml "$RUN/docker-compose.yml"
install -m 0644 lb.conf "$RUN/lb.conf"
if [[ -f nginx-main.conf ]]; then install -m 0644 nginx-main.conf "$RUN/nginx-main.conf"; fi
set_image "$image"
compose_up "$image"
wait_ready
install -m 0644 ugb-api.conf "$PROXY"
docker exec "$OPENRESTY" nginx -t
docker exec "$OPENRESTY" nginx -s reload
# Public probe validates the route after reloading OpenResty.
public_ready
mkdir -p "$RUN/deploy"
if [[ -f "$STAGE/ugb-paths.sh" ]]; then
  install -m 0644 "$STAGE/ugb-paths.sh" "$RUN/deploy/ugb-paths.sh"
fi
install -m 0755 "$STAGE/ugb_deploy.sh" "$ENTRYPOINT.tmp"
mv -f "$ENTRYPOINT.tmp" "$ENTRYPOINT"
atomic "$RUN/.previous-release" "$base"
atomic "$RUN/.current-release" "$id"
atomic "$RUN/.last-good-image" "$(cat "$release/image")"
atomic "$release/status" COMMITTED
trap - ERR
log "Deployed $id"
