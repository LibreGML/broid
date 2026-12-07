#!/usr/bin/env bash
# prints the inline checkout snippet (documentation only)
#
# 注意：这里刻意不复用 scripts/ci/checkout.sh —— workflow 在检出仓库前就要执行，
# 脚本本身还不存在。两处写法由 scripts/ci/validate-workflows.sh 做一致性提醒。
cat <<'EOF'
      - name: Checkout
        run: |
          set -euo pipefail
          SERVER_URL="${GITHUB_SERVER_URL:-http://git.zgugb.com:3001}"
          REPO="${GITHUB_REPOSITORY}"
          SHA="${GITHUB_SHA}"
          TOKEN="${GITHUB_TOKEN:-}"
          BASE="${SERVER_URL%/}"
          git init
          git remote add origin "${BASE}/${REPO}.git"
          if [[ -n "$TOKEN" ]]; then
            export GIT_CONFIG_COUNT=1
            export GIT_CONFIG_KEY_0=http.extraHeader
            export GIT_CONFIG_VALUE_0="Authorization: token ${TOKEN}"
            git fetch --depth 2 origin "$SHA"
            unset GIT_CONFIG_COUNT GIT_CONFIG_KEY_0 GIT_CONFIG_VALUE_0
          else
            git fetch --depth 2 origin "$SHA"
          fi
          git checkout --force FETCH_HEAD
          git remote remove origin
          git log -1 --oneline
EOF
