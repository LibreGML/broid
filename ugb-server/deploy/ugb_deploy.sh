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
# Rolling deploy knobs (override via env on the host / CI SSH session).
DRAIN_SEC="${UGB_ROLL_DRAIN_SEC:-15}"
REPLICA_READY_TRIES="${UGB_ROLL_READY_TRIES:-60}"
[[ "$DRAIN_SEC" =~ ^[0-9]+$ ]] && (( DRAIN_SEC >= 3 && DRAIN_SEC <= 120 )) || DRAIN_SEC=15
[[ "$REPLICA_READY_TRIES" =~ ^[0-9]+$ ]] && (( REPLICA_READY_TRIES >= 10 && REPLICA_READY_TRIES <= 180 )) || REPLICA_READY_TRIES=60

compose_up(){ (cd "$RUN" && UGB_HOME="$RUN" UGB_IMAGE="$1" docker compose up -d api api2 lb); }
# Recreate one API service without touching its peer or the LB (--no-deps).
compose_up_service(){ (cd "$RUN" && UGB_HOME="$RUN" UGB_IMAGE="$1" docker compose up -d --no-deps --force-recreate "$2"); }

dual_topology(){
  docker inspect ugb-api >/dev/null 2>&1 \
    && docker inspect ugb-api-2 >/dev/null 2>&1 \
    && docker inspect ugb-server >/dev/null 2>&1
}

# Render runtime lb.conf. Args: api_state api2_state — each "up" or "down".
# Never mark both down (would black-hole traffic).
render_lb_conf(){
  local api_st="${1:-up}" api2_st="${2:-up}" api_flag="" api2_flag=""
  [[ "$api_st" == "down" ]] && api_flag=" down"
  [[ "$api2_st" == "down" ]] && api2_flag=" down"
  if [[ -n "$api_flag" && -n "$api2_flag" ]]; then
    log 'Refusing to mark both upstream peers down'
    return 1
  fi
  cat > "$RUN/lb.conf" <<EOF
upstream ugb_api_upstream {
    # Use container_name DNS only — service name "api" collides with Nest on 1panel-network.
    # max_fails/fail_timeout: briefly skip a peer that is restarting during rolling deploys.
    server ugb-api:8080${api_flag} max_fails=2 fail_timeout=5s;
    server ugb-api-2:8080${api2_flag} max_fails=2 fail_timeout=5s;
    keepalive 2048;
    keepalive_requests 10000;
}

map \$uri \$ugb_presence_upgrade {
    default "";
    /api/ugb/presence/stream \$http_upgrade;
}

map \$ugb_presence_upgrade \$ugb_presence_connection {
    default upgrade;
    "" "";
}

server {
    listen 80;
    server_name _;
    client_max_body_size 65m;

    location / {
        proxy_pass http://ugb_api_upstream;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$ugb_presence_upgrade;
        proxy_set_header Connection \$ugb_presence_connection;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_set_header X-Request-ID \$http_x_request_id;
        proxy_connect_timeout 3s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
        proxy_next_upstream error timeout http_502 http_503;
        proxy_next_upstream_tries 2;
        proxy_next_upstream_timeout 5s;
    }
}
EOF
}

lb_reload(){
  docker exec ugb-server nginx -t >/dev/null
  docker exec ugb-server nginx -s reload
}

container_ready(){
  local name="$1" body
  docker exec "$name" wget -q -O - "http://127.0.0.1:8080/ready" 2>/dev/null \
    | python3 -c 'import json,sys; d=json.load(sys.stdin); sys.exit(0 if d.get("data",{}).get("status")=="ready" else 1)' 2>/dev/null
}

wait_container_ready(){
  local name="$1" i
  for i in $(seq 1 "$REPLICA_READY_TRIES"); do
    if container_ready "$name"; then return 0; fi
    sleep 2
  done
  log "Replica $name failed readiness within ${REPLICA_READY_TRIES} tries"
  return 1
}

# Restore both peers into upstream (best-effort) after a failed drain/roll step.
lb_restore_both(){
  render_lb_conf up up || true
  lb_reload || true
}

# Drain one peer from upstream, recreate it on $image, then re-attach.
# Args: image compose_service container peer_container drain_api_state drain_api2_state
roll_replica(){
  local image="$1" service="$2" container="$3" peer="$4" drain_api="$5" drain_api2="$6"
  log "Roll begin: $container (peer=$peer drain=${drain_api}/${drain_api2} drain_sec=$DRAIN_SEC)"
  container_ready "$peer" || { log "Peer $peer not ready — refusing to drain $container"; return 1; }
  wait_ready || { log 'LB not ready before drain — abort'; return 1; }

  render_lb_conf "$drain_api" "$drain_api2" || return 1
  lb_reload || { lb_restore_both; return 1; }
  # Traffic must still succeed via the peer alone.
  if ! wait_ready; then
    log "LB not ready after draining $container — restoring dual upstream"
    lb_restore_both
    return 1
  fi
  log "Drained $container; sleeping ${DRAIN_SEC}s for in-flight/keepalive settle"
  sleep "$DRAIN_SEC"

  if ! compose_up_service "$image" "$service"; then
    log "compose recreate $service failed — keeping $container drained; peer sole upstream"
    return 1
  fi
  if ! wait_container_ready "$container"; then
    # CRITICAL: do NOT re-attach an unhealthy replica (would poison LB).
    # Leave drain in place; ERR/rollback will roll both peers to the last-good image.
    log "New $container not ready — keeping drained; peer sole upstream pending rollback"
    return 1
  fi

  render_lb_conf up up || return 1
  lb_reload || return 1
  wait_ready || return 1
  log "Roll complete: $container"
}

# Zero-downtime path: migrate already applied; switch replicas one-by-one.
roll_to_image(){
  local image="$1"
  if [[ "${bootstrap:-0}" == 1 ]] || ! dual_topology; then
    log 'Topology not dual-ready — falling back to simultaneous compose_up'
    render_lb_conf up up || true
    compose_up "$image"
    wait_ready
    return 0
  fi
  # 上一次失败可能把某个副本留在 drain（新容器起不来）。回滚时绝不能先把
  # 坏副本 render 回 upstream，否则 LB 会把流量打到它上面（#47 MAJ-33）。
  local api_state="up" api2_state="up"
  container_ready ugb-api || api_state="down"
  container_ready ugb-api-2 || api2_state="down"
  if [[ "$api_state" == "down" && "$api2_state" == "down" ]]; then
    log 'Both replicas unhealthy — cold compose_up'
    render_lb_conf down up || true
    compose_up "$image"
    wait_ready
    return 0
  fi
  if [[ "$api_state" == "down" || "$api2_state" == "down" ]]; then
    # 用目标镜像把坏掉的一侧重建好（另一侧继续独扛），再恢复双上游即完成回滚。
    if [[ "$api_state" == "down" ]]; then
      roll_replica "$image" api ugb-api ugb-api-2 down up || return 1
    else
      roll_replica "$image" api2 ugb-api-2 ugb-api up down || return 1
    fi
    render_lb_conf up up || return 1
    lb_reload || return 1
    wait_ready || return 1
    log "Rolling deploy finished for $image (repaired drained replica)"
    return 0
  fi

  # Ensure canonical dual upstream before starting.
  render_lb_conf up up
  lb_reload
  wait_ready

  # Drain api → upgrade → reattach (api2 serves 100%).
  roll_replica "$image" api ugb-api ugb-api-2 down up || return 1
  public_ready || { log 'Public ready failed after first replica roll'; return 1; }

  # Drain api2 → upgrade → reattach (api serves 100%).
  roll_replica "$image" api2 ugb-api-2 ugb-api up down || return 1
  wait_ready || return 1
  log "Rolling deploy finished for $image"
}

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
  if [[ -f "$dir/nginx-main.conf" ]]; then install -m 0644 "$dir/nginx-main.conf" "$RUN/nginx-main.conf" || return 1; fi
  # Prefer release lb.conf when present; rolling helpers always end on dual-up.
  if [[ -f "$dir/lb.conf" ]]; then install -m 0644 "$dir/lb.conf" "$RUN/lb.conf" || return 1; fi
  set_image "$image" || return 1
  # Rolling rollback when dual topology is up; otherwise cold compose_up.
  bootstrap=0
  roll_to_image "$image" || return 1
  wait_ready || { log 'Rollback API readiness failed'; return 1; }
  if [[ -f "$dir/proxy.conf" ]]; then install -m 0644 "$dir/proxy.conf" "$PROXY" || return 1
  elif [[ -f "$dir/proxy-absent" ]]; then rm -f "$PROXY" || return 1
  else log 'Rollback proxy snapshot is missing'; return 1; fi
  docker exec "$OPENRESTY" nginx -t || return 1
  docker exec "$OPENRESTY" nginx -s reload || return 1
  public_ready || { log 'Rollback public readiness failed'; return 1; }
  log "Rollback restored $target (rolling)"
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
  # 目标 schema 不能超过回滚镜像能读的上限：否则一旦失败，回滚镜像起不来。
  # 不再用 target==max 的 catch-up 例外绕过——那正是 #47 MAJ-32 指出的缺口。
  if (( target > old_max )); then
    log "目标 schema $target 超过回滚镜像上限 $old_max — 先发布兼容的回滚基线"
    exit 1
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
# Seed dual-up lb.conf; roll_to_image rewrites with drain flags then restores dual-up.
install -m 0644 lb.conf "$RUN/lb.conf"
if [[ -f nginx-main.conf ]]; then install -m 0644 nginx-main.conf "$RUN/nginx-main.conf"; fi
set_image "$image"
# Zero-downtime: drain → recreate one replica → reattach → repeat (see roll_to_image).
roll_to_image "$image"
wait_ready
install -m 0644 ugb-api.conf "$PROXY"
docker exec "$OPENRESTY" nginx -t
docker exec "$OPENRESTY" nginx -s reload
# Public probe validates the route after reloading OpenResty.
public_ready
# Final safety: both peers up in upstream + both containers ready.
render_lb_conf up up
lb_reload
container_ready ugb-api
container_ready ugb-api-2
wait_ready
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
log "Deployed $id (rolling zero-downtime)"
