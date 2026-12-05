<div align="center">

<br/>

# Gemorin IM

### 交友 · 广场 · 语聊房 · 即时通讯 · 虚拟经济

Android 客户端 + 自建 Go 后端 + Web 运营中台 + 品牌官网

<br/>

[![Android](https://img.shields.io/badge/Android-24%2B-3DDC84?style=flat-square&logo=android&logoColor=white)](ugb-android/) [![Kotlin](https://img.shields.io/badge/Kotlin-2.x-7F52FF?style=flat-square&logo=kotlin&logoColor=white)](ugb-android/) [![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)](ugb-server/) [![React](https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black)](ugb-admin/) [![JDK](https://img.shields.io/badge/JDK-21-ED8B00?style=flat-square&logo=openjdk&logoColor=white)](ugb-android/gradle/gradle-daemon-jvm.properties)

[![Monorepo](https://img.shields.io/badge/Repo-Monorepo-374151?style=flat-square)](#05-仓库地图) [![Schema](https://img.shields.io/badge/Schema-112-6366F1?style=flat-square)](ugb-server/migrations/embed.go) [![CI](https://img.shields.io/badge/CI%2FCD-Gitea%20Actions-609926?style=flat-square)](#10-cicd-五条流水线) [![compileSdk](https://img.shields.io/badge/compileSdk-37-0EA5E9?style=flat-square)](#06-技术栈)

</div>

---

**Gemorin IM** 是一个完整形态的社交产品实现：Android 客户端提供五 Tab（交友 / 广场 / 语聊房 / 消息 / 我的），服务端为自建 Go API，另附 Web 运营中台、品牌官网与 iOS 复刻支线。

产品覆盖面接近商业社交应用：卡片式交友、同城与关注信息流、语聊房连麦、私信富媒体、双池钱包与会员、周边商家商城、双人多人小游戏。

需要说明的是：**即时通讯与音视频通话由第三方闭源 SDK 提供**（腾讯云 TIM / TRTC），消息的最终存储位于腾讯云；本仓的 Go 服务端负责鉴权、UserSig 签发、会话状态、回调处理与全部业务数据。详见 [04 · 技术边界](#04-系统架构)。

---

## 目录

| # | 章节 | # | 章节 |
|:--|:--|:--|:--|
| 01 | [项目构成](#01-项目构成) | 08 | [构建与校验矩阵](#08-构建与校验矩阵) |
| 02 | [产品全景](#02-产品全景) | 09 | [发布](#09-发布) |
| 03 | [能力矩阵](#03-能力矩阵) | 10 | [CI/CD 五条流水线](#10-cicd-五条流水线) |
| 04 | [系统架构](#04-系统架构) | 11 | [接口约定](#11-接口约定) |
| 05 | [仓库地图](#05-仓库地图) | 12 | [工程约定](#12-工程约定) |
| 06 | [技术栈](#06-技术栈) | 13 | [文档地图](#13-文档地图) |
| 07 | [本地运行](#07-本地运行) | — | — |

---
## 01 项目构成

| 组成 | 目录 | 形态 | 技术 |
|:--|:--|:--|:--|
| Android 客户端 | `ugb-android/` | 五 Tab 社交 App，`applicationId` `ge.mo.lin` | Kotlin · AGP 9.3.2 · JDK 21 |
| API 服务端 | `ugb-server/` | 双副本 + LB，SQL 全量 embed | Go 1.27 · Gin · GORM |
| Web 运营中台 | `ugb-admin/` | 14 个一级域、70+ 路由 | React 19 · Vite 8 · Ant Design 5 |
| 品牌官网 | `ugb-office/` | 品牌长页 · APK 下载计数 | Vite · React · Framer Motion |
| iOS 复刻 | `ugb-ios/` | 独立进度，不并入主线账本 | Swift |

**运行时依赖的外部服务**（非本仓代码）

| 服务 | 提供方 | 本仓承担的部分 |
|:--|:--|:--|
| 即时通讯 | 腾讯云 TIM（`imsdk-plus`，闭源） | UserSig 签发、登录态同步、外发消息、消息编辑 / 闪照 / 回执的业务状态 |
| 音视频通话 | 腾讯云 TRTC | 通话与语聊房的房间业务逻辑、麦位与成员管理 |
| 支付 | 微信支付 | 服务端计价、回调校验、订单与流水 |
| 对象存储与内容安审 | 腾讯云 COS | 上传校验、安审结果驱动的可见性 |

---

## 02 产品全景

壳层：`SplashActivity` → `MainActivity`；未登录态进入 `LoginMainActivity`。界面文案简体中文，视觉为圆角现代风格。

底栏固定五席（左 → 右）：

| Tab | 用户可见内容 | 实现 |
|:--|:--|:--|
| **交友** | 用户卡片、筛选、一起玩入口 | `FriendFragment` |
| **广场** | 关注 / 动态 / 同城三栏，发帖与互动 | `TrendFragment` |
| **首页** | 语聊房推荐、建房、搜索 | `VoiceRoomRecommendFragment` |
| **消息** | 会话列表、未读、通知入口 | `MessageFragment` |
| **我的** | 资料、钱包、会员、访客、设置、周边商家 | `NewMineFragment` |

### 2.1 界面实拍

<div align="center"><sub>16 张真机截图 · 简体中文 · 按「发现 → 社区 → 消息 → 资产」顺序</sub></div>

<br/>

<div align="center">

<table border="0" cellspacing="12" cellpadding="0">
<tr>
<td align="center" valign="top"><img src="docs/Screenshot/r1-01.jpg" width="196" alt="精选首页"/><br/><sub><b>01</b> · 精选首页</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-03.jpg" width="196" alt="找朋友"/><br/><sub><b>02</b> · 找朋友</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-06.jpg" width="196" alt="随缘匹配"/><br/><sub><b>03</b> · 随缘匹配</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-01.jpg" width="196" alt="一起玩"/><br/><sub><b>04</b> · 一起玩</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/Screenshot/r2-05.jpg" width="196" alt="动态详情"/><br/><sub><b>05</b> · 动态详情</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-04.jpg" width="196" alt="发布动态"/><br/><sub><b>06</b> · 发布动态</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-02.jpg" width="196" alt="消息列表"/><br/><sub><b>07</b> · 消息列表</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-06.jpg" width="196" alt="会话详情"/><br/><sub><b>08</b> · 会话详情</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/Screenshot/r1-07.jpg" width="196" alt="富文本消息"/><br/><sub><b>09</b> · 富文本消息</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-08.jpg" width="196" alt="会话操作"/><br/><sub><b>10</b> · 会话操作</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-04.jpg" width="196" alt="消息操作"/><br/><sub><b>11</b> · 消息操作</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-08.jpg" width="196" alt="聊天设置"/><br/><sub><b>12</b> · 聊天设置</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/Screenshot/r2-02.jpg" width="196" alt="钱包"/><br/><sub><b>13</b> · 钱包</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r1-05.jpg" width="196" alt="礼物面板"/><br/><sub><b>14</b> · 礼物面板</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-03.jpg" width="196" alt="我的主页"/><br/><sub><b>15</b> · 我的主页</sub></td>
<td align="center" valign="top"><img src="docs/Screenshot/r2-07.jpg" width="196" alt="协议与版本"/><br/><sub><b>16</b> · 协议与版本</sub></td>
</tr>
</table>

</div>

---

## 03 能力矩阵

> 以源码为准：客户端 `ApiService.kt`，服务端 `ugb-server/internal/<域>`。

### 3.1 账号与身份

| 能力 | 说明 |
|:--|:--|
| 短信 / 密码登录 | 会话签发、刷新、异地踢下线 |
| 资料引导 | 头像、昵称、城市、性别、生日，部分选填 |
| 个人主页 | 资料卡 + 动态杂志卡 + 关注 / 聊聊 |
| 在线状态 | Redis presence 心跳；VIP 可对他人隐藏在线 |
| 社交关系 | 访客、粉丝、关注、黑名单 |

### 3.2 交友发现

| 能力 | 说明 |
|:--|:--|
| 推荐卡片流 | 筛选、分页、在线态标注 |
| 一起玩入口 | 直通单机或双人玩法 |
| 主页互动 | Hi、关注、进入私聊 |

### 3.3 广场动态

| 能力 | 说明 |
|:--|:--|
| 三栏信息流 | 关注 / 动态 / 同城 |
| 发帖 | 图文；MP4 ≤ 64 MiB；可选语音附件（与视频互斥） |
| 互动 | 点赞、评论（图片 / 语音）、分享、删除 |
| 图片安审 | 上传后审核，通过才可见；驳回走站内信 |
| 主页杂志卡 | 本人与他人的动态卡片墙 |

### 3.4 语聊房

| 能力 | 说明 |
|:--|:--|
| 建房 / 进房 / 搜索 | 一人一间 OPEN；重复建房回到原房 |
| 麦位与成员 | 上麦、下麦、房主权限、成员列表 |
| 房内礼物 | 送礼、飘条、礼物图鉴、SVGA 全屏特效 |
| 推荐位 | 首页房卡列表；房内音视频走 TRTC |

### 3.5 私信

| 能力 | 说明 |
|:--|:--|
| 会话与未读 | TIM 登录后收发；未读聚合、置顶 |
| 富媒体消息 | 图片 / 视频 / 语音 / 表情；混合多选单次 ≤ 10 |
| 表情反应 | 贴表情、反应条 |
| 引用回复 | 内嵌引用卡；wire 格式为「引用·昵称：摘要」换行正文 |
| **Markdown 渲染** | Telegram 风格子集，接收端渲染（见 3.5.1） |
| **任务清单** | 整段 GFM `- [ ]` / `- [x]`；仅发送方可勾选，写回服务端 |
| 链接预览 | HTTPS 链接抓取 OG / `<title>` 生成卡片 |
| 闪照 | VIP 功能；对端阅后即焚、禁截屏、不可转发 |
| 消息编辑 | 已送达的纯文本可原位编辑，保留 revision |
| 正在输入 | 对端 typing 气泡 |
| 聊天主题 | `ChatThemePalette` 染色，气泡与背景跟随 |
| 删除动效 | 气泡粉碎的沙粒粒子效果 |
| 历史搜索 | 关键词高亮与结果定位 |
| 涂鸦 | 手绘涂鸦直接发送 |
| 音视频通话 | CallKit 接入 TRTC |

#### 3.5.1 私信 Markdown 子集

权威实现：`feature/mine/ChatLimitedMarkdown.kt`。**发送端发送原文，渲染只发生在气泡、引用预览与搜索摘要。**

| 语法 | 写法 | 渲染结果 |
|:--|:--|:--|
| 粗体 | `**文字**` | 加粗 |
| 删除线 | `~~文字~~` | 删除线 |
| 剧透遮罩 | `||文字||` | 颗粒遮罩，点按揭开并记住状态 |
| 行内代码 | 单个反引号包裹 | 等宽；须成对，不跨行 |
| 代码块 | 三个反引号围栏 | 等宽块；围栏不成对则按普通文本处理 |
| GFM 表格 | 表头 + 分隔行 + 数据行 | 独立可横滑表格，支持三种对齐 |
| 任务清单 | 每行 `- [ ] 文本` / `- [x] 文本` | 可勾选卡片，≤ 20 项、单项 ≤ 200 字 |

**有意不支持**：斜体、`#` 标题、`>` 引用、普通列表与嵌套 HTML，避免误伤日常聊天文本。

### 3.6 钱包 · 会员 · 支付

| 能力 | 说明 |
|:--|:--|
| 双池钱包 | 福利池与充值池分离；流水、日限额 |
| 四钻会员 | 蓝 / 红 / 金 / 紫四级；赠币领取 |
| VIP 隐私 | 在线隐藏、人气与粉丝可见性、禁止分享、离线自动回复 |
| 微信支付 | 充值、现金开会员；金额由服务端计价，回调对账 |

### 3.7 周边商家

| 能力 | 说明 |
|:--|:--|
| Hub 与店铺页 | 用户侧统一入口，文案「周边商家」 |
| 货架 · 下单 · 地址簿 · 订单 | U 币闭环；商家结算走充值池与应付台账 |
| 入驻申请 | App 内提交，运营中台审核 |

### 3.8 双人 / 多人玩法

| 玩法 | 入口 | 形态 |
|:--|:--|:--|
| 消消乐 | 交友一起玩 / 首页 | 单机 |
| 五子棋 · 小围棋 · 双人扫雷 | 私聊一起玩 | 1v1 |
| 你画我猜 | 私聊一起玩 | 1v1 |
| 台球 | 私聊一起玩 | 邀约与结算同步 |
| 掼蛋 | 匹配大厅 | 2v2：单排 / 组队 / 私人房 |

邀请协议两端 marker 必须一致：`MiniGameInvite` ↔ `internal/minigame/invite.go`。

### 3.9 礼物 · 媒体 · 通知 · 风控

| 能力 | 说明 |
|:--|:--|
| 礼物图鉴与房内送礼 | SVGA 特效目录，最近使用去重 |
| 媒体上传 | 图片 / 音频 ≤ 8 MiB；动态视频上限更高；服务端校验防路径穿越 |
| 公告 · Banner · 启屏 | 运营位统一投放 |
| 随缘匹配 | 每日一次随机相遇 |
| App 内客服 | 会话直连坐席 |
| 敏感词 · 风控 · 举报 | 词库、行为风控、举报工单 |

### 3.10 运营中台

约 14 个一级域、70+ 路由（`ugb-admin/src/shell/nav.ts`）。

| 域 | 能力 |
|:--|:--|
| 工作台 | KPI 与经营看板 |
| 用户 | 封禁、禁言、调账、会话、改密 |
| 资金 | 流水、关单、福利池 |
| 会员 | 资格、订单、赠币、隐私 |
| 内容 | 动态与媒体审核、举报处置 |
| 语聊 | 房间治理 |
| 客服 | 坐席与配置 |
| 虚拟经济 | 礼物与道具 |
| 社交 / IM | 随缘、会话探针、TIM |
| 玩法 | 对局强制结束 |
| 周边商家 | 入驻审核、店铺、商品、订单退款、结算 |
| 系统 | 员工 RBAC、审计、字典、敏感词、健康检查 |

---
## 04 系统架构

```mermaid
graph TD
    A["Android App"] --> R1["OpenResty · /ugb-api"]
    B["运营中台"] --> R2["OpenResty · /ugb-admin"]
    C["官网访客"] --> R3["OpenResty · / 与 /download"]
    R1 --> LB["nginx LB"]
    LB --> S1["ugb-api"]
    LB --> S2["ugb-api-2"]
    S1 --> D1[("MySQL")]
    S2 --> D1
    S1 --> D2[("Redis")]
    S2 --> D2
    S1 --> T2["腾讯云 COS"]
    S2 --> T2
    S1 --> T3["微信支付"]
    S2 --> T3
    A -.-> T1["腾讯云 TIM / TRTC"]
```

### 4.1 数据归属

| 数据 | 存放位置 | 说明 |
|:--|:--|:--|
| 私聊消息本体 | 腾讯云 TIM | 第三方闭源服务，出仓即不可控 |
| 会话状态、外发消息、编辑 / 闪照 / 回执 | 自建 MySQL `chat` · `im` | 本服务端维护，与 TIM 双侧对齐 |
| 用户、广场、语聊房、钱包、订单、会员 | 自建 MySQL | 业务数据全部在本仓 |
| 房间音视频流 | 腾讯云 TRTC | 实时流不经本服务端 |
| 图片 / 视频文件 | 腾讯云 COS | 安审结果决定可见性 |
| 在线状态 | 自建 Redis | 心跳与过滤 |

> 结论：业务数据可以完全自持；**即时消息与音视频依赖腾讯云，无法脱离该服务独立运行**。

### 4.2 运行参数

| 项 | 值 |
|:--|:--|
| 发布方式 | 双副本 + nginx LB，逐台滚动，零停机 |
| 迁移 | SQL 全量 embed 进二进制，`LatestVersion` 现网 112 |
| 连接池上限 | MySQL ≤ 24 / 实例，Redis ≤ 128 / 实例，LB keepalive 2048 |
| 压测 | 万级长连接阶梯与写满载，脚本见 `scripts/stress/` |

---

## 05 仓库地图

```text
<repo-root>/
├── README.md                  产品与工程总览
├── AGENTS.md                  工程规则唯一事实源
├── PROGRESS.md                功能与代码进度账本
│
├── ugb-android/               Kotlin 客户端 · applicationId ge.mo.lin
│   ├── app/src/main/java/ge/mo/lin/
│   │   ├── feature/{login,friend,trend,main,message,mine,voiceroom,game,mall,gift,web}
│   │   └── common/{network,realtime,presence,prefs,ui}
│   └── tuicallkit/ tuilivekit/ atomic_x/    IM / RTC UI 组件（vendored）
│
├── ugb-server/                Go API
│   ├── cmd/server/            进程入口
│   ├── internal/              业务域（auth user party chat trend wallet vip mall …）
│   ├── migrations/            embed SQL · LatestVersion
│   └── deploy/                Docker · compose · LB · 部署脚本
│
├── ugb-admin/                 React 运营中台
├── ugb-office/                品牌官网
├── ugb-ios/                   iOS 复刻（进度隔离）
│
├── docs/
│   ├── 00-INDEX.md            任务导航
│   ├── FILE-LOCATOR.md        文件定位
│   ├── product-overview.md    产品形态
│   ├── conventions/           质量护栏 · 目录约定
│   ├── workflow/              闭环 · 发布 · CI 章程
│   ├── specs/                 功能契约
│   ├── adr/                   架构决策记录
│   └── ops/                   排障 · 容灾 · 凭据 · CI 运维
│
├── scripts/                   bootstrap · build · ci · android · deploy · diagnose · stress
├── .gitea/workflows/          security + 四域 pipeline
├── server-handoff/            换机灾备与压测存档
├── evidence/                  真机与压测证据
├── memory/                    决策 · 坑 · 词表
└── reference/                 平台摘录
```

---
## 06 技术栈

| 层 | 选型 |
|:--|:--|
| Android | Kotlin · AGP 9.3.2 · Gradle 9.5 · JDK 21 · minSdk 24 / compileSdk 37 · Retrofit · Coil |
| IM / RTC | 腾讯云 `imsdk-plus`、TRTC（闭源 SDK）；`atomic_x` / `tuicallkit` / `tuilivekit` 为 vendored UI 层 |
| Server | Go 1.27 · Gin · GORM · MySQL · Redis · embed migrations |
| Admin | React 19 · Vite 8 · TypeScript · Ant Design 5 · TanStack Query · Zustand · ECharts |
| Office | Vite · React · Framer Motion · Lenis |
| Edge | OpenResty：API 反代、静态 SPA、APK 分发 |
| Scripts | PowerShell 5.1（Windows）· bash（Linux / Runner） |
| CI/CD | Gitea Actions：`main` 且 paths 命中 → CI 通过后自动 CD |

---

## 07 本地运行

### 7.1 预装

| 工具 | 要求 |
|:--|:--|
| JDK | 21（Android 构建要求 daemon 21） |
| Android SDK | `compileSdk 37`；`ugb-android/local.properties` 配置 `sdk.dir` |
| Go | 与 `ugb-server/go.mod` 一致（1.27） |
| Node.js 22 + npm | 构建 admin 与 office |
| adb · Git · OpenSSH | 真机调试与部署 |

### 7.2 克隆与自检

```bash
git clone <repo-url> GemorinIM && cd GemorinIM
bash scripts/bootstrap/prepare-env.sh      # Windows: powershell -File .\scripts\bootstrap\prepare-env.ps1
```

自检覆盖 JDK、Go、adb 与关键灾备文件是否就位，不打印任何密钥。

### 7.3 本地配置

| 材料 | 位置 | 说明 |
|:--|:--|:--|
| 服务端环境变量 | `ugb-server/.env` | 键名见 `.env.example` |
| Android SDK 路径 | `ugb-android/local.properties` | 仅本机 |
| 签名材料 | `keystore.properties` + `app/ugb-release.jks` | 不入 Git；CI 走 Secrets |
| 微信支付证书 | `ugb-server/certs/wechat/` | 灾备副本在 `server-handoff/` |

### 7.4 启动

```bash
# 编译、安装到真机并冷启
bash scripts/android/build-install.sh     # Windows: powershell -File .\scripts\android\build-install.ps1

# 服务端
bash scripts/build/verify-server.sh

# 运营中台 / 官网
cd ugb-admin && npm install && npm run dev
cd ugb-office && npm install && npm run dev
```

客户端 API 基址由 `BuildConfig.UGB_API_BASE_URL` 注入，指向自己的 `https://<your-domain>/ugb-api`。

---

## 08 构建与校验矩阵

| 域 | 本机 | CI |
|:--|:--|:--|
| Android | `scripts/build/verify-android.ps1` | `bash scripts/build/verify-android.sh`（debug + 单测 + releaseValidation） |
| Server | `scripts/build/verify-server.ps1` | `bash scripts/build/verify-server.sh`（fmt / vet / test / build / 迁移对齐） |
| Admin | — | `bash scripts/build/verify-admin.sh`（断言 base 为 `/ugb-admin/`） |
| Office | — | `bash scripts/build/verify-office.sh` |

### 8.1 客户端可见改动的验收

用户可见的界面变更在真机上完成：编译 → 安装 → 导航 → 截图 → 视觉自检。
规范见 `docs/workflow/android-autonomous-loop.md`；没有截图证据不视为完成。

### 8.2 服务端行为改动的验收

影响 API、鉴权、消息、支付的变更：verify → deploy → `/ready` 冒烟，三步齐全。
规范见 `docs/workflow/server-autodeploy.md`。

---

## 09 发布

| 通道 | 触发 | 动作 |
|:--|:--|:--|
| 会话内发布 | 本会话改完服务端行为 | 立即执行 `deploy-server` / `deploy-admin` / `deploy-office`，随后 ready 冒烟 |
| 合并发布 | 合入 `main` 且 paths 命中 | CI 通过后自动 CD |

后端零停机流程：摘 upstream → 排水 → 单副本重建 → 回挂；迁移必须向前兼容。失败自动回滚并复验 ready。

```bash
bash scripts/build/verify-server.sh
bash scripts/deploy/deploy-server.sh
bash scripts/diagnose/ready-check.sh            # GET /ugb-api/ready → 200
```

---

## 10 CI/CD 五条流水线

| 工作流 | 触发面 | CI | CD（仅 `main`） |
|:--|:--|:--|:--|
| `ci-security.yml` | 任意 push / PR | 密钥扫描、workflow 契约、大二进制拦截 | 无 |
| `pipeline-server.yml` | `ugb-server/**` | Go 门禁 + 镜像门禁 | `deploy-server.sh` |
| `pipeline-admin.yml` | `ugb-admin/**` | lint + build | `deploy-admin.sh` |
| `pipeline-office.yml` | `ugb-office/**` | lint + build | `deploy-office.sh` |
| `pipeline-android.yml` | `ugb-android/**` | SDK + Gradle（debug / 单测 / releaseValidation） | Secrets 签名后上传 APK |

Secrets（`PROD_SSH_*` / `ANDROID_*`）不入 Git；运维手册见 `docs/ops/gitea-actions.md`。

---
## 11 接口约定

基址 `https://<your-domain>/ugb-api`；探活 `GET /ready`，指标 `GET /metrics`（仅内网或经 SSH 取数）。

**成功响应**

```json
{ "data": { }, "meta": { "requestId": "...", "timestamp": "..." } }
```

**失败响应**

```json
{ "error": { "code": "SOME_CODE", "message": "..." } }
```

鉴权：`Authorization: Bearer <token>`；中台使用 staff token，支持 MFA。

**业务域（`internal/*`）**

| 域 | 职责 |
|:--|:--|
| `auth` | 短信 / 密码登录、刷新、踢下线 |
| `user` `relation` `social` | 资料、关注、访客、拉黑 |
| `presence` | 在线心跳与可见性过滤 |
| `trend` `post` | 动态流、评论、同城 |
| `party` | 房间、麦位、成员 |
| `chat` `im` `sticker` | 会话状态、UserSig、回调、贴纸 |
| `wallet` `pay` `vip` | 双池、微信回调、会员与隐私 |
| `gift` `mall` | 送礼、周边商家 |
| `upload` `cos` | 媒体上传与内容安审 |
| `admin` | `/api/ugb/admin/*` |
| `gomoku` `littlego` `mines` `drawguess` `pool` `guandan` `matchmaking` `minigame` | 对局与匹配 |
| `notice` `home` `cs` `fate` `risk` `sensitive` `abuse` | 运营与风控 |

---

## 12 工程约定

| # | 约定 |
|:--|:--|
| 1 | 功能契约写入 `docs/specs/`，架构取舍写入 `docs/adr/` |
| 2 | 产品与代码进度只记 `PROGRESS.md`；纯文档改动不记账本 |
| 3 | 客户端可见改动需真机闭环与截图；服务端行为改动需部署并复验 ready |
| 4 | 新表优先 `ugb_*`；历史表变更一律走迁移，不手改生产库 |
| 5 | 用户 ID 使用 String；TIM wire ID 与业务 ID 分离 |
| 6 | 支付金额由服务端计价；上传接口校验路径；需登录接口必须鉴权 |
| 7 | 图片四角圆角；返回键统一无圆底；顶栏标题相对整栏居中 |
| 8 | 底栏顺序固定；界面文案简体中文 |
| 9 | 不写入密钥真值，不破坏设备数据 |

完整条文见 [`AGENTS.md`](AGENTS.md)。

---

## 13 文档地图

| 目的 | 文档 |
|:--|:--|
| 任务入口 | [`docs/00-INDEX.md`](docs/00-INDEX.md) |
| 按关键词定位文件 | [`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) |
| 产品形态 | [`docs/product-overview.md`](docs/product-overview.md) |
| 当前完成度 | [`PROGRESS.md`](PROGRESS.md) |
| 排障 | [`docs/ops/troubleshooting.md`](docs/ops/troubleshooting.md) |
| 代码地图 | [`docs/ops/code-map.md`](docs/ops/code-map.md) |
| 换机容灾 | [`docs/ops/disaster-recovery.md`](docs/ops/disaster-recovery.md) |
| 高并发与压测 | [`docs/specs/high-concurrency.md`](docs/specs/high-concurrency.md) |
| 质量护栏 | [`docs/conventions/ai-quality-bar.md`](docs/conventions/ai-quality-bar.md) |
| 安全与鉴权 | [`docs/13-security-hardening.md`](docs/13-security-hardening.md) · [`docs/13a-route-authorization.md`](docs/13a-route-authorization.md) |
| 商城设计 | [`docs/12-mall-platform-design.md`](docs/12-mall-platform-design.md) |

<div align="center">

<br/>

`Kotlin` · `Go` · `React` · `MySQL` · `Redis` · `OpenResty`

<br/>

</div>
