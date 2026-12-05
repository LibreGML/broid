#!/usr/bin/env bash
# Lightweight checkout for Gitea Act Runner (avoids actions/checkout download/hang).
#
# 为什么不把 token 拼进 remote URL：那样会写进 .git/config，并出现在日志/报错里；
# 这里改用 GIT_CONFIG_* 环境变量传 http.extraHeader，结束后清掉 remote（#46）。
set -euo pipefail

SERVER_URL="${GITHUB_SERVER_URL:-http://git.zgugb.com:3001}"
REPO="${GITHUB_REPOSITORY:?GITHUB_REPOSITORY required}"
SHA="${GITHUB_SHA:?GITHUB_SHA required}"
TOKEN="${GITHUB_TOKEN:-${GITEA_TOKEN:-}}"
DEPTH="${UGB_FETCH_DEPTH:-2}"

BASE="${SERVER_URL%/}"
rm -rf .git 2>/dev/null || true
git init
git remote add origin "${BASE}/${REPO}.git"
if [[ -n "$TOKEN" ]]; then
  export GIT_CONFIG_COUNT=1
  export GIT_CONFIG_KEY_0=http.extraHeader
  export GIT_CONFIG_VALUE_0="Authorization: token ${TOKEN}"
  git fetch --depth "$DEPTH" origin "$SHA"
  unset GIT_CONFIG_COUNT GIT_CONFIG_KEY_0 GIT_CONFIG_VALUE_0
else
  git fetch --depth "$DEPTH" origin "$SHA"
fi
git checkout --force FETCH_HEAD
git remote remove origin
git log -1 --oneline
echo "checkout OK sha=$SHA depth=$DEPTH"
