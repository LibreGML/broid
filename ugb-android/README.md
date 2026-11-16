# ugb-android · 客户端

> **用途**: 前端（Android）状态、技术栈、结构、联调与验证  
> **适用对象**: 改客户端的 AI / 开发  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（版本 ← `gradle/libs.versions.toml` · `app/build.gradle.kts` · `gradle-daemon-jvm.properties`）

开篇三句：这是游个伴 / Gemorin IM Android 客户端。规则服从根 `AGENTS.md` 与 `docs/00-INDEX.md`。**可见 UI 改动必须走** `docs/workflow/android-autonomous-loop.md`（无截图不算完成）。合入 `main` 后 `pipeline-android.yml` 自动 CI→正式 APK CD。

## 1. 当前状态

以仓根 `PROGRESS.md` 为准：五 Tab 主体 DONE；首页真实 RTC PARTIAL；商城壳 DONE / Hub API PARTIAL；CallKit PARTIAL。  
模块短讯：`ugb-android/AGENTS.md`。

## 2. 技术栈（读自仓库）

| 项 | 值 |
|---|---|
| language | Kotlin |
| applicationId | `ge.mo.lin` |
| AGP | **9.3.2** |
| Gradle Wrapper | **9.5** |
| Daemon JDK | **17**（`gradle/gradle-daemon-jvm.properties`；禁 foojay 拉 Temurin 25） |
| minSdk / targetSdk | 24 / 37 |
| compileSdk | release(37) |
| 网络 | Retrofit + OkHttp |
| 图片 | Coil |
| IM/RTC UI | vendored `tuicallkit` `tuilivekit` `atomic_x` |
| API Base | BuildConfig `UGB_API_BASE_URL` = `https://minip.jsxzygb.com/ugb-api` |

## 3. 目录

```
ugb-android/
  app/           # 主模块 ge.mo.lin
  tuicallkit/ tuilivekit/ atomic_x/ svga-player/ ...
  gradle/wrapper/
  gradlew.bat
```

主代码：`app/src/main/java/ge/mo/lin/feature/{login,friend,trend,main,message,mine,voiceroom,game,mall,gift,web}`  
公共：`common/network` `common/realtime` `common/prefs` `common/presence` `common/ui`（含 ChatTheme / Sheets）。

## 4. 本地跑起来

```powershell
# 仓库根
powershell -File .\scripts\bootstrap\prepare-env.ps1
# 确保 ugb-android/local.properties 含 sdk.dir=...
powershell -File .\scripts\build\verify-android.ps1 -Install
```

```bash
# CI 权威门禁（无正式 jks）
bash scripts/build/verify-android.sh
```

调试：Android Studio 打开 `ugb-android/`。真机 adb，不用模拟器（`AGENTS.md`）。  
正式签名：本地 `keystore.properties` + `app/ugb-release.jks`（**永不进 Git**）；Actions CD 用 Secrets。

## 5. CI/CD

| 事件 | 行为 |
|---|---|
| PR / push paths | `pipeline-android.yml` → SDK + `assembleDebug` + unit test + `assembleReleaseValidation` |
| `main` CD | Secrets 注入 jks → 正式 APK → `/download/GemorinIM-android-latest.apk` |

运维：`docs/ops/gitea-actions.md` · 章程 `docs/workflow/gitea-cicd.md`。

## 6. 与后端边界

- 所有业务 HTTP 走 `UGB_API_BASE_URL`。  
- 鉴权 / 字段：`docs/13a-route-authorization.md`。  
- 联调：后端 ready 后，客户端真机点关键路径；改 DTO 须双端同步。  
- 商城：只认 `docs/12`。

## 7. 坑

见 `memory/pitfalls.md`（TIM 6014、大 ID String、沙粒 0×0 气泡等）。UI 属性先查 `reference/`。  
Gradle 中国大陆：settings Aliyun repos + `scripts/ci/setup-gradle-mirrors.sh`。
