# 故障速查表

> **用途**: 现象 → 位置 → 诊断命令 → 修复入口（运维 + AI 30 秒定位）  
> **适用对象**: 值班、Agent 排障  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 中高（常见路径已核对代码落点；未覆盖的症状写 TODO）

开篇三句：按症状找行，先诊断再改代码。定位见 `docs/ops/code-map.md`。修完跑 verify；有代码/功能修复才更新 `PROGRESS.md`。导航：`docs/00-INDEX.md` §B5。  
**新运维上手 / 值班总览**：`docs/ops/ops-onboarding.md`（探活、告警、5 步排障）。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 标准流程 |
| §2 | 速查表 |
| §3 | 升级条件 |

## 1. 标准流程

```
现象 → 本表锁定候选
 → scripts\diagnose\diagnose.ps1（或 ready-check）
 → docs/ops/code-map.md 打开文件
 → 最小复现 → 最小修复
 → scripts\build\verify-*.ps1 → 更新 PROGRESS
```

## 2. 速查表

| 现象 | 最可能位置 | 诊断 | 修复入口 |
|---|---|---|---|
| App 无法安装 / 构建失败 | `ugb-android/` Gradle | `scripts\build\verify-android.ps1`；读终端末尾 | `gradle/libs.versions.toml`、报错模块 `build.gradle.kts`（只读分析后改源） |
| 白屏 / 闪退进主页 | `MainActivity` `SplashActivity` 启动链路 | logcat：`adb logcat -d \| findstr /i "AndroidRuntime ge.mo.lin"` | `docs/14-ui-motion.md`；`feature/main` |
| 登录失败 / 一直固定码 | `internal/auth`；`UGB_SMS_PROVIDER` | `scripts\diagnose\ready-check.ps1`；查服务器 `.env` 键名（勿抄值） | `docs/specs/auth-login.md`；`PROGRESS` B1 |
| 接口 401 / 反复踢下线 | `internal/auth` 会话；客户端 token 存储 | 复现后抓响应码；`docs/13` floor | `common/network` 刷新逻辑；`docs/13a` |
| 接口 5xx / 公网不可用 | 部署 / OpenResty / 容器 | `scripts\diagnose\diagnose.ps1`；SSH 看容器（需密钥） | `ugb-server/deploy/deploy.ps1`；`docs/07` |
| Ready 失败 | `ugb-server` 健康检查 | `scripts\diagnose\ready-check.ps1` | 查迁移 floor、DB/Redis 连通（`.env` 键） |
| 聊天发不出 / 6014 | TIM 未登录 | 确认 `common/realtime` 登录态 | `docs/05-tuikit-integration.md`；`memory/pitfalls.md` |
| 消息删除无动画 | `ChatSandView` / 0×0 气泡 | 复现删除；看是否瞬间消失 | `docs/specs/chat-im.md`；pitfalls |
| BottomSheet 按住返回底变黑 / 悬空 | Dialog `navigationBarColor` 透明 + 预测返回合成 | 左缘滑入按住不松；看底是否纯黑 | **`docs/ops/bottomsheet-predictive-back.md`** · `UgbSheets`（导航栏=面板色，show 后重钉） |
| 语聊房进不去 / RTC | party + TRTC | ready 正常但进房失败 → R02 | `docs/specs/voiceroom.md`；`docs/13` R02 |
| 支付失败 | `internal/pay` + 微信证书 | 查 `UGB_WECHAT_PAY_*` 是否启用；资质 B3 | `docs/specs/wallet-pay.md`；`docs/ops/credentials-ledger.md` |
| 图片 / 私有媒体 404 | 媒体鉴权 / 归属 | 对比公开 vs 私有 URL | `docs/13` R09；upload handlers |
| 部署脚本失败 | `deploy.ps1` SSH/打包 | 本地 `deploy.ps1 -PackageOnly` | `scripts\deploy\deploy-server.ps1`；确认 `~\.ssh\id_ed25519_1panel` |
| PowerShell 脚本报错 | PS 5.1 语法 | 用 `-File` 跑；勿依赖 bash | `reference/powershell-5.1-syntax-reference.md` |
| 迁移版本不符 | `migrations/embed.go` | 读 `LatestVersion` | `docs/08`；禁止降 floor |

## 3. 与自治闭环

客户端功能验收的设备侧步骤、截图铁律、adb 手册见 **`docs/workflow/android-autonomous-loop.md`**（勿与本表重复维护长流程）。本表保留全栈症状索引。

## 4. 升级条件

- 双机 / 正式短信 / 真支付 / 全 OEM：见 `docs/13` R01–R15，未满足前不要标 DONE。  
- OEM 特有崩溃码：有新样本时追加本表一行；无样本不预写空表。  
