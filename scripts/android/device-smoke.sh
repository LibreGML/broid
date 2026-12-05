#!/usr/bin/env bash
# 真机只读冒烟（#41）：在 ubg-device runner 上跑一组「不写生产数据」的 androidTest。
#
# 背景：AGENTS §7 / ADR 0004 要求客户端改动有真机证据，但 33 个 androidTest 从未进 CI。
# 第一阶段不新增 staging：只跑只读用例（列表/详情/播放/渲染），不发布、不评论、不上传；
# 写操作用例（*LiveSendTest/*LiveTest）只在 staging 的每夜回归跑。
#
# 失败时把截图、logcat、dumpsys 收到 /tmp/ugb-device-smoke/ 供 workflow 上传。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/ugb-android"

ARTIFACT_DIR="${UGB_DEVICE_SMOKE_DIR:-/tmp/ugb-device-smoke}"
rm -rf "$ARTIFACT_DIR"; mkdir -p "$ARTIFACT_DIR"

fail() {
  echo "device-smoke: $*" >&2
  collect || true
  exit 1
}

collect() {
  command -v adb >/dev/null 2>&1 || return 0
  adb devices >"$ARTIFACT_DIR/adb-devices.txt" 2>&1 || true
  adb logcat -d >"$ARTIFACT_DIR/logcat.txt" 2>&1 || true
  adb shell dumpsys activity activities >"$ARTIFACT_DIR/dumpsys-activity.txt" 2>&1 || true
  adb shell dumpsys window >"$ARTIFACT_DIR/dumpsys-window.txt" 2>&1 || true
  adb exec-out screencap -p >"$ARTIFACT_DIR/screen-failure.png" 2>/dev/null || true
  if command -v scrcpy >/dev/null 2>&1; then scrcpy --no-display --record "$ARTIFACT_DIR/screen.mp4" --time-limit 5 >/dev/null 2>&1 || true; fi
}

command -v adb >/dev/null 2>&1 || fail "缺少 adb（真机 runner 必须安装 android platform-tools）"

# 只接受唯一一台在线设备，避免并发 job 抢同一台测试机。
devices="$(adb devices | awk 'NR>1 && $2=="device" {print $1}')"
count="$(printf "%s\n" "$devices" | grep -c . || true)"
if [[ "$count" -ne 1 ]]; then
  fail "需要恰好一台在线真机，当前 ${count} 台（见 $ARTIFACT_DIR/adb-devices.txt）"
fi

if [[ ! -f local.properties ]]; then
  SDK="${ANDROID_SDK_ROOT:-${ANDROID_HOME:-}}"
  [[ -n "$SDK" ]] || fail "ANDROID_SDK_ROOT/ANDROID_HOME 未设置"
  printf "sdk.dir=%s\n" "$SDK" > local.properties
fi
if [[ -f "$ROOT/scripts/ci/setup-gradle-mirrors.sh" ]]; then
  # shellcheck disable=SC1091
  source "$ROOT/scripts/ci/setup-gradle-mirrors.sh"
fi

# 只读用例清单：按需用 UGB_DEVICE_SMOKE_CLASSES 覆盖为逗号分隔的全类名。
DEFAULT_CLASSES="ge.mo.lin.feature.trend.TrendVideoPlaybackTest,ge.mo.lin.ui.AboutPlanetRenderTest,ge.mo.lin.ui.AboutUniverseTest,ge.mo.lin.ui.ChatSandLiveVisualTest"
CLASSES="${UGB_DEVICE_SMOKE_CLASSES:-$DEFAULT_CLASSES}"

# 每个用例前清一次应用数据，降低机型/前序用例干扰；不动其它应用。
chmod +x gradlew || true
set +e
./gradlew --no-daemon --stacktrace \
  -Pandroid.testInstrumentationRunnerArguments.class="$CLASSES" \
  :app:connectedDebugAndroidTest 2>&1 | tee "$ARTIFACT_DIR/gradle-connected.log"
rc=${PIPESTATUS[0]}
set -e

if [[ $rc -ne 0 ]]; then
  fail "只读冒烟失败（exit=$rc），证据在 $ARTIFACT_DIR"
fi
echo "device-smoke: OK classes=$CLASSES"
