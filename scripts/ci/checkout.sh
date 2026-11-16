#!/usr/bin/env bash
# Lightweight checkout for Gitea Act Runner (avoids actions/checkout download/hang).
# Safe to source after a bootstrap fetch, or run when repo scripts already exist.
set -euo pipefail

SERVER_URL="${GITHUB_SERVER_URL:-http://git.zgugb.com:3001}"
REPO="${GITHUB_REPOSITORY:?GITHUB_REPOSITORY required}"
SHA="${GITHUB_SHA:?GITHUB_SHA required}"
TOKEN="${GITHUB_TOKEN:-${GITEA_TOKEN:-}}"
DEPTH="${UGB_FETCH_DEPTH:-2}"

BASE="${SERVER_URL%/}"
# Prefer http:// for LAN Gitea; inject oauth2 token when present.
if [[ -n "$TOKEN" ]]; then
  AUTH_URL="$(echo "$BASE" | sed -E "s#^https?://#http://oauth2:${TOKEN}@#")"
else
  AUTH_URL="$BASE"
fi

rm -rf .git 2>/dev/null || true
git init
git remote add origin "${AUTH_URL}/${REPO}.git"
git fetch --depth "$DEPTH" origin "$SHA"
git checkout --force FETCH_HEAD
git log -1 --oneline
echo "checkout OK sha=$SHA depth=$DEPTH"
