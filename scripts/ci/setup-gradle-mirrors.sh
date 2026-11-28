#!/usr/bin/env bash
# Point Gradle wrapper at CN mirrors for CI speed/reliability.
# Do NOT inject project-level repositories via init.gradle — this repo uses
# RepositoriesMode.FAIL_ON_PROJECT_REPOS (see ugb-android/settings.gradle.kts).
# Dependency mirrors live in settings.gradle.kts (Aliyun first).
set -euo pipefail
_SRC="${BASH_SOURCE[0]}"
case "$_SRC" in
  /*) ;;
  *) _SRC="$(pwd)/$_SRC" ;;
esac
SCRIPT_DIR="$(cd "$(dirname "$_SRC")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

mkdir -p "$HOME/.gradle"
# Empty/no-op init: remove any stale FAIL_ON_PROJECT_REPOS-breaking init from prior runs.
rm -f "$HOME/.gradle/init.gradle"

PROP="$ROOT/ugb-android/gradle/wrapper/gradle-wrapper.properties"
if [[ -f "$PROP" ]]; then
  sed -i 's#https\\://services.gradle.org/distributions/#https\\://mirrors.cloud.tencent.com/gradle/#g' "$PROP" || true
  sed -i 's#https://services.gradle.org/distributions/#https://mirrors.cloud.tencent.com/gradle/#g' "$PROP" || true
  sed -i 's/^networkTimeout=.*/networkTimeout=120000/' "$PROP" || true
  echo "wrapper props:"
  cat "$PROP"
fi

# Force daemon JVM 21 from local install — avoid foojay→GitHub Temurin downloads.
DAEMON_JVM="$ROOT/ugb-android/gradle/gradle-daemon-jvm.properties"
printf '%s\n' '# CI/local: use installed JDK 21' 'toolchainVersion=21' >"$DAEMON_JVM"

if [[ -z "${JAVA_HOME:-}" ]]; then
  for cand in /usr/lib/jvm/java-21-openjdk-amd64 /usr/lib/jvm/java-21-openjdk /usr/lib/jvm/temurin-21-jdk-amd64 /usr/lib/jvm/default; do
    if [[ -x "$cand/bin/java" ]]; then
      export JAVA_HOME="$cand"
      break
    fi
  done
fi
if [[ -n "${JAVA_HOME:-}" ]]; then
  export PATH="$JAVA_HOME/bin:$PATH"
  echo "JAVA_HOME=$JAVA_HOME"
  java -version || true
fi

export GRADLE_OPTS="${GRADLE_OPTS:-} -Dorg.gradle.daemon=false -Dorg.gradle.vfs.watch=false -Dorg.gradle.internal.http.connectionTimeout=120000 -Dorg.gradle.internal.http.socketTimeout=120000 -Dorg.gradle.java.installations.auto-download=false"
echo "gradle mirrors ready (settings.gradle.kts + wrapper URL + JDK21 daemon)"
