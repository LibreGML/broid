#!/usr/bin/env bash
# Point Gradle wrapper + dependency repos at CN mirrors for CI speed/reliability.
set -euo pipefail
# When sourced from another cwd (e.g. ugb-android/), BASH_SOURCE may be relative — absolutize first.
_SRC="${BASH_SOURCE[0]}"
case "$_SRC" in
  /*) ;;
  *) _SRC="$(pwd)/$_SRC" ;;
esac
SCRIPT_DIR="$(cd "$(dirname "$_SRC")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
mkdir -p "$HOME/.gradle"
cat >"$HOME/.gradle/init.gradle" <<'EOF'
allprojects {
  buildscript {
    repositories {
      def ALIYUN_PUBLIC = 'https://maven.aliyun.com/repository/public'
      def ALIYUN_GOOGLE = 'https://maven.aliyun.com/repository/google'
      def ALIYUN_GRADLE = 'https://maven.aliyun.com/repository/gradle-plugin'
      all { ArtifactRepository repo ->
        if (repo instanceof MavenArtifactRepository) {
          def url = repo.url.toString()
          if (url.startsWith('https://repo.maven.apache.org/maven2') || url.startsWith('https://repo1.maven.org/maven2')) {
            project.logger.lifecycle("Replacing ${url} with ${ALIYUN_PUBLIC}")
            remove repo
            maven { url ALIYUN_PUBLIC }
          } else if (url.startsWith('https://dl.google.com/dl/android/maven2') || url.startsWith('https://maven.google.com')) {
            project.logger.lifecycle("Replacing ${url} with ${ALIYUN_GOOGLE}")
            remove repo
            maven { url ALIYUN_GOOGLE }
          } else if (url.contains('plugins.gradle.org')) {
            project.logger.lifecycle("Replacing ${url} with ${ALIYUN_GRADLE}")
            remove repo
            maven { url ALIYUN_GRADLE }
          }
        }
      }
      maven { url ALIYUN_PUBLIC }
      maven { url ALIYUN_GOOGLE }
      maven { url ALIYUN_GRADLE }
    }
  }
  repositories {
    def ALIYUN_PUBLIC = 'https://maven.aliyun.com/repository/public'
    def ALIYUN_GOOGLE = 'https://maven.aliyun.com/repository/google'
    all { ArtifactRepository repo ->
      if (repo instanceof MavenArtifactRepository) {
        def url = repo.url.toString()
        if (url.startsWith('https://repo.maven.apache.org/maven2') || url.startsWith('https://repo1.maven.org/maven2')) {
          remove repo
          maven { url ALIYUN_PUBLIC }
        } else if (url.startsWith('https://dl.google.com/dl/android/maven2') || url.startsWith('https://maven.google.com')) {
          remove repo
          maven { url ALIYUN_GOOGLE }
        }
      }
    }
    maven { url ALIYUN_PUBLIC }
    maven { url ALIYUN_GOOGLE }
  }
}
EOF

# Rewrite wrapper distribution URL to Tencent mirror if still pointing at services.gradle.org
PROP="$ROOT/ugb-android/gradle/wrapper/gradle-wrapper.properties"
if [[ -f "$PROP" ]]; then
  sed -i 's#https\\://services.gradle.org/distributions/#https\\://mirrors.cloud.tencent.com/gradle/#g' "$PROP" || true
  sed -i 's#https://services.gradle.org/distributions/#https://mirrors.cloud.tencent.com/gradle/#g' "$PROP" || true
  sed -i 's/^networkTimeout=.*/networkTimeout=120000/' "$PROP" || true
  echo "wrapper props:"
  cat "$PROP"
fi

export GRADLE_OPTS="${GRADLE_OPTS:-} -Dorg.gradle.daemon=false -Dorg.gradle.vfs.watch=false"
echo "gradle mirrors ready"
