<div align="center">

# Gemorin IM

### Social · Voice Room · Instant Messaging

**Android · Go API · Web Admin** — 即时通讯与社交一体仓库

<br/>

| 读这个 | 用途 |
|:---|:---|
| **本 README** | 60 秒建立全局图景：是什么、目录、怎么编、怎么部署 |
| [`AGENTS.md`](AGENTS.md) | AI / 开发铁律 · NEVER · 零干预 · Android 闭环 · 服务端自部署 |
| [`docs/00-INDEX.md`](docs/00-INDEX.md) | **唯一任务导航**（§B 意图 · **§B4a Gitea CI/CD** · §F 源码 · §F6 生产机） |
| [`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) | **文件精定位**（关键词 / Activity / internal / **§8 workflows**） |
| [`PROGRESS.md`](PROGRESS.md) | 产品 / 代码完成度与近期 DELTA（禁记纯文档改动） |

</div>

---

## 目录

1. [给 AI 的开场白](#1-给-ai-的开场白)
2. [产品是什么](#2-产品是什么)
3. [仓库目录](#3-仓库目录)
4. [技术栈一览](#4-技术栈一览)
5. [环境准备](#5-环境准备)
6. [编译与验证](#6-编译与验证)
7. [部署到生产](#7-部署到生产)
8. [主要能力与接口域](#8-主要能力与接口域)
9. [开发铁律（摘要）](#9-开发铁律摘要)
10. [排障与容灾](#10-排障与容灾)
11. [文档地图](#11-文档地图)

---

## 1. 给 AI 的开场白

> **先读再改。** 接到任务后的强制顺序：

```text
docs/00-INDEX.md（§B / §B4a）→ FILE-LOCATOR.md → PROGRESS.md 交接区 → AGENTS.md（§6.5 / §7 / §7.5）
      ↓
按 INDEX §B 打开对应 specs / workflow
      ↓
最小改动编码  →  客户端走 Android 闭环（有截图）  →  后端行为变必须自部署
```

| 你要做的事 | 立刻打开 |
|:---|:---|
| 改 App 可见 UI / 功能 | `docs/workflow/android-autonomous-loop.md` + `.agents/skills/android-verify` |
| 改服务端线上行为 | `docs/workflow/server-autodeploy.md` + `.agents/skills/server-deploy` |
| 改管理后台 | `docs/specs/web-admin-console.md` + 管理端目录下 `README.md` |
| 不知道文件放哪 | `docs/conventions/vibe-layout.md` |
| 质量 / 圆角 / 返回键 / 顶栏居中 | `docs/conventions/ai-quality-bar.md` |

**零干预**：开发相关默认自决 · 自验 · 自部署；禁止用「要不要部署/装机？」代替动手。  
**唯一可停**：`AGENTS` §5 NEVER、仓外 BLOCKED、主机/设备不可达、用户本回合叫停。

对外产品名一律写作 **Gemorin IM**。工程目录名、历史表前缀与网关路径以仓库源码与 `docs/` 为准，本 README 只描述角色与流程，不复述对外主机名。

---

## 2. 产品是什么

**Gemorin IM** = 交友 + 广场动态 + 语聊房 + 私聊 IM + 我的（钱包 / 会员 / 设置）。

### 客户端五 Tab（底栏 · 简体中文）

| Tab | 感知 | 实现 |
|:---|:---|:---|
| 交友 | 用户卡片、筛选、一起玩 | `FriendFragment` |
| 广场 | 关注 / 动态 / 同城 | `TrendFragment` |
| 首页 | 语聊房推荐、建房 | `VoiceRoomRecommendFragment` |
| 消息 | 会话列表、通知 | `MessageFragment` |
| 我的 | 资料、钱包、会员、设置、访客、黑名单 | `NewMineFragment` |

壳：`SplashActivity` → `MainActivity`；未登录 → `LoginMainActivity`。  
应用包名：`ge.mo.lin`。

### 三端拓扑

```text
┌─────────────────┐     HTTPS      ┌──────────────────────┐
│  Android 客户端 │ ──────────────►│ 边缘反代 (OpenResty) │
│  ge.mo.lin      │                │  API 前缀 → Go :8080 │
│                 │                │  Admin 静态 SPA      │
└─────────────────┘                └──────────┬───────────┘
┌─────────────────┐                           │
│  Web 管理端     │ ──────────────────────────┤
└─────────────────┘                           ▼
                                   ┌──────────────────────┐
                                   │  Go API (Gin)        │
                                   │  :8080               │
                                   └──────────┬───────────┘
                              ┌───────────────┼───────────────┐
                              ▼               ▼               ▼
                           MySQL           Redis          TIM / TRTC
                        (业务表)         (缓存)         (腾讯云 IM/RTC)
```

完成度以 [`PROGRESS.md`](PROGRESS.md) 为准（主体 DONE；短信正式通道 / APP 支付资质 / 人脸 / 商城 Hub / 部分 RTC = PARTIAL 或 BLOCKED）。

---

## 3. 仓库目录

> 下列为角色说明。具体文件夹名称以仓库根目录实际存在的客户端 / 服务端 / 管理端工程为准（见各子目录 `README.md`）。

```text
<repo-root>/                   ← 仓库根（本 README）
├── AGENTS.md                  ← 全仓铁律（唯一事实源）
├── CLAUDE.md                  ← Claude 加载序（@AGENTS）
├── PROGRESS.md                ← 产品/代码进度账本
├── README.md                  ← 你正在读的文件
├── .gitea/workflows/          ← Gitea Actions（security + 四域 pipeline）
│
├── ugb-android/               ← Kotlin · 包名 ge.mo.lin
│   ├── app/                   ← 主模块（feature/* · common/*）
│   ├── tuicallkit/ tuilivekit/ atomic_x/  ← vendored IM/RTC UI
│   └── README.md
│
├── ugb-server/                ← Go API
│   ├── cmd/server/            ← 进程入口
│   ├── internal/              ← 业务域（auth/user/trend/party/wallet/admin/presence…）
│   ├── migrations/            ← 嵌入式 SQL（LatestVersion ← embed.go，现网 112）
│   ├── deploy/                ← Docker / compose / lb.conf / nginx-main.conf
│   ├── .env                   ← 运行时密钥（灾备跟踪；勿公开散播）
│   └── README.md
│
├── ugb-admin/                 ← React + Ant Design 管理端
│   ├── src/                   ← 页面与 Resource
│   └── README.md
│
├── ugb-office/                ← 产品官网（域名根 SPA）
├── ugb-ios/                   ← iOS 复刻（进度隔离）
│
├── docs/                      ← 规格 / 工作流 / 约定 / 运维
│   ├── 00-INDEX.md            ← ★ 唯一任务导航（§B · §B4a CI/CD · §F · §F6）
│   ├── FILE-LOCATOR.md        ← ★ 文件精定位（关键词 · Activity · §8 workflows）
│   ├── product-overview.md
│   ├── conventions/           ← 质量杠、目录宪法、进度写法、工程地图
│   ├── workflow/              ← 零干预、Android 闭环、自部署、gitea-cicd
│   ├── specs/                 ← 功能契约（含 high-concurrency · presence）
│   ├── adr/                   ← 架构决定（至 0009）
│   └── ops/                   ← 排障 / 容灾 / 凭证 / 并发报告 / gitea-actions
│
├── scripts/                   ← PowerShell 本机 + bash（Gitea Runner）
│   ├── bootstrap/ · build/ · ci/ · android/ · deploy/ · diagnose/
│   ├── stress/                ← vegeta/k6 万级长连接 · 写满载 · restore
│   ├── ops/ · security/ · device/
│   └── README.md              ← 脚本台账
│
├── server-handoff/            ← 生产灾备 · 压测 stamp（sql.gz gitignore）
├── evidence/                  ← 真机/压测证据（默认 gitignore 大图）
├── memory/                    ← 决策 / 坑 / 词表
├── reference/                 ← 摘录，防幻觉查属性
└── tools/                     ← 本机压测二进制缓存（gitignore）
```

子系统细节：各工程 `README.md`。AI 定位任意文件：`docs/00-INDEX.md` §B / §F → `docs/FILE-LOCATOR.md`。

---

## 4. 技术栈一览

| 层 | 技术 |
|:---|:---|
| Android | Kotlin · AGP 9.3.2 · Gradle 9.5 · minSdk 24 / target 37 · Retrofit · Coil · TIM/TRTC（vendored） |
| Server | Go 1.26.10 · Gin · GORM · MySQL · Redis · embed migrations（版本见 `migrations/embed.go`，现网 **112**） |
| Admin | React 19 · Vite 8 · TypeScript · Ant Design 5 · TanStack Query · Zustand · ECharts |
| 边缘 | OpenResty（API 反代 · 管理端静态 SPA） |
| 主机 | 生产主机与 SSH 密钥路径见 `scripts/deploy/*.ps1` 与 `docs/ops/`（**勿把主机名/密钥写进公开文案**） |
| 脚本 | **PowerShell 5.1**（本机）+ **bash**（Gitea Actions / Linux CD） |
| CI/CD | 内网 Gitea Actions · `.gitea/workflows/` · main 路径过滤自动部署 |

---

## 5. 环境准备

在**仓库根**执行（PowerShell）：

```powershell
powershell -NoProfile -File .\scripts\bootstrap\prepare-env.ps1
```

| 依赖 | 说明 |
|:---|:---|
| JDK / Android SDK | 客户端工程 `local.properties` 含 `sdk.dir=...` |
| Go | 与服务端 `go.mod` 一致的工具链 |
| Node.js + npm | 仅改 / 部署管理端时需要 |
| adb 真机 | 客户端可见改动必须真机验收（不用模拟器当交付） |
| SSH 密钥 | 部署用；路径以 `scripts/deploy/*.ps1` 为准 |

服务端密钥：工程根下 `.env`（键名可参考 `.env.example`）；**文档禁止抄明文密钥**。

---

## 6. 编译与验证

全部在**仓库根**、PowerShell 5.1：

### 6.1 一键 / 分端验证

```powershell
# Android 仅编译
powershell -NoProfile -File .\scripts\build\verify-android.ps1

# Android 编译 + 装真机
powershell -NoProfile -File .\scripts\android\build-install.ps1

# Go 服务端编译与包测
powershell -NoProfile -File .\scripts\build\verify-server.ps1

# 两端
powershell -NoProfile -File .\scripts\build\build-all.ps1
```

### 6.2 Android 自治闭环（可见改动强制）

```powershell
# 环境检查
powershell -NoProfile -File .\scripts\android\env-check.ps1

# 单轮：装机 → adb 导航 → 截图 → 自检（证据进 evidence/）
powershell -NoProfile -File .\scripts\android\verify-loop.ps1 -EvidenceDir .\evidence\YYYY-MM-DD\<需求名>
```

**无截图证据不得声称客户端完成。**

### 6.3 管理端本地

```powershell
cd <admin-web>   # 仓库内管理端工程根目录
npm install
npm run dev
# 浏览器打开本地 Vite 地址；API 代理约定见该目录 README.md
```

```powershell
npm run build    # 产出 dist/
npm run preview
```

---

## 7. 部署到生产

> **主路径（全自动）**：合入 `main` 且命中对应 `paths` → Gitea Actions CI 绿后自动 CD。  
> 详表：[`docs/00-INDEX.md`](docs/00-INDEX.md) **§B4a** · 运维：[`docs/ops/gitea-actions.md`](docs/ops/gitea-actions.md)。  
> **本机应急**：下列 `.ps1`（Runner 挂了时兜底）。

### 7.1 服务端（行为变更 · 本会话强制 / 或等 Actions）

```powershell
powershell -NoProfile -File .\scripts\build\verify-server.ps1
powershell -NoProfile -File .\scripts\deploy\deploy-server.ps1
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
```

- Ready：由 `scripts\diagnose\ready-check.ps1` 探测（地址配置在脚本 / 运维文档）
- 规范：[`docs/workflow/server-autodeploy.md`](docs/workflow/server-autodeploy.md)
- Linux / Actions 权威：`scripts/deploy/deploy-server.sh`（失败可 rollback）
- 仅打包不算交付：`-PackageOnly`
- 迁移版本：读 `migrations/embed.go` 的 `LatestVersion`（现网 **112**）
- **新业务表仅允许约定业务前缀**；禁止对遗留 Nest / 旧 API 表 `ALTER/DROP/RENAME`

### 7.2 管理端 / 官网 / APK

```powershell
powershell -NoProfile -File .\scripts\deploy\deploy-admin.ps1
powershell -NoProfile -File .\scripts\deploy\deploy-office.ps1
# APK 正式包：优先 Actions pipeline-android；本机见 ugb-android SIGNING.md
```

- bash 权威：`deploy-admin.sh` · `deploy-office.sh` · `deploy-android-apk.sh`

### 7.3 健康诊断

```powershell
powershell -NoProfile -File .\scripts\diagnose\diagnose.ps1
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
```

---

## 8. 主要能力与接口域

> 公网 API 基址与管理端入口以运行配置 / 部署脚本为准，本 README **不列出对外主机名**。  
> App 业务 API：多为 `/api/...`；管理端为员工 JWT（`Authorization: Bearer <token>`）。  
> 字段权威：客户端 `ApiService` + 对应 Go handler；specs 写行为约束。

### 8.1 探活

| 方法 | 路径 | 说明 |
|:---|:---|:---|
| GET | `/ready` | MySQL / Redis 依赖就绪 |

### 8.2 客户端业务域（服务端 `internal/*`）

| 域 | 包 | 能力摘要 |
|:---|:---|:---|
| 认证 | `auth` | 短信 / 密码登录、刷新、会话、踢下线 |
| 用户 | `user` | 资料、主页、拉黑关系等 |
| 关系 / 社交 | `relation` · `social` | 关注粉丝访客等 |
| 广场 | `trend` | 动态流、点赞评论、同城 |
| 语聊房 | `party` | 房间、麦位、成员、进出房 |
| 私聊 | `chat` · `im` · `sticker` | 会话消息、TIM 凭证、贴纸 |
| 钱包 | `wallet` | 双池（福利 / 充值）、流水、日限额 |
| 支付 | `pay` | 微信充值 / VIP 现金单（资质受限） |
| 会员 | `vip` | 四钻档位、赠币领取、在线隐身 |
| 礼物 / 道具 | `gift` | 送礼、目录 |
| 商城 | `mall` | Hub / 商家（货架 PARTIAL，权威 `docs/12`） |
| 上传 | `upload` | 媒体上传与审核挂钩 |
| 客服 | `cs` | App 内客服会话 |
| 公告 / 首页 | `notice` · `home` | 公告、Banner 等 |
| 随缘 | `fate` | 每日匹配 |
| 小游戏 | `gomoku` · `littlego` · `mines` · `cards` · `fight` · `drawguess` | 对局 |
| 风控 | `risk` · `abuse` · `sensitive` | 上报、频控、敏感词 |

### 8.3 管理端 API（示意分组）

| 分组 | 能力 |
|:---|:---|
| 鉴权 | 员工登录、本人信息、MFA |
| 工作台 | KPI 聚合 |
| 用户 | 封禁禁言、调账、会话、密码 |
| 资金 | 流水、关单、福利池 |
| 会员 | 资格、订单、赠币、隐身 |
| 内容 | 审核、动态、媒体、举报 |
| 运营 | 公告、Banner、启屏 |
| 语聊 | 房间治理 |
| 客服 | 坐席与配置 |
| 虚拟经济 | 礼物道具 |
| 社交 / IM | 随缘、会话消息、TIM 探针 |
| 玩法 | 对局强制结束 |
| 系统 | 员工、角色、审计、字典、敏感词、健康 |

侧栏页面树见管理端工程 `src/shell/nav.ts`。

### 8.4 响应约定（管理端）

```json
{ "data": { }, "meta": { "requestId": "...", "timestamp": "..." } }
```

失败：

```json
{ "error": { "code": "SOME_CODE", "message": "..." } }
```

### 8.5 钱包 / 福利池口径（运营）

- 总池 **5 亿** 福利币（固定）  
- 可用额度展示：`5亿 − 公司内部 100 万 − 两老总各 1 亿 − 前 1000 真实人数 × 1000`  
- 满 1000 名时剩余 **2.98 亿**（口头「冻结」= 方案最终剩余）  
- 前 1000 占用：按 `REGISTER_BONUS` 台账**实时**统计（非静态字段冒充）

细节：[`docs/specs/u-coin-membership-redesign.md`](docs/specs/u-coin-membership-redesign.md)。

---

## 9. 开发铁律（摘要）

完整条文只认 [`AGENTS.md`](AGENTS.md)。

| # | 铁律 |
|:---|:---|
| 1 | 安全 / 质量服从 conventions；图片必圆角；返回键无圆底；顶栏标题整栏居中 |
| 2 | 契约 → `docs/`；产品代码状态 → `PROGRESS.md`（**禁记纯文档**）；导航 → `docs/00-INDEX.md` |
| 3 | 新表仅允许约定业务前缀；不动遗留 Nest 表结构 |
| 4 | 底栏顺序固定；文案简体中文 |
| 5 | 用户 ID 用 String；TIM wire 默认约定见运维/代码 |
| 6 | 支付服务端计价；上传防路径穿越；需登录必鉴权 |
| 7 | 客户端可见 → **§7 闭环有截图**；服务端行为 → **§7.5 自部署 + ready** |
| 8 | git commit / push **仅当用户明确要求** |

---

## 10. 排障与容灾

```text
现象 → docs/ops/troubleshooting.md → docs/ops/code-map.md
    → 复现 → 修复 → §7 / §7.5 或 scripts 验证 → PROGRESS（若有功能改动）
```

| 主题 | 文档 |
|:---|:---|
| 排障 | [`docs/ops/troubleshooting.md`](docs/ops/troubleshooting.md) |
| 代码地图 | [`docs/ops/code-map.md`](docs/ops/code-map.md) |
| 容灾换机 | [`docs/ops/disaster-recovery.md`](docs/ops/disaster-recovery.md) |
| 凭证台账（无明文） | [`docs/ops/credentials-ledger.md`](docs/ops/credentials-ledger.md) |
| 交接包 | [`server-handoff/`](server-handoff/) |

---

## 11. 文档地图

| 路径 | 内容 |
|:---|:---|
| [`docs/00-INDEX.md`](docs/00-INDEX.md) | 任务导航（最终版 · 含 §B4a CI/CD） |
| [`docs/FILE-LOCATOR.md`](docs/FILE-LOCATOR.md) | 文件精定位（含 §8 workflows） |
| [`docs/product-overview.md`](docs/product-overview.md) | 产品形态 |
| [`docs/conventions/`](docs/conventions/) | 质量杠、目录宪法、进度账本、协作 |
| [`docs/workflow/`](docs/workflow/) | 零干预、Android 闭环、自部署、真机环境、gitea-cicd |
| [`docs/ops/gitea-actions.md`](docs/ops/gitea-actions.md) | Runner / Secrets / 自动部署运维 |
| [`docs/specs/`](docs/specs/) | 登录 / 聊天 / 广场 / 语聊 / 钱包 / 管理端… |
| [`docs/07-go-backend-design.md`](docs/07-go-backend-design.md) | Go 后端设计 |
| [`docs/08`](docs/) | 库表解耦 |
| [`docs/12`](docs/) | 商城权威 |
| [`docs/13`](docs/) · [`docs/13a`](docs/) | 安全硬化 · 路由鉴权 |
| [`memory/`](memory/) | 决策 / 坑 / 词表 |
| [`.gitea/workflows/`](.gitea/workflows/) | Gitea Actions 五条 pipeline |

---

<div align="center">

**维护提示**

规则冲突时：`AGENTS.md` ＞ `docs/00-INDEX.md` ＞ `PROGRESS.md` ＞ conventions ＞ specs ＞ 源码细节  
字段与路径以**源码**为准；本 README 负责「地图」，不替代 INDEX 导航。

<br/>

<sub>Gemorin IM · Android `ge.mo.lin` · Go API · Web Admin</sub>

</div>
