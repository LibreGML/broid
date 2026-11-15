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

chmod +x gradlew || true
./gradlew --no-daemon :app:assembleDebug
./gradlew --no-daemon :app:assembleReleaseValidation
./gradlew --no-daemon :app:testDebugUnitTest

echo "verify-android: OK"
