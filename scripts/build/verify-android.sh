#!/usr/bin/env bash
# CI gate for ugb-android (no release keystore required).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-android"

if [[ ! -f local.properties ]]; then
  if [[ -z "${ANDROID_SDK_ROOT:-}${ANDROID_HOME:-}" ]]; then
    echo "ANDROID_SDK_ROOT or ANDROID_HOME required" >&2
    exit 1
  fi
  SDK="${ANDROID_SDK_ROOT:-$ANDROID_HOME}"
  printf 'sdk.dir=%s\n' "$SDK" > local.properties
fi

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
if [[ -f "$ROOT_DIR/scripts/ci/setup-gradle-mirrors.sh" ]]; then
  # shellcheck disable=SC1091
  source "$ROOT_DIR/scripts/ci/setup-gradle-mirrors.sh"
fi

chmod +x gradlew || true
./gradlew --no-daemon --stacktrace :app:assembleDebug
./gradlew --no-daemon --stacktrace :app:assembleReleaseValidation
./gradlew --no-daemon --stacktrace :app:testDebugUnitTest

echo "verify-android: OK"
