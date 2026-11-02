# 产品形态总览

> **用途**: 让 AI/新人一眼知道产品长什么样、核心流程与模块  
> **适用对象**: 任何接手会话第 1 分钟  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高（对齐 `PROGRESS.md`；细节以代码为准）

开篇三句：UGB = 社交 + 语音房 + IM 的 Android App，后端自建 Go API。读完应能说出五 Tab、主流程与栈边界。完成度见 `PROGRESS.md`；导航见 `docs/00-INDEX.md`。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 一句话与阶段 |
| §2 | 用户可见结构 |
| §3 | 核心流程 |
| §4 | 技术结构 |
| §5 | 完成度指针 |

## 1. 一句话与阶段

- **产品**: 游个伴（UGB）— 交友 / 广场动态 / 语聊房 / 私聊 / 我的（钱包会员商城）。  
- **阶段**: N 系列收官维护（M0–M9 基线已完成）。  
- **不做什么**: 不复刻旧 CUCU App；不改 yougeban-api 容器。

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
文案：简体中文。聊天与部分设置页跟随 `ChatThemePalette` 主题。  
视觉：现代圆润；图片四角圆角；**顶栏返回统一关于页样式**（`ic_about_back` 无圆底，质量杠 §5.5）。

## 3. 核心流程（用户路径）

| 流程 | 路径摘要 |
|---|---|
| 登录 | 短信（生产仍可能为 dev 固定码）或密码 → 资料引导（若需要）→ 主壳 |
| 进房 | 首页房卡 / 搜索 → 语聊房会话页 |
| 私聊 | 消息列表 / 主页聊聊 → `ChatActivity`（图文语表情、引用、贴表情） |
| 发动态 | 广场发帖 → 动态流 / 详情 |
| 钱包 | 我的 → 钱包 / 充值（微信支付受资质 BLOCKED 约束） |
| 商城 | 我的入口 → Hub 壳（API 仍 PARTIAL，权威 `docs/12`） |

## 4. 技术结构

```
Android (Kotlin, Gradle 9.5 / AGP 9.3.2, minSdk 24, target/compile 37)
  → HTTPS https://minip.jsxzygb.com/ugb-api
  → OpenResty → 127.0.0.1:8080 ugb-server (Go 1.26.9, Gin)
       → MySQL（共享 yougeban + ugb_*）
       → Redis（UGB 独立前缀/DB，见 docs/08）
TIM / CallKit / LiveKit：客户端 vendored 模块 + common/realtime
```

分册：`ugb-android/README.md`、`ugb-server/README.md`。

## 5. 完成度指针

不要在本文复制长表。以 `PROGRESS.md` §SNAPSHOT / §3 / §8 为准：  
主体能力 DONE；首页真实 RTC、商城 Hub API、正式短信、微信 APP 支付资质、人脸 = PARTIAL/BLOCKED。  

导航：`docs/00-INDEX.md`。目录宪法：`docs/conventions/vibe-layout.md`。
