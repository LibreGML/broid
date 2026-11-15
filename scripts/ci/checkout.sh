#!/usr/bin/env bash
# Lightweight checkout for Gitea Act Runner (avoids downloading actions/checkout).
set -euo pipefail
SERVER_URL="${GITHUB_SERVER_URL:-http://git.zgugb.com:3001}"
REPO="${GITHUB_REPOSITORY:?}"
SHA="${GITHUB_SHA:?}"
TOKEN="${GITHUB_TOKEN:-${GITEA_TOKEN:-}}"

url="${SERVER_URL%/}/${REPO}.git"
if [[ -n "$TOKEN" ]]; then
  # inject token for private clones
  url="${SERVER_URL%/}/${REPO}.git"
  auth_url="$(echo "$url" | sed -E "s#https?://#http://oauth2:${TOKEN}@#")"
else
  auth_url="$url"
fi

rm -rf .git || true
git init
git remote add origin "$auth_url"
git fetch --depth 1 origin "$SHA"
git checkout --force FETCH_HEAD
git log -1 --oneline
echo "checkout OK $SHA"
