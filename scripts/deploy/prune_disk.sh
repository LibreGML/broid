#!/usr/bin/env bash
# 清理构建缓存与过期镜像，但必须保留回滚要用的镜像（#47）。
#
# 为什么不能再用 docker image prune -af：-a 会把所有没被容器引用的 tagged
# 镜像一起删掉，包括 .last-good-image（回滚目标）和最近几次 release 的
# 镜像引用。回滚时镜像不在，就只能现场重新拉/重新构建，正好在最急的时候失效。
#
# 保留策略：
#   1. .last-good-image / .current-release 里记录的镜像引用；
#   2. releases/ 下最近几个 compose 文件里 image: 引用的镜像；
#   3. 最近 UGB_KEEP_IMAGE_TAGS 个 ugb-server 标签镜像。
# 其余 tagged 的 ugb-server 镜像才删；dangling 镜像只做非 -a 的 prune。
set -euo pipefail

RUN="${UGB_RUN_DIR:-/opt/200gb-ssd/ugb-server}"
KEEP_TAGGED="${UGB_KEEP_IMAGE_TAGS:-3}"

echo "== before =="
df -h / /var/lib/docker 2>/dev/null || df -h /
docker system df || true

# 收集保护列表：文件记录 + 最近 compose 引用 + 最近 N 个标签。
keep_refs=()
for f in .last-good-image .current-release; do
  if [[ -r "$RUN/$f" ]]; then
    ref="$(head -c 200 "$RUN/$f" | tr -d '[:space:]')"
    [[ -n "$ref" ]] && keep_refs+=("$ref")
  fi
done
if compgen -G "$RUN/releases/*/docker-compose*.yml" >/dev/null; then
  while IFS= read -r ref; do
    [[ -n "$ref" ]] && keep_refs+=("$ref")
  done < <(grep -hoE 'image:[[:space:]]*[^[:space:]]+' "$RUN"/releases/*/docker-compose*.yml 2>/dev/null |
    awk '{print $2}' | sort -u | tail -n 6)
fi
if command -v docker >/dev/null 2>&1 && docker images 'ugb-server' >/dev/null 2>&1; then
  while IFS= read -r ref; do
    [[ -n "$ref" ]] && keep_refs+=("$ref")
  done < <(docker images 'ugb-server' --format '{{.Repository}}:{{.Tag}} {{.CreatedAt}}' |
    sort -k2,3 | tail -n "$KEEP_TAGGED" | awk '{print $1}')
fi

echo "protected images: ${keep_refs[*]:-<none>}"

echo "== prune =="
# 只清 dangling（未被任何标签/容器引用），不再 -af 删 tagged 镜像。
docker image prune -f || true
docker builder prune -af || true

# 只删保护列表之外的 ugb-server 标签镜像，其它仓库一概不动。
if command -v docker >/dev/null 2>&1 && docker images 'ugb-server' >/dev/null 2>&1; then
  protected=" ${keep_refs[*]:-} "
  while IFS= read -r ref; do
    [[ -n "$ref" ]] || continue
    case "$protected" in
      *" $ref "*) echo "keep $ref" ;;
      *)
        echo "remove $ref"
        docker rmi "$ref" || echo "WARN: remove $ref failed (in use?)" >&2
        ;;
    esac
  done < <(docker images 'ugb-server' --format '{{.Repository}}:{{.Tag}}')
fi

echo "== after =="
df -h /
docker system df || true
