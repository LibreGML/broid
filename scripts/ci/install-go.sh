#!/usr/bin/env bash
# Install Go toolchain from a CN-friendly mirror (go.dev often TLS-fails inland).
set -euo pipefail
VER="${GO_VERSION:-1.26.10}"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) GOARCH=amd64 ;;
  aarch64|arm64) GOARCH=arm64 ;;
  *) echo "unsupported arch $ARCH" >&2; exit 1 ;;
esac
# Prefer a toolchain restored from the CI cache at /usr/local/go.
export PATH="/usr/local/go/bin:$PATH"
if command -v go >/dev/null 2>&1; then
  cur="$(go version || true)"
  if echo "$cur" | grep -q "go${VER} "; then
    echo "go already: $cur"
    echo "/usr/local/go/bin" >> "${GITHUB_PATH:-/dev/null}" || true
    exit 0
  fi
fi
TMP="$(mktemp -d)"
FILE="go${VER}.linux-${GOARCH}.tar.gz"
URLS=(
  "https://mirrors.aliyun.com/golang/${FILE}"
  "https://golang.google.cn/dl/${FILE}"
  "https://go.dev/dl/${FILE}"
)
ok=0
for u in "${URLS[@]}"; do
  echo "try $u"
  if curl -fsSL --retry 3 --retry-delay 2 -o "$TMP/go.tgz" "$u"; then
    ok=1
    break
  fi
done
[[ "$ok" -eq 1 ]] || { echo "failed to download go $VER" >&2; exit 1; }
rm -rf /usr/local/go
tar -C /usr/local -xzf "$TMP/go.tgz"
rm -rf "$TMP"
export PATH="/usr/local/go/bin:$PATH"
echo "/usr/local/go/bin" >> "${GITHUB_PATH:-/dev/null}" || true
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
export GOSUMDB="${GOSUMDB:-sum.golang.google.cn}"
go env -w GOPROXY="$GOPROXY" GOSUMDB="$GOSUMDB" || true
go version
