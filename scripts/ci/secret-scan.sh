#!/usr/bin/env bash
# Fail if secrets / key material appear to be tracked or present in the tree.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

fail=0
report() { echo "SECRET-SCAN FAIL: $*" >&2; fail=1; }

# Tracked files that must never exist
while IFS= read -r f; do
  [[ -z "$f" ]] && continue
  report "tracked forbidden path: $f"
done < <(git ls-files | grep -E '(^|/)\.env$|(^|/)\.env\.[^/]+$|keystore\.properties$|\.jks$|\.keystore$|(^|/)id_ed25519$|(^|/)id_rsa$|\.pem$|google-services\.json$|(^|/)settings\.local\.json$' | grep -vE '\.env\.example$|keystore\.properties\.example$' || true)

# Content heuristics on tracked text (limit size).
# Skip docs/skills examples under ugb-ios (out of CI scope) and agent skill references.
while IFS= read -r f; do
  [[ -z "$f" ]] && continue
  [[ -f "$f" ]] || continue
  case "$f" in
    # 只跳过明确是「文档/示例」的目录；不再用 *references/* 这类过宽通配把真实配置
    # （config/reference.env、nginx reference.conf 等）整体跳过（#46）。
    ugb-ios/*|.agents/skills/*|*/.agents/skills/*) continue ;;
  esac
  # skip known binary / large
  size=$(wc -c <"$f" | tr -d ' ')
  [[ "$size" -gt 1048576 ]] && continue
  if grep -a -E -- '-----BEGIN (RSA |OPENSSH |EC |ENCRYPTED )?PRIVATE KEY-----' "$f" >/dev/null 2>&1; then
    # Allow markdown that clearly marks sample/demo material
    if [[ "$f" == *.md ]] && grep -qiE 'example|sample|demo|截断|示例' "$f"; then
      continue
    fi
    report "private key PEM in $f"
  fi
  if grep -a -E -- 'AKIA[0-9A-Z]{16}' "$f" >/dev/null 2>&1; then
    report "AWS-like key in $f"
  fi
done < <(git ls-files '*.env' '*.yml' '*.yaml' '*.sh' '*.ps1' '*.md' '*.kt' '*.go' '*.ts' '*.tsx' '*.json' '*.jsonc' '*.properties' '*.toml' '*.conf' '*.service' '*.socket' '*.timer' '*.txt' '*.ini' 2>/dev/null || true)

# Working tree untracked danger (warn hard fail if present near root secrets)
for p in ugb-server/.env ugb-android/keystore.properties ugb-android/app/ugb-release.jks; do
  if [[ -f "$p" ]] && git check-ignore -q "$p"; then
    : # ignored — OK locally
  elif [[ -f "$p" ]]; then
    report "unignored secret file present: $p"
  fi
done

# Optional gitleaks if installed
if command -v gitleaks >/dev/null 2>&1; then
  gitleaks detect --source "$ROOT" --no-git -v || report "gitleaks detect failed"
fi

if [[ "$fail" -ne 0 ]]; then
  echo "secret-scan: FAILED" >&2
  exit 1
fi
echo "secret-scan: OK"
