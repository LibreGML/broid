#!/usr/bin/env bash
# HTTP smoke helpers for CD.
set -euo pipefail

ugb_http_expect() {
  local url="$1"
  local expect_re="${2:-^(200|304)$}"
  local code
  code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 30 "$url" || true)"
  echo "smoke $url -> HTTP_$code"
  if [[ ! "$code" =~ $expect_re ]]; then
    echo "ERROR: unexpected status for $url" >&2
    return 1
  fi
}

ugb_ready_check() {
  local base="${1:-https://minip.jsxzygb.com/ugb-api}"
  local url="${base%/}/ready"
  local body
  body="$(curl -sS --max-time 30 "$url" || true)"
  echo "ready body: ${body:0:200}"
  echo "$body" | grep -qi 'ready' || {
    echo "ERROR: /ready did not report ready" >&2
    return 1
  }
  ugb_http_expect "$url" '^(200)$'
}

ugb_apk_smoke() {
  local url="${1:-https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk}"
  local code size
  code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 60 -r 0-0 "$url" || true)"
  size="$(curl -sS -o /dev/null -w '%{http_code} %{size_download}' --max-time 60 -I "$url" || true)"
  echo "apk smoke $url -> $code ($size)"
  [[ "$code" == "200" || "$code" == "206" ]] || {
    echo "ERROR: APK URL not downloadable" >&2
    return 1
  }
}
