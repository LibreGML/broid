#!/usr/bin/env bash
# Install Node 22 from official binary tarball (avoids nodesource apt OOM).
set -euo pipefail
VER="${NODE_VERSION:-22.14.0}"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) NODE_ARCH=x64 ;;
  aarch64|arm64) NODE_ARCH=arm64 ;;
  *) echo "unsupported arch $ARCH" >&2; exit 1 ;;
esac
if command -v node >/dev/null 2>&1; then
  echo "node already: $(node -v)"
  exit 0
fi
TMP="$(mktemp -d)"
curl -fsSL "https://nodejs.org/dist/v${VER}/node-v${VER}-linux-${NODE_ARCH}.tar.xz" -o "$TMP/node.tar.xz"
tar -xJf "$TMP/node.tar.xz" -C /usr/local --strip-components=1
rm -rf "$TMP"
node -v
npm -v
