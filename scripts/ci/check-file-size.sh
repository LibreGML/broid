#!/usr/bin/env bash
# #42 文件规模门禁：大文件是缺陷与冲突的热点，新增文件不允许再涨回去。
# 存量超限文件列在 scripts/ci/file-size-allowlist.txt，逐步移除。
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
allowlist=""
if [ -f "$root/scripts/ci/file-size-allowlist.txt" ]; then
  allowlist="$(grep -v '^#' "$root/scripts/ci/file-size-allowlist.txt" | sed '/^$/d')"
fi

warn=800
fail=1500
status=0

while IFS= read -r -d '' file; do
  rel="${file#"$root"/}"
  case "$rel" in
    */build/*|*/node_modules/*) continue ;;
  esac
  lines="$(wc -l < "$file" | tr -d ' ')"
  if printf '%s\n' "$allowlist" | grep -qxF "$rel"; then
    continue
  fi
  if [ "$lines" -gt "$fail" ]; then
    echo "ERROR: $rel 有 $lines 行（上限 $fail）——请按职责拆分，或先加入 allowlist 存量清单" >&2
    status=1
  elif [ "$lines" -gt "$warn" ]; then
    echo "WARN: $rel 有 $lines 行（警戒线 $warn），建议按职责拆分" >&2
  fi
done < <(find "$root/ugb-android/app/src" "$root/ugb-server/internal" -type f \( -name '*.kt' -o -name '*.go' \) -print0)

exit "$status"
