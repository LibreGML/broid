#!/usr/bin/env bash
# HTTP smoke helpers for CD.
set -euo pipefail

ugb_http_expect() {
  local url="$1"
  local expect_re="${2:-^(200|304)$}"
  local code
  local tries="${3:-3}"
  local i=1
  while [[ "$i" -le "$tries" ]]; do
    code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 30 -L "$url" || true)"
    echo "smoke $url try=$i/$tries -> HTTP_$code"
    if [[ "$code" =~ $expect_re ]]; then
      return 0
    fi
    sleep $((i * 2))
    i=$((i + 1))
  done
  echo "ERROR: unexpected status for $url (last=$code)" >&2
  return 1
}

ugb_ready_check() {
  local base="${1:-https://minip.jsxzygb.com/ugb-api}"
  local url="${base%/}/ready"
  local body
  local tries=5
  local i=1
  while [[ "$i" -le "$tries" ]]; do
    body="$(curl -sS --max-time 30 "$url" || true)"
    echo "ready try=$i/$tries body: ${body:0:200}"
    if echo "$body" | grep -qi '"status"[[:space:]]*:[[:space:]]*"ready"\|"ready"'; then
      ugb_http_expect "$url" '^(200)$' 2
      return 0
    fi
    sleep $((i * 2))
    i=$((i + 1))
  done
  echo "ERROR: /ready did not report ready" >&2
  return 1
}

ugb_apk_smoke() {
  local url="${1:-https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk}"
  local code clen
  code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 60 -r 0-1023 "$url" || true)"
  clen="$(curl -sSI --max-time 30 "$url" | tr -d '\r' | awk -F': ' 'tolower($1)=="content-length"{print $2; exit}')"
  echo "apk smoke $url -> HTTP_$code content-length=${clen:-unknown}"
  [[ "$code" == "200" || "$code" == "206" ]] || {
    echo "ERROR: APK URL not downloadable (HTTP $code)" >&2
    return 1
  }
  if [[ -n "${clen:-}" ]]; then
    if [[ "$clen" -lt 1000000 ]]; then
      echo "ERROR: APK content-length too small ($clen)" >&2
      return 1
    fi
  fi
}
