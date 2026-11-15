#!/usr/bin/env bash
# Install a minimal Android SDK + JDK 17 for CI (idempotent with cache dir).
set -euo pipefail
SDK_ROOT="${ANDROID_SDK_ROOT:-${ANDROID_HOME:-$HOME/android-sdk}}"
export ANDROID_SDK_ROOT="$SDK_ROOT"
export ANDROID_HOME="$SDK_ROOT"
mkdir -p "$SDK_ROOT/cmdline-tools"

if ! command -v java >/dev/null 2>&1; then
  ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
  bash "$ROOT/scripts/ci/ensure-packages.sh" openjdk-17-jdk-headless wget unzip curl ca-certificates
fi

if [[ ! -x "$SDK_ROOT/cmdline-tools/latest/bin/sdkmanager" ]]; then
  TMP="$(mktemp -d)"
  wget -q -O "$TMP/cmdtools.zip" https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip
  unzip -q "$TMP/cmdtools.zip" -d "$TMP"
  mkdir -p "$SDK_ROOT/cmdline-tools/latest"
  mv "$TMP/cmdline-tools/"* "$SDK_ROOT/cmdline-tools/latest/"
  rm -rf "$TMP"
fi

export PATH="$SDK_ROOT/cmdline-tools/latest/bin:$SDK_ROOT/platform-tools:$PATH"
yes | sdkmanager --licenses >/dev/null || true
sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0"

echo "ANDROID_SDK_ROOT=$SDK_ROOT"
echo "sdk.dir=$SDK_ROOT" 
