# 产品形态总览

> **用途**: 让 AI/新人一眼知道产品长什么样、核心流程与模块  
> **适用对象**: 任何接手会话第 1 分钟  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（对齐代码 + `PROGRESS.md`；字段以源码为准）

开篇三句：**Gemorin IM**（工程名 UGB / 游个伴）= 社交 + 语音房 + IM 的 Android App，自建 Go API，另有 Web 管理端与产品官网。  
读完应能说出五 Tab、主流程、四端边界与「推 main 会自动发布」。完成度见 `PROGRESS.md`；导航见 `docs/00-INDEX.md`。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 一句话与阶段 |
| §2 | 用户可见结构 |
| §3 | 核心流程 |
| §4 | 技术结构 |
| §5 | 完成度与导航 |

## 1. 一句话与阶段

- **产品**: Gemorin IM — 交友 / 广场动态 / 语聊房 / 私聊 / 我的（钱包会员商城）。  
- **阶段**: 主体能力维护迭代；生产 schema **112**；Gitea Actions 全栈 CI/CD 已接通。  
- **不做什么**: 不复刻旧 CUCU App；不改 yougeban-api / Nest 表结构；**iOS 复刻不进本仓主进度**（见 `ugb-ios/`）。

## 2. 用户可见结构

底栏固定（左→右）：

| Tab | 用户感知 | 实现 Fragment |
|---|---|---|
| 交友 | 用户卡片、筛选、一起玩入口 | `FriendFragment` |
| 广场 | 关注 / 动态 / 同城 | `TrendFragment` |
| 首页 | 语聊房推荐、建房 | `VoiceRoomRecommendFragment` |
| 消息 | 会话列表、通知入口 | `MessageFragment` |
| 我的 | 资料、钱包、会员、设置、访客等 | `NewMineFragment` |

壳：`SplashActivity` → `MainActivity`；未登录 → `LoginMainActivity`。  
文案：简体中文。聊天与部分设置页跟随 `ChatThemePalette`。  
视觉：现代圆润；图片四角圆角；顶栏返回统一 `Widget.Ugb.BackButton`（质量杠 §5.5–§5.6）。

**旁路产品面**

| 面 | 现网路径 | 仓内 |
|---|---|---|
| Web 管理端 | `/ugb-admin/` | `ugb-admin/` |
| 产品官网 | `/` | `ugb-office/` |
| Android APK | `/download/GemorinIM-android-latest.apk` | CD=`scripts/deploy/deploy-android-apk.sh` |

## 3. 核心流程（用户路径）

| 流程 | 路径摘要 |
|---|---|
| 登录 | 短信或密码 → 资料引导（若需要）→ 主壳 |
| 进房 | 首页房卡 / 搜索 → 语聊房会话页 |
| 私聊 | 消息列表 / 主页聊聊 → `ChatActivity` |
| 发动态 | 广场发帖 → 动态流 / 详情 |
| 钱包 | 我的 → 钱包 / 充值（微信支付受资质约束） |
| 商城 | 我的 / Hub → `feature/mall`（权威 `docs/12`） |

## 4. 技术结构

```
Android (Kotlin · Gradle 9.5 / AGP 9.3.2 · minSdk 24 · target/compile 37)
  → HTTPS https://minip.jsxzygb.com/ugb-api
  → OpenResty → 127.0.0.1:8080 ugb-server (Go 1.26.10 · Gin · 双副本+lb)
       → MySQL（共享库 yougeban · 仅 ugb_* 新表）
       → Redis（App 独立 DB/前缀，见 docs/08）
TIM / CallKit / LiveKit：vendored 模块 + common/realtime
Web：ugb-admin（/ugb-admin/）· ugb-office（/）
CI/CD：内网 Gitea Actions · main + paths → 自动部署（INDEX §B4a）
```

分册：`ugb-android/README.md` · `ugb-server/README.md` · `ugb-admin/README.md` · `ugb-office/README.md`。

## 5. 完成度与导航

不要在本文复制长表。以 `PROGRESS.md` §SNAPSHOT / DELTA 为准。  

| 要找 | 打开 |
|---|---|
| 任务路由 | `docs/00-INDEX.md` |
| 文件精定位 | `docs/FILE-LOCATOR.md` |
| 自动发布 | `docs/00-INDEX.md` §B4a · `docs/ops/gitea-actions.md` |
| 目录宪法 | `docs/conventions/vibe-layout.md` |
| 质量杠 | `docs/conventions/ai-quality-bar.md` |
