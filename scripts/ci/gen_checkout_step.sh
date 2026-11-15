#!/usr/bin/env bash
# prints the inline checkout snippet (documentation only)
cat <<'EOF'
      - name: Checkout
        run: |
          set -euo pipefail
          SERVER_URL="${GITHUB_SERVER_URL:-http://git.zgugb.com:3001}"
          REPO="${GITHUB_REPOSITORY}"
          SHA="${GITHUB_SHA}"
          TOKEN="${GITHUB_TOKEN:-}"
          BASE="${SERVER_URL%/}"
          if [[ -n "$TOKEN" ]]; then
            AUTH_URL=$(echo "$BASE" | sed -E "s#^https?://#http://oauth2:${TOKEN}@#")
          else
            AUTH_URL="$BASE"
          fi
          git init
          git remote add origin "${AUTH_URL}/${REPO}.git"
          git fetch --depth 1 origin "$SHA"
          git checkout --force FETCH_HEAD
          git log -1 --oneline
EOF
