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

if [[ -f "$ROOT/scripts/ci/setup-gradle-mirrors.sh" ]]; then
  # shellcheck disable=SC1091
  source "$ROOT/scripts/ci/setup-gradle-mirrors.sh"
fi

chmod +x gradlew || true
# Fail-fast order: unit tests after debug compile, then R8/releaseValidation path.
./gradlew --no-daemon --stacktrace :app:assembleDebug
./gradlew --no-daemon --stacktrace :app:testDebugUnitTest
./gradlew --no-daemon --stacktrace :app:assembleReleaseValidation

echo "verify-android: OK"
