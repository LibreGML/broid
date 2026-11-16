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
  grep -q 'runs-on: ugb-linux' "$path" || report "$f missing runs-on ugb-linux"
  grep -q 'workflow_dispatch' "$path" || report "$f missing workflow_dispatch"
  if [[ "$f" != ci-security.yml ]]; then
    grep -q 'name: cd-' "$path" || grep -q 'cd-' "$path" || report "$f missing cd job"
    grep -q "secrets.PROD_SSH_PRIVATE_KEY" "$path" || {
      [[ "$f" == pipeline-android.yml ]] && grep -q 'ANDROID_KEYSTORE' "$path" || report "$f missing PROD_SSH secret wiring"
    }
  fi
done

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
