<div align="center">

# Gemorin IM

### Social · Voice Room · Instant Messaging · Live Ops

**Android · Go API · Web Admin · Product Site**

即时通讯 × 社交 × 语聊 × 虚拟经济 — 单体仓库（Monorepo）

<br/>

| 面 | 现网 |
|:---|:---|
| App API | `https://minip.jsxzygb.com/ugb-api` |
| 管理端 | `https://minip.jsxzygb.com/ugb-admin/` |
| 官网 / APK | `https://minip.jsxzygb.com/` · [`/download/GemorinIM-android-latest.apk`](https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk) |
| 包名 | `ge.mo.lin` |
| Schema | **112**（`ugb-server/migrations/embed.go`） |
| 工具链 | Go **1.26.10** · Gradle **9.5** / AGP **9.3.2** · JDK **17** |

<br/>

| 先读 | 干什么 |
|:---|:---|
| **本 README** | 产品全貌 · 功能地图 · 从零搭起 · 构建部署 |
| [`AGENTS.md`](AGENTS.md) | 铁律 · NEVER · 零干预 · 客户端闭环 · 服务端自部署 |
| [`docs/00-INDEX.md`](docs/00-INDEX.md) | **唯一任务导航**（意图 → 文件；含 §B4a CI/CD） |
| [`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) | 关键词 / Activity / `internal` / workflows 精定位 |
| [`PROGRESS.md`](PROGRESS.md) | 完成度 · 交接区 · BLOCKED（**禁记纯文档**） |

</div>

---

## 目录

1. [60 秒读懂仓库](#1-60-秒读懂仓库)
2. [产品与五 Tab](#2-产品与五-tab)
3. [全部主要功能](#3-全部主要功能)
4. [系统架构](#4-系统架构)
5. [仓库地图](#5-仓库地图)
6. [技术栈](#6-技术栈)
7. [从零搭起一模一样的开发环境](#7-从零搭起一模一样的开发环境)
8. [构建与验证](#8-构建与验证)
9. [部署到生产](#9-部署到生产)
10. [Gitea Actions 全自动 CI/CD](#10-gitea-actions-全自动-cicd)
11. [接口域与响应约定](#11-接口域与响应约定)
12. [开发铁律（摘要）](#12-开发铁律摘要)
13. [排障 · 容灾 · 文档地图](#13-排障--容灾--文档地图)

---

## 1. 60 秒读懂仓库

```text
目标 → docs/00-INDEX.md §B → FILE-LOCATOR / PROGRESS 交接区 → AGENTS.md
     → 最小改码
     → 客户端可见：真机闭环（有截图）｜后端行为：本会话自部署 + /ready
     → 合入 main：Gitea 按 paths 再跑 CI→CD
```

| 角色 | 目录 | 一句话 |
|:---|:---|:---|
| Android 客户端 | `ugb-android/` | 五 Tab 社交 App（Kotlin） |
| Go API | `ugb-server/` | App 唯一自建后端（Gin · 双副本 + LB） |
| Web 管理端 | `ugb-admin/` | 运营 / 审核 / 资金 / 客服（React） |
| 产品官网 | `ugb-office/` | 品牌站 + APK 下载入口 |
| iOS 复刻 | `ugb-ios/` | **与仓根进度隔离**；勿污染 `PROGRESS.md` |

**零干预**：开发默认自决 · 自验 · 自部署；禁止用「要不要部署 / 装机？」代替动手。  
**唯一可停**：触犯 NEVER、仓外 BLOCKED、主机/设备不可达、用户本回合明确叫停。

---

## 2. 产品与五 Tab

**Gemorin IM**（工程名 UGB / 游个伴）= 交友 + 广场动态 + 语聊房 + 私聊 IM + 我的（钱包 / 会员 / 周边商家 / 设置）。

壳：`SplashActivity` → `MainActivity`；未登录 → `LoginMainActivity`。  
文案：**简体中文**。底栏顺序固定（左 → 右）：

| Tab | 用户感知 | 实现 |
|:---|:---|:---|
| **交友** | 用户卡片、筛选、一起玩 | `FriendFragment` |
| **广场** | 关注 / 动态 / 同城、发帖 | `TrendFragment` |
| **首页** | 语聊房推荐、建房、搜索 | `VoiceRoomRecommendFragment` |
| **消息** | 会话列表、通知入口 | `MessageFragment` |
| **我的** | 资料、钱包、会员、访客、设置、周边商家 | `NewMineFragment` |

旁路产品面：

| 面 | 路径 | 仓内 |
|:---|:---|:---|
| Web 管理端 | `/ugb-admin/` | `ugb-admin/` |
| 产品官网 | `/` | `ugb-office/` |
| 正式 APK | `/download/GemorinIM-android-latest.apk` | CD：`deploy-android-apk.sh` |

完成度以 [`PROGRESS.md`](PROGRESS.md) 为准。仓外依赖（正式短信、APP 支付资质、人脸厂商等）见 §BLOCKED。

---

## 3. 全部主要功能

> 下列为**产品能力地图**（给人一眼看出「这是大项目」）。字段 / HTTP 真相以源码为准：`ApiService.kt` + `ugb-server/internal/<域>`。

### 3.1 账号与资料

| 能力 | 说明 | 规格 / 落点 |
|:---|:---|:---|
| 短信 / 密码登录 | 会话、刷新、踢下线；开发环境可用固定验证码 | `docs/specs/auth-login.md` · `feature/login` · `internal/auth` |
| 资料引导 | 头像 / 昵称 / 城市 / 性别 / 生日等；部分选填 | `feature/login` · `internal/user` |
| 个人主页 | 资料卡、动态杂志卡、聊聊 / 关注 | `feature/mine` · `user` / `social` |
| 真实在线 | Redis presence；VIP「在线隐身」过滤 | `docs/specs/presence-online.md` |
| 访客 / 黑名单 / 关注粉丝 | 社交关系入口 | `docs/specs/visitors.md` · `relation` / `social` |

### 3.2 交友

| 能力 | 说明 |
|:---|:---|
| 推荐卡片流 | 筛选、分页、在线态 |
| 一起玩入口 | 跳转单机 / 双人玩法 |
| 主页互动 | Hi / 关注 / 进私聊 |

### 3.3 广场动态

| 能力 | 说明 | 规格 |
|:---|:---|:---|
| 三栏流 | 关注 / 动态 / 同城 | `docs/specs/trends.md` |
| 发帖 | 图文 · MP4≤64MiB · 可选语音附件（与视频互斥） | 同上 |
| 互动 | 点赞、评论（图/语音）、分享、删除 | 同上 |
| 图片安审 | COS + CI；**审后可见**；驳回站内信 | `upload` / `cos` |
| 主页杂志卡 | 我的 / 他人主页动态卡片 | `UgbTrendCardAdapter` |

### 3.4 语聊房（首页）

| 能力 | 说明 | 规格 |
|:---|:---|:---|
| 建房 / 进房 / 搜索 | 一人一间 OPEN 再建可回原房 | `docs/specs/voiceroom.md` |
| 麦位 / 成员 / 设置 | 房主权限、最小化 / 关闭 | `feature/voiceroom` · `internal/party` |
| 房内礼物 | 送礼、飘条、目录 | `internal/gift` |
| 首页推荐 | 房卡列表；真实 RTC 交互 **PARTIAL** | `VoiceRoomRecommendFragment` |

### 3.5 私聊 IM

| 能力 | 说明 | 规格 / 落点 |
|:---|:---|:---|
| 会话列表 / 未读 | TIM 登录 + UserSig | `docs/specs/chat-im.md` · `docs/05` |
| 图文语 / 表情 | 图/视频混合多选 ≤10；贴表情 / 反应条 | `ChatActivity` · `ChatReactionPicker` |
| 引用回复 | 内嵌引用卡；wire `「引用·昵称：摘要」\n正文` | `ChatQuoteFormat` |
| **有限 Markdown** | Telegram 风格子集，**仅展示端渲染**（发送仍为原文） | ↓ §3.5.1 · `ChatLimitedMarkdown` |
| **GFM 任务清单** | 整段 `- [ ]` / `- [x]`；**仅发送方可勾选**写回 | `ChatTaskList` |
| HTTPS 链接预览 | OG / `<title>` 卡片（无鉴权 HTTPS） | `ChatLinkPreview` |
| 闪照 | VIP；看完即焚（对端）；禁截屏；不可转发 | `FLASH_IMAGE` · VIP Gate |
| 消息编辑 | 已送达纯文本可原位编辑（revision） | `ChatTextEditPolicy` · `docs/05` |
| 正在输入 | 对端 typing 气泡 | `ChatTypingEmitter` |
| 聊天主题 / 背景 | `ChatThemePalette` 跟随染色 | `common/prefs` |
| 删除沙粒动效 | 气泡粉碎 | `ChatSandView` |
| 历史搜索 | MD3 搜索栏 + 关键词高亮 + 定位闪 | `ChatHistorySearchActivity` |
| 随心涂鸦 | 私聊涂鸦 | `feature/message/doodle` |
| 音视频通话 | CallKit **PARTIAL** | `tuicallkit/` |

#### 3.5.1 私聊有限 Markdown（展示端）

权威实现：`ugb-android/.../feature/mine/ChatLimitedMarkdown.kt`（注释「仅支持」清单）。  
**发送侧发原文**；气泡 / 引用预览 / 搜索摘要在接收侧渲染。代码围栏内不再解析其它标记。

| 语法 | 写法 | 效果 |
|:---|:---|:---|
| 粗体 | `**文字**` | 加粗 |
| 删除线 | `~~文字~~` | 删除线 |
| 剧透遮罩 | `\|\|文字\|\|` | 颗粒蒙住；**点按揭开**（本地记住揭开态） |
| 行内代码 | `` `文字` `` | 等宽；须成对、不跨行；单反引号不触发 |
| 代码块 | ` ``` ` … ` ``` ` | 等宽块；围栏不成对则当普通文本 |
| GFM 表格 | 表头 + `\|---\|` 分隔行 + 数据行 | 独立可横滑表视图；对齐 ` :--- ` / `:---:` / `---:` |
| 任务清单 | 整段每行 `- [ ] text` 或 `- [x] text` | 可勾选卡片（≤20 项 · 单项 ≤200 字）；与 Markdown 表/代码块互斥门禁 |

**刻意不支持**（避免误伤普通聊天）：斜体 `*…*` / `_…_`、标题 `#`、引用 `>`、普通列表、嵌套 HTML 等。  
引用条 / 搜索预览里表格会 **压成一行摘要**（`flattenForPreview`），避免嵌套滚动。

完整行为与坑：[`docs/specs/chat-im.md`](docs/specs/chat-im.md)。

### 3.6 钱包 · 会员 · 支付

| 能力 | 说明 | 规格 |
|:---|:---|:---|
| 双池钱包 | 福利池 / 充值池；流水；日限额 | `docs/specs/wallet-pay.md` |
| 四钻会员 | 蓝 / 红 / 金 / 紫；赠币领取 | `docs/specs/u-coin-membership-redesign.md` |
| VIP 隐私 | 在线隐身、人气/粉丝可见性、禁分享、离线自动回复等 | `internal/vip` |
| 微信支付 | 充值 / 现金开会员；**金额服务端计价**；APP 支付资质受限 | `internal/pay` |
| 福利池运营口径 | 总池 5 亿；前 1000 注册赠币等（见规格） | 同上 |

### 3.7 周边商家（商城）

| 能力 | 说明 | 规格 |
|:---|:---|:---|
| Hub / 店壳 | 用户侧入口文案一律「周边商家」 | **权威 `docs/12`** · `docs/specs/mall.md` |
| 货架 / 下单 / 地址簿 / 订单 | U 币闭环（商家走充值池 + 应付台账） | `feature/mall` · `internal/mall` |
| 入驻申请 | App 申请 → 管理端审核 | 同上 |
| 状态 | 壳 DONE；货架与支付路径见 `PROGRESS`（PARTIAL / 分支待部署项以账本为准） | — |

### 3.8 玩法

| 玩法 | 入口 | 状态（概要） |
|:---|:---|:---|
| 消消乐 Match3 | 交友一起玩 / 首页 | DONE（单机） |
| 五子棋 / 小围棋 / 双人扫雷 | 私聊一起玩 | DONE（1v1） |
| 你画我猜 | 私聊一起玩 | DONE |
| 台球 | 私聊一起玩 | CODE（邀约 + 结算同步） |
| **掼蛋真·2v2** | 匹配大厅（单排 / 组队 / 私人房） | 见 `docs/specs/guandan-2v2.md`；旧 1v1 冻结 |
| 标枪对决 | — | 已下线（API `410`） |

邀请协议：`feature/game/dual/MiniGameInvite` ↔ `internal/minigame/invite.go`（两端 marker 必须同步）。

### 3.9 礼物 · 上传 · 通知 · 其它

| 能力 | 说明 |
|:---|:---|
| 礼物图鉴 / 房内送礼 | SVGA 全屏特效目录；recent 去重 |
| 媒体上传 | 图/音 ≤8MiB；动态视频更大；防路径穿越 |
| 站内公告 / Banner / 启屏 | `notice` · `home` |
| 随缘匹配 | 每日 `fate` |
| App 内客服 | `cs` |
| 敏感词 / 风控 / 举报 | `sensitive` · `risk` · `abuse` |

### 3.10 Web 管理端（运营中台）

约 **14** 个一级域、**70+** 路由（`ugb-admin/src/shell/nav.ts`）。

| 域（摘要） | 能做什么 |
|:---|:---|
| 工作台 | KPI / 经营看板 |
| 用户 | 封禁禁言、调账、会话、密码 |
| 资金 | 流水、关单、福利池 |
| 会员 | 资格、订单、赠币、隐私 |
| 内容 | 动态 / 媒体审核、举报 |
| 语聊 | 房间治理 |
| 客服 | 坐席与配置 |
| 虚拟经济 | 礼物道具 |
| 社交 / IM | 随缘、会话探针、TIM |
| 玩法 | 对局强制结束 |
| 周边商家 | 入驻审核、店铺、商品、订单退款、结算 |
| 系统 | 员工 RBAC、审计、字典、敏感词、健康 |

规格：[`docs/specs/web-admin-console.md`](docs/specs/web-admin-console.md)。

### 3.11 产品官网

品牌长页 · 能力深潜 · 关于 · **Android 下载计数**（`internal/office`）。  
文案 / 下载链：`ugb-office/src/data/site.ts`。

### 3.12 明确不做 / 已下线（禁私自加回）

圈子 Family · 签到任务中心 · 公会 · 宠物家园 · 靓号 / 装扮中心入口等 — 见 `PROGRESS.md` §REMOVED。  
库 `yougeban` 归 **Go 全权**（原 Nest 已下线）；新表优先 `ugb_*`，历史表变更走迁移。

---

## 4. 系统架构

```text
┌──────────────────┐   HTTPS    ┌─────────────────────────────────┐
│  Android App     │───────────►│  OpenResty（边缘）                │
│  ge.mo.lin       │            │  /ugb-api  → Go LB :8080         │
│                  │            │  /ugb-admin → 管理端静态 SPA      │
└──────────────────┘            │  /          → 官网 SPA           │
┌──────────────────┐            │  /download  → 正式 APK           │
│  管理端浏览器     │───────────►│                                 │
│  官网访客         │───────────►└────────────────┬────────────────┘
└──────────────────┘                             │
                                                 ▼
                                    ┌────────────────────────┐
                                    │  ugb-server (Go/Gin)   │
                                    │  ugb-api + ugb-api-2   │
                                    │  + nginx LB            │
                                    └───────────┬────────────┘
                         ┌──────────────────────┼──────────────────────┐
                         ▼                      ▼                      ▼
                      MySQL                  Redis              腾讯云 TIM/TRTC
                   (共享库 yougeban            (App 独立             + COS / CI
                    · 仅增 ugb_*)              DB/前缀)
```

| 项 | 值 |
|:---|:---|
| 生产主机 | `root@124.220.198.219`（路径见 `docs/ops/` · `server-handoff/`） |
| 运行根 | `/opt/200gb-ssd/ugb-server/` |
| 迁移 | embed SQL；`LatestVersion` 现网 **112** |
| 池上限（常用） | MySQL MaxOpen ≤24；Redis ≤128；LB keepalive 2048 |

---

## 5. 仓库地图

```text
<repo-root>/
├── AGENTS.md                 ★ 规则唯一事实源
├── CLAUDE.md                 Claude 加载序（@AGENTS）
├── PROGRESS.md               ★ 产品/代码进度（禁记纯文档）
├── README.md                 ← 你在这里
├── .gitea/workflows/         Gitea Actions（security + 四域 pipeline）
│
├── ugb-android/              Kotlin 客户端 · ge.mo.lin
│   ├── app/src/main/java/ge/mo/lin/
│   │   ├── feature/{login,friend,trend,main,message,mine,voiceroom,game,mall,gift,web}
│   │   └── common/{network,realtime,presence,prefs,ui,…}
│   └── tuicallkit/ tuilivekit/ atomic_x/   vendored IM/RTC UI
│
├── ugb-server/               Go API
│   ├── cmd/server/           入口
│   ├── internal/             业务域（auth/user/party/chat/trend/wallet/vip/mall/admin/…）
│   ├── migrations/           embed SQL · LatestVersion
│   └── deploy/               Docker · compose · lb · ugb_deploy.sh
│
├── ugb-admin/                React 管理端
├── ugb-office/               产品官网
├── ugb-ios/                  iOS 复刻（进度隔离）
│
├── docs/
│   ├── 00-INDEX.md           ★ 任务导航
│   ├── FILE-LOCATOR.md       ★ 文件精定位
│   ├── product-overview.md   产品形态
│   ├── conventions/          质量杠 · 目录宪法 · 进度写法
│   ├── workflow/             零干预 · 闭环 · 自部署 · gitea-cicd
│   ├── specs/                功能契约
│   ├── adr/                  架构决定
│   └── ops/                  排障 · 容灾 · 凭证 · gitea-actions
│
├── scripts/
│   ├── bootstrap/            prepare-env
│   ├── build/                verify-*.{ps1,sh}
│   ├── ci/                   secret-scan · npm-cn · SDK/gradle mirrors
│   ├── android/              真机闭环
│   ├── deploy/               deploy-*.{ps1,sh} · lib/ssh · smoke
│   ├── diagnose/             ready / metrics
│   ├── stress/               万级长连接 · 写满载
│   └── README.md             脚本台账
│
├── server-handoff/           换机灾备 · 压测 stamp
├── evidence/                 真机/压测证据（大图默认 gitignore）
├── memory/                   决策 / 坑 / 词表
├── reference/                平台摘录（防幻觉）
└── .agents/                  skills · cursor/claude/codex 配置
```

子系统细节：各目录 `README.md`。任意文件定位：`docs/00-INDEX.md` → `docs/FILE-LOCATOR.md`。

---

## 6. 技术栈

| 层 | 技术 |
|:---|:---|
| Android | Kotlin · AGP **9.3.2** · Gradle **9.5** · daemon JDK **17** · minSdk 24 / target·compile 37 · Retrofit · Coil · TIM/TRTC（vendored） |
| Server | Go **1.26.10** · Gin · GORM · MySQL · Redis · embed migrations（**112**） |
| Admin | React 19 · Vite 8 · TypeScript · Ant Design 5 · TanStack Query · Zustand · ECharts |
| Office | Vite / React · Framer Motion · Lenis |
| 边缘 | OpenResty（API 反代 · 静态 SPA · APK） |
| 脚本 | **PowerShell 5.1**（本机）+ **bash**（Gitea Runner / Linux CD） |
| CI/CD | 内网 Gitea Actions · 策略 **2A**（`main` + paths → CI 绿后自动 CD） |

---

## 7. 从零搭起一模一样的开发环境

目标：在新机器上 clone 后，能编过客户端与服务端、连上现网 API、具备部署资格。权威长文：[`docs/ops/disaster-recovery.md`](docs/ops/disaster-recovery.md)。

### 7.1 预装（无法进 Git）

| 工具 | 要求 |
|:---|:---|
| Windows 10+ · PowerShell **5.1** | 本仓脚本按 5.1 编写 |
| JDK **17+** | 设 `JAVA_HOME`；Android 构建强制 daemon 17 |
| Android SDK | `compileSdk` 37；`ugb-android/local.properties` → `sdk.dir=...` |
| Go | **与 `ugb-server/go.mod` 一致（1.26.10）**；勿为迁就本机改 go.mod |
| Node.js 22 + npm | 改 / 部署 admin、office |
| adb · Git · OpenSSH | 真机验收与部署 |
| （仅生产机） | Docker · MySQL · Redis · OpenResty — 见 `server-handoff/MANIFEST.txt` |

### 7.2 Clone 与校验

```powershell
# 1) clone（内网 Gitea 或你有权限的镜像远程）
git clone <your-remote-url> Test
cd Test

# 2) 校验工具链 + 关键灾备文件是否就位（不打印密钥）
powershell -NoProfile -File .\scripts\bootstrap\prepare-env.ps1
```

### 7.3 密钥与本地配置（真值永不进公开文案）

| 材料 | 位置 | 说明 |
|:---|:---|:---|
| 服务端环境 | `ugb-server/.env` | 键名见 `.env.example`；生产另有 `/opt/200gb-ssd/ugb-server/.env` |
| 微信支付证书 | `ugb-server/certs/wechat/` | 灾备副本在 `server-handoff/` |
| Android SDK | `ugb-android/local.properties` | 仅本机；含 `sdk.dir` |
| 正式签名 | `keystore.properties` + `app/ugb-release.jks` | **永不进 Git**；CI 用 Gitea Secrets |
| SSH 部署钥 | `%USERPROFILE%\.ssh\shanghai_cvm_ugb.pem`（或脚本候选） | 台账：`docs/ops/credentials-ledger.md` |

缺材料时按 [`credentials-ledger.md`](docs/ops/credentials-ledger.md) 从**本机离线备份 / 生产机 / Gitea Secrets** 恢复——**禁止**把真值写进 Markdown 或聊天。

### 7.4 一键编过（对齐「能构建」）

```powershell
powershell -NoProfile -File .\scripts\build\build-all.ps1
# 或分端：
powershell -NoProfile -File .\scripts\build\verify-android.ps1
powershell -NoProfile -File .\scripts\build\verify-server.ps1
```

```powershell
# 探活现网（证明网络与证书链 OK）
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
# → GET https://minip.jsxzygb.com/ugb-api/ready
```

### 7.5 真机跑起客户端

```powershell
# 确认 adb devices 有设备
powershell -NoProfile -File .\scripts\android\env-check.ps1
powershell -NoProfile -File .\scripts\android\build-install.ps1
```

客户端默认 API：`https://minip.jsxzygb.com/ugb-api`（`BuildConfig.UGB_API_BASE_URL`）。  
**可见 UI 改动**必须走闭环截图（§8.2），无证据不算完成。

### 7.6 管理端 / 官网本地

```powershell
cd ugb-admin
npm install
npm run dev
# http://localhost:5173/ugb-admin/  （代理约定见 ugb-admin/README.md）
```

```powershell
cd ugb-office
npm install
npm run dev
```

### 7.7 检查清单（开发机齐套）

- [ ] `prepare-env.ps1` 退出码 0  
- [ ] `ugb-android/local.properties` 含有效 `sdk.dir`  
- [ ] `ugb-server/.env` 与微信证书存在（若你要本地起服务或部署）  
- [ ] `verify-android` / `verify-server` 绿  
- [ ] `ready-check` 公网 200  
- [ ]（部署）SSH 钥可用 → `deploy-server.ps1` 成功  

换机复刻生产栈：[`docs/ops/disaster-recovery.md`](docs/ops/disaster-recovery.md) + [`server-handoff/MANIFEST.txt`](server-handoff/MANIFEST.txt)。

---

## 8. 构建与验证

全部命令默认在**仓库根**执行。

### 8.1 Android

| 目的 | 命令 |
|:---|:---|
| 本机仅编译 | `powershell -NoProfile -File .\scripts\build\verify-android.ps1` |
| 编译 + 装真机 | `powershell -NoProfile -File .\scripts\android\build-install.ps1` |
| CI 权威（Linux） | `bash scripts/build/verify-android.sh`（debug + 单测 + releaseValidation；**无正式 jks**） |
| 正式签名包 | 本地 `gradlew :app:assembleRelease`（需 jks）；或 Actions CD |

中国大陆：settings Aliyun 镜像 · `scripts/ci/setup-gradle-mirrors.sh` · daemon JDK **17**（禁 foojay 拉 Temurin 25）。

### 8.2 Android 自治闭环（可见改动 · 强制）

```powershell
powershell -NoProfile -File .\scripts\android\env-check.ps1
powershell -NoProfile -File .\scripts\android\verify-loop.ps1 -EvidenceDir .\evidence\YYYY-MM-DD\<需求名>
```

规范：[`docs/workflow/android-autonomous-loop.md`](docs/workflow/android-autonomous-loop.md)。  
**无截图证据不得声称客户端完成。**

### 8.3 Go 服务端

| 目的 | 命令 |
|:---|:---|
| 本机 | `powershell -NoProfile -File .\scripts\build\verify-server.ps1` |
| CI 权威 | `bash scripts/build/verify-server.sh`（gofmt/vet/test/build + embed 与 sql 对齐） |

`GOPROXY=https://goproxy.cn,direct`（CI / Dockerfile 已用）。

### 8.4 管理端 / 官网

```bash
bash scripts/build/verify-admin.sh    # npm-cn → lint + build；断言 base='/ugb-admin/'
bash scripts/build/verify-office.sh
```

`scripts/ci/npm-cn.sh`：npmmirror + `npm ci` 重试；`npm audit` 默认告警（`UGB_NPM_AUDIT_STRICT=1` 才硬失败）。

---

## 9. 部署到生产

> **双通道**  
> 1）Agent / 开发者**本会话**改完行为 → 立刻 `deploy-*.ps1`（零请示）  
> 2）合入 `main` 且 paths 命中 → Gitea CI 绿后自动 bash CD  
> 规范：[`server-autodeploy.md`](docs/workflow/server-autodeploy.md) · [`ai-full-automation.md`](docs/workflow/ai-full-automation.md)

### 9.1 后端（行为变更 · 强制）

```powershell
powershell -NoProfile -File .\scripts\build\verify-server.ps1
powershell -NoProfile -File .\scripts\deploy\deploy-server.ps1
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
```

```bash
# Linux / Gitea Actions 权威
bash scripts/build/verify-server.sh
bash scripts/deploy/deploy-server.sh
```

| 要点 | 说明 |
|:---|:---|
| Ready | `GET https://minip.jsxzygb.com/ugb-api/ready` |
| 失败 | 脚本尝试 `ugb_deploy.sh --rollback`（同样滚动）→ 复验 ready |
| 零停机 | **逐台滚动**：摘 upstream → 排水 → 单副本重建 → 回挂；迁移须向前兼容 |
| 仅打包 | `-PackageOnly` / `--package-only` **≠ 交付** |
| 迁移 | bump `LatestVersion` 后必须部署；生产 `.schema-version` 对齐 |
| 红线 | 勿毁 OpenResty/生产数据；新表优先 `ugb_*`；历史表走迁移 |

### 9.2 管理端 · 官网 · APK

```powershell
powershell -NoProfile -File .\scripts\deploy\deploy-admin.ps1
powershell -NoProfile -File .\scripts\deploy\deploy-office.ps1
```

```bash
bash scripts/deploy/deploy-admin.sh
bash scripts/deploy/deploy-office.sh          # rsync exclude：ugb-admin/ download/ 404.html
bash scripts/deploy/deploy-android-apk.sh     # Secrets 注入正式 jks → latest.apk
```

冒烟：`/ugb-admin/` · `/` · `/download/GemorinIM-android-latest.apk` → 200/304/206。

### 9.3 诊断

```powershell
powershell -NoProfile -File .\scripts\diagnose\diagnose.ps1
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
powershell -NoProfile -File .\scripts\diagnose\metrics-check.ps1
```

---

## 10. Gitea Actions 全自动 CI/CD

| 工作流 | 触发（摘要） | CI | CD（仅 `main`） |
|:---|:---|:---|:---|
| `ci-security.yml` | 任意 push/PR | 密钥扫描 · workflow 契约 · 大二进制 | 无 |
| `pipeline-server.yml` | `ugb-server/**` 等 | Go 门禁 + Docker 镜像门禁 | `deploy-server.sh` |
| `pipeline-admin.yml` | `ugb-admin/**` 等 | npm lint/build | `deploy-admin.sh` |
| `pipeline-office.yml` | `ugb-office/**` 等 | npm lint/build | `deploy-office.sh` |
| `pipeline-android.yml` | `ugb-android/**` 等 | SDK + Gradle CI | Secrets 签名 → 上传 APK |

- Runner：内网 `git.zgugb.com:3001` · labels `ugb-linux`  
- Secrets：`PROD_SSH_*` · `ANDROID_*`（**永不进 Git**）  
- 运维手册：[`docs/ops/gitea-actions.md`](docs/ops/gitea-actions.md)  
- 章程：[`docs/workflow/gitea-cicd.md`](docs/workflow/gitea-cicd.md)  
- 触发表：[`docs/00-INDEX.md`](docs/00-INDEX.md) **§B4a**

**不含 iOS**（无对应 workflow）。

---

## 11. 接口域与响应约定

公网基址：`https://minip.jsxzygb.com/ugb-api`。  
探活：`GET /ready` · 指标：`GET /metrics`（公网 403，主机回环或经 SSH 取数，见 `docs/ops/prometheus-metrics.md`）。

### 11.1 客户端业务域（`internal/*`）

| 域 | 包 | 能力 |
|:---|:---|:---|
| 认证 | `auth` | 短信/密码、刷新、踢下线 |
| 用户 / 关系 | `user` · `relation` · `social` | 资料、关注、访客、拉黑 |
| 在线 | `presence` | 心跳与隐身过滤 |
| 广场 | `trend` · `post` | 动态流、评论、同城 |
| 语聊 | `party` | 房间、麦位、成员 |
| 私聊 / IM | `chat` · `im` · `sticker` | 会话、UserSig、回调、贴纸 |
| 钱包 / 支付 / 会员 | `wallet` · `pay` · `vip` | 双池、微信回调、四钻与隐私 |
| 礼物 / 商城 | `gift` · `mall` | 送礼、周边商家 |
| 上传 / COS | `upload` · `cos` | 媒体与安审 |
| 管理端 | `admin` | `/api/ugb/admin/*` |
| 官网 | `office` | 下载计数 |
| 玩法 | `gomoku` · `littlego` · `mines` · `drawguess` · `pool` · `guandan` · `matchmaking` · `minigame` … | 对局与匹配 |
| 其它 | `notice` · `home` · `cs` · `fate` · `risk` · `sensitive` · `abuse` | 运营与风控 |

全包名单：[`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) §4。

### 11.2 管理端信封

成功：

```json
{ "data": { }, "meta": { "requestId": "...", "timestamp": "..." } }
```

失败：

```json
{ "error": { "code": "SOME_CODE", "message": "..." } }
```

鉴权：`Authorization: Bearer <staff-token>`（支持 MFA）。

---

## 12. 开发铁律（摘要）

完整条文只认 [`AGENTS.md`](AGENTS.md)。

| # | 铁律 |
|:---|:---|
| 1 | 安全 / 质量服从 `docs/conventions/`；**图片四角圆角**；返回键无圆底；顶栏标题整栏居中 |
| 2 | 契约 → `docs/`；产品代码状态 → `PROGRESS.md`（**禁记纯文档**）；导航 → `docs/00-INDEX.md` |
| 3 | 新表优先 `ugb_*`；历史表变更走迁移（Nest 已下线，勿再当活依赖） |
| 4 | 底栏顺序固定；文案简体中文 |
| 5 | 用户 ID 用 String；TIM wire 与业务 ID 分离 |
| 6 | 支付服务端计价；上传防路径穿越；需登录必鉴权 |
| 7 | 客户端可见 → **§7 闭环有截图**；服务端行为 → **§7.5 自部署 + ready** |
| 8 | git commit / push **仅当用户明确要求** |
| 9 | 禁毁设备；`pm clear` 仅限包 `ge.mo.lin` 且闭环必需 |

---

## 13. 排障 · 容灾 · 文档地图

```text
现象 → docs/ops/troubleshooting.md → docs/ops/code-map.md → FILE-LOCATOR
    → 修复 → §7 / §7.5 验证 → PROGRESS（仅功能改动）
```

| 主题 | 打开 |
|:---|:---|
| 排障 | [`docs/ops/troubleshooting.md`](docs/ops/troubleshooting.md) |
| 代码地图 | [`docs/ops/code-map.md`](docs/ops/code-map.md) |
| 容灾换机 | [`docs/ops/disaster-recovery.md`](docs/ops/disaster-recovery.md) |
| 凭证台账（无明文） | [`docs/ops/credentials-ledger.md`](docs/ops/credentials-ledger.md) |
| Gitea 运维 | [`docs/ops/gitea-actions.md`](docs/ops/gitea-actions.md) |
| 高并发 | [`docs/specs/high-concurrency.md`](docs/specs/high-concurrency.md) · `scripts/stress/` |
| 任务导航 | [`docs/00-INDEX.md`](docs/00-INDEX.md) |
| 文件精定位 | [`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) |
| 产品形态 | [`docs/product-overview.md`](docs/product-overview.md) |
| 质量杠 | [`docs/conventions/ai-quality-bar.md`](docs/conventions/ai-quality-bar.md) |
| 目录宪法 | [`docs/conventions/vibe-layout.md`](docs/conventions/vibe-layout.md) |
| Go 总规 | [`docs/07-go-backend-design.md`](docs/07-go-backend-design.md) |
| 库表解耦 | [`docs/08-go-db-decoupling.md`](docs/08-go-db-decoupling.md) |
| 商城权威 | [`docs/12-mall-platform-design.md`](docs/12-mall-platform-design.md) |
| 安全 / 鉴权 | [`docs/13-security-hardening.md`](docs/13-security-hardening.md) · [`docs/13a-route-authorization.md`](docs/13a-route-authorization.md) |

---

<div align="center">

**权威分层（冲突时自上而下）**

`AGENTS.md` ＞ `docs/00-INDEX.md` ＞ `PROGRESS.md` ＞ conventions ＞ specs / ADR ＞ 源码细节

本 README 负责「大图景 + 搭环境 + 发布」；日常任务跳转仍以 **INDEX** 为准。

<br/>

<sub>Gemorin IM · `ge.mo.lin` · Go 1.26.10 · schema 112 · Gitea Actions</sub>

</div>
