#!/usr/bin/env bash
# Build signed release APK and atomically publish to production download URL.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib/ssh.sh
source "$ROOT/scripts/deploy/lib/ssh.sh"
# shellcheck source=lib/smoke.sh
source "$ROOT/scripts/deploy/lib/smoke.sh"

ANDROID="$ROOT/ugb-android"
DOWNLOAD_DIR="/opt/1panel/www/sites/minip.jsxzygb.com/index/download"
LATEST_NAME="GemorinIM-android-latest.apk"

cleanup_signing() {
  for f in "$ANDROID/keystore.properties" "$ANDROID/app/ugb-release.jks"; do
    if [[ -f "$f" ]]; then
      if command -v shred >/dev/null 2>&1; then
        shred -u "$f" 2>/dev/null || rm -f "$f"
      else
        rm -f "$f"
      fi
    fi
  done
}
# Register BEFORE ugb_ssh_setup so both hooks run (stackable EXIT).
ugb_on_exit cleanup_signing

echo "AUTO-DEPLOY: Android release APK"

[[ -n "${ANDROID_KEYSTORE_BASE64:-}" ]] || { echo "ANDROID_KEYSTORE_BASE64 required" >&2; exit 1; }
[[ -n "${ANDROID_STORE_PASSWORD:-}" ]] || { echo "ANDROID_STORE_PASSWORD required" >&2; exit 1; }
[[ -n "${ANDROID_KEY_PASSWORD:-}" ]] || { echo "ANDROID_KEY_PASSWORD required" >&2; exit 1; }
ALIAS="${ANDROID_KEY_ALIAS:-ugb}"

export ANDROID_SDK_ROOT="${ANDROID_SDK_ROOT:-${ANDROID_HOME:-$HOME/android-sdk}}"
export ANDROID_HOME="${ANDROID_HOME:-$ANDROID_SDK_ROOT}"
if [[ ! -d "$ANDROID_SDK_ROOT" ]]; then
  echo "ANDROID_SDK_ROOT missing: $ANDROID_SDK_ROOT" >&2
  exit 1
fi
SDK="$ANDROID_SDK_ROOT"

cd "$ANDROID"
printf 'sdk.dir=%s\n' "$SDK" > local.properties
printf 'storeFile=app/ugb-release.jks\nstorePassword=%s\nkeyAlias=%s\nkeyPassword=%s\n' \
  "$ANDROID_STORE_PASSWORD" "$ALIAS" "$ANDROID_KEY_PASSWORD" > keystore.properties
chmod 600 keystore.properties
echo "$ANDROID_KEYSTORE_BASE64" | base64 -d > app/ugb-release.jks
chmod 600 app/ugb-release.jks

if [[ -f "$ROOT/scripts/ci/setup-gradle-mirrors.sh" ]]; then
  # shellcheck disable=SC1091
  source "$ROOT/scripts/ci/setup-gradle-mirrors.sh"
fi

chmod +x gradlew || true
./gradlew --no-daemon --stacktrace :app:assembleRelease
APK="$ANDROID/app/build/outputs/apk/release/app-release.apk"
test -f "$APK"
APK_SIZE="$(wc -c <"$APK" | tr -d ' ')"
if [[ "$APK_SIZE" -lt 1000000 ]]; then
  echo "ERROR: release APK too small ($APK_SIZE bytes)" >&2
  exit 1
fi

VERSION_NAME="$(grep -E 'versionName\s*=' app/build.gradle.kts | head -n1 | sed -E 's/.*versionName\s*=\s*\"([^\"]+)\".*/\1/')"
VERSION_NAME="${VERSION_NAME:-unknown}"
VERSIONED="GemorinIM-android-${VERSION_NAME}.apk"

# Optional apksigner
if command -v apksigner >/dev/null 2>&1; then
  apksigner verify --verbose "$APK" || true
else
  BT="$(ls -d "$SDK"/build-tools/* 2>/dev/null | sort -V | tail -n1 || true)"
  if [[ -n "$BT" && -x "$BT/apksigner" ]]; then
    "$BT/apksigner" verify --verbose "$APK" || true
  fi
fi

ugb_ssh_setup
REMOTE_TMP="/tmp/${LATEST_NAME}.$$.tmp"
ugb_scp "$APK" "${UGB_SSH_TARGET}:${REMOTE_TMP}"
ugb_ssh "mkdir -p '$DOWNLOAD_DIR' && \
  install -m 644 '$REMOTE_TMP' '$DOWNLOAD_DIR/$VERSIONED' && \
  mv -f '$REMOTE_TMP' '$DOWNLOAD_DIR/$LATEST_NAME' && \
  chmod 644 '$DOWNLOAD_DIR/$LATEST_NAME' && \
  ls -la '$DOWNLOAD_DIR/$LATEST_NAME' '$DOWNLOAD_DIR/$VERSIONED'"

ugb_apk_smoke "https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk"
cleanup_signing
echo "OK Android APK published version=$VERSION_NAME size=$APK_SIZE"
