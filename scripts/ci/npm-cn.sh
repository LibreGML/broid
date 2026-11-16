#!/usr/bin/env bash
# Point npm at a CN mirror and retry flaky registry calls.
set -euo pipefail

npm config set registry "${NPM_REGISTRY:-https://registry.npmmirror.com}"
npm config set fetch-retries 5
npm config set fetch-retry-mintimeout 20000
npm config set fetch-retry-maxtimeout 120000
echo "npm registry=$(npm config get registry)"

ugb_npm_ci() {
  local attempt=1
  local max="${UGB_NPM_RETRIES:-4}"
  while [[ "$attempt" -le "$max" ]]; do
    echo "npm ci attempt $attempt/$max"
    if npm ci; then
      return 0
    fi
    echo "npm ci failed (attempt $attempt); sleeping..." >&2
    sleep $((attempt * 5))
    attempt=$((attempt + 1))
  done
  echo "npm ci exhausted retries" >&2
  return 1
}
