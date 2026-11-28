# Android 验证环境基线

> **用途**: 新 AI 第一分钟确认「能否开始闭环验证」  
> **适用对象**: 所有执行自治闭环的 Agent  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高（路径/包名来自仓库；设备序列号以现场 `adb devices` 为准）

开篇三句：本仓强制**真机 adb**，不用模拟器。先跑 `scripts\android\env-check.ps1`。不过检不得声称可验证。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 工程真值 |
| §2 | 设备 |
| §3 | 工具链 |
| §4 | 自检 |
| §5 | 与模拟器 |

## 1. 工程真值

| 项 | 值 |
|---|---|
| 模块目录 | `ugb-android/` |
| applicationId / 包名 | `ge.mo.lin` |
| LAUNCHER Activity | `ge.mo.lin/.SplashActivity` |
| 主壳 | `ge.mo.lin/.MainActivity` |
| 登录页 | `ge.mo.lin/.feature.login.LoginMainActivity` |
| 构建 | `ugb-android\gradlew.bat :app:assembleDebug` |
| 封装构建安装 | `scripts\android\build-install.ps1` |
| 产物 APK | `ugb-android\app\build\outputs\apk\debug\app-debug.apk` |
| minSdk / targetSdk | 24 / 37 |
| API Base | `https://minip.jsxzygb.com/ugb-api` |
| SDK 路径文件 | `ugb-android/local.properties` → `sdk.dir` |

## 2. 设备

| 项 | 说明 |
|---|---|
| 策略 | **真机 only**（`AGENTS.md`） |
| 连接 | USB 或无线 `adb connect ip:port` |
| 序列号 | 以 `adb devices` 为准；脚本 `-Serial` 覆盖 |
| 历史参考 | `scripts\device\device.ps1` 内曾写默认 serial（会过期，勿盲信） |
| 分辨率 | 因机而异；坐标必须 dump 后计算 |

当前环境若 `adb devices` 为空：先接线/配对，再闭环。

## 3. 工具链

| 工具 | 要求 |
|---|---|
| PowerShell | 5.1 |
| adb | SDK platform-tools，在 PATH |
| JDK | **21+**；优先 `JAVA_HOME`（见 `docs/ops/disaster-recovery.md` §1） |
| 仓库脚本 | `scripts\bootstrap\prepare-env.ps1` + `scripts\android\env-check.ps1` |

## 4. 自检（开跑前）

```powershell
powershell -NoProfile -File .\scripts\android\env-check.ps1
# 可选更全：
powershell -NoProfile -File .\scripts\bootstrap\prepare-env.ps1
```

通过标准：至少一台 `device` 状态为 `device`；能解析到 `gradlew.bat`；包名常量与本文一致。

## 5. 模拟器

**本项目规范禁止用模拟器做验收闭环。** 若仅本地编译，可用 CI/本机 assemble，但 **PASS 判定必须来自真机截图证据**。
