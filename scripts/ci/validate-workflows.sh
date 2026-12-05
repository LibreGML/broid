#!/usr/bin/env bash
# Static validation of Gitea Actions workflows + referenced scripts.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
fail=0
report() { echo "VALIDATE FAIL: $*" >&2; fail=1; }
ok() { echo "OK $*"; }

echo "== workflow files =="
mapfile -t WFS < <(find .gitea/workflows -type f \( -name '*.yml' -o -name '*.yaml' \) | sort)
[[ ${#WFS[@]} -ge 5 ]] || report "expected >=5 workflows, got ${#WFS[@]}"

required_wf=(ci-security.yml pipeline-server.yml pipeline-admin.yml pipeline-office.yml pipeline-android.yml)
for f in "${required_wf[@]}"; do
  [[ -f ".gitea/workflows/$f" ]] || report "missing workflow $f"
done

echo "== no iOS workflows =="
if find .gitea/workflows -iname '*ios*' | grep -q .; then
  report "iOS workflow present (out of scope)"
else
  ok "no iOS workflows"
fi

echo "== referenced scripts exist =="
refs=(
  scripts/ci/secret-scan.sh
  scripts/ci/ensure-packages.sh
  scripts/ci/install-go.sh
  scripts/ci/install-node22.sh
  scripts/ci/setup-android-sdk.sh
  scripts/ci/setup-gradle-mirrors.sh
  scripts/ci/checkout.sh
  scripts/ci/mysql-test-db.sh
  scripts/android/device-smoke.sh
  scripts/build/verify-server.sh
  scripts/build/verify-admin.sh
  scripts/build/verify-office.sh
  scripts/build/verify-android.sh
  scripts/deploy/deploy-server.sh
  scripts/deploy/deploy-admin.sh
  scripts/deploy/deploy-office.sh
  scripts/deploy/deploy-android-apk.sh
  scripts/deploy/lib/ssh.sh
  scripts/deploy/lib/smoke.sh
)
for r in "${refs[@]}"; do
  [[ -f "$r" ]] || report "missing $r"
done

echo "== bash syntax =="
while IFS= read -r sh; do
  bash -n "$sh" || report "bash -n failed: $sh"
done < <(printf '%s\n' "${refs[@]}" | grep '\.sh$')

echo "== workflow contract checks =="
for f in "${required_wf[@]}"; do
  path=".gitea/workflows/$f"
  grep -q 'workflow_dispatch' "$path" || report "$f missing workflow_dispatch"
  if [[ "$f" != ci-security.yml ]]; then
    # import 到生产凭据的 runner 只允许 CD：PR 的 ci job 必须跑在专用 runner 上（#46）。
    # 标签通过 vars.UGB_PR_RUNNER 注入（未注册时回落 ugb-linux），不允许硬编码生产标签。
    grep -q 'vars.UGB_PR_RUNNER' "$path" || report "$f missing PR runner variable vars.UGB_PR_RUNNER"
    grep -q 'runs-on: ugb-linux' "$path" || report "$f missing CD runner label ugb-linux"
  fi
  if [[ "$f" != ci-security.yml ]]; then
    grep -q 'name: cd-' "$path" || grep -q 'cd-' "$path" || report "$f missing cd job"
    grep -q "secrets.PROD_SSH_PRIVATE_KEY" "$path" || {
      [[ "$f" == pipeline-android.yml ]] && grep -q 'ANDROID_KEYSTORE' "$path" || report "$f missing PROD_SSH secret wiring"
    }
  fi
done

# PR 构建不得把 token 拼进 remote URL / .git/config（#46）。
for path in .gitea/workflows/*.yml; do
  if grep -q 'oauth2:' "$path"; then
    report "$path 仍用 oauth2:<token>@ 形式拼 remote URL"
  fi
  if grep -q 'AUTH_URL' "$path"; then
    report "$path 仍保留 AUTH_URL 注入"
  fi
done

# 本机 AI 工具的个人配置不得进仓（#46）。
if ! grep -q '\.agents/\*\*/settings.local.json' .gitignore; then
  report ".gitignore 缺少 .agents/**/settings.local.json"
else
  ok ".gitignore agent local settings"
fi

# CD jobs must not cancel mid-flight
for f in pipeline-server.yml pipeline-admin.yml pipeline-office.yml pipeline-android.yml; do
  if ! grep -A2 'group: deploy-' ".gitea/workflows/$f" | grep -q 'cancel-in-progress: false'; then
    report "$f deploy concurrency must set cancel-in-progress: false"
  else
    ok "$f deploy concurrency"
  fi
done

echo "== secret-scan dry run =="
bash scripts/ci/secret-scan.sh || report "secret-scan failed on current tree"

if [[ "$fail" -ne 0 ]]; then
  echo "validate-workflows: FAILED" >&2
  exit 1
fi
echo "validate-workflows: OK"
