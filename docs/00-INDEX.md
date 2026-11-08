# 00 · 全局索引（唯一任务导航 · 最终版）

> **用途**: 按意图跳到正确文档/脚本/源码目录；全仓**禁止**另起第二份全局导航  
> **适用对象**: 任何 AI / 运维 / 接手开发  
> **最后更新**: 2026-11-02  
> **状态**: 最新 · **最终版**（含 `ugb-ios` + **FILE-LOCATOR** 精定位）  
> **可信度**: 高

**读完应知道**：规则在哪、进度在哪、质量杠在哪、当前任务打开哪一篇、源码落在哪一棵树。  
**找不到具体文件时**：立刻打开 [`docs/FILE-LOCATOR.md`](./FILE-LOCATOR.md)（关键词 / Activity 全表 / internal 全表 / iOS 树）。

---

## 权威分层（冲突时自上而下）

| 层 | 文件 | 管什么 |
|---|---|---|
| 1 | `AGENTS.md` | 铁律 / NEVER / 闭环 / 质量摘要 / 优先级 |
| 2 | **本文件** | 「我要做什么」→ 路径 |
| 3 | `PROGRESS.md` | **仅**产品与代码状态（**禁记纯文档**） |
| 4 | `docs/conventions/*` | 安全、质量杠、目录宪法、进度写法 |
| 5 | `docs/specs/` · 领域长文 · ADR | 功能契约与取舍 |
| 6 | 源码 | 字段与实现真相 |

目录「为什么长这样」：`docs/conventions/vibe-layout.md`（**目录宪法最终版**）。  
迷路坐标摘要：`docs/conventions/project-map.md`（仍以本文件 §B / §F 为任务路由）。

---

## A. 60 秒开工

| # | 动作 |
|---|---|
| 1 | 本文件 §B 找到目标行；源码落点查 §F；**精定位**查 `docs/FILE-LOCATOR.md` |
| 2 | 读 `PROGRESS.md` **交接区**（阶段 / 上次功能 / 下一步 / 坑）；**iOS 进度只读** `ugb-ios/PROGRESS.md` |
| 3 | 写代码前扫一眼 `docs/conventions/ai-quality-bar.md` |
| 4 | **零干预**：`docs/workflow/ai-full-automation.md`；客户端 §7；后端 §7.5 自部署（不问、不催） |
| 5 | 收工：有**代码/功能**才改对应进度账本；纯文档**不写**仓根 `PROGRESS.md` |

---

## B. 我要做什么

### B1 · 规则 / 质量 / 目录

| 我要 | 打开 |
|---|---|
| 全仓铁律与流程 | `AGENTS.md` |
| **开发零人工干预** | `docs/workflow/ai-full-automation.md`（§6.5） |
| 安全红线 · 文档格式 · 边界 | `docs/conventions/ai-manual.md` |
| 代码/架构/性能/UI（**图片四角圆角**） | `docs/conventions/ai-quality-bar.md` |
| 目录放哪 · 谁权威 · 禁复制 | `docs/conventions/vibe-layout.md` |
| 进度怎么写（**禁记文档**） | `docs/conventions/progress-ledger.md` |
| Agent 并行纪律 | `docs/conventions/agent-workflow.md` |
| **团队 vibe coding 并行协作（可移植）** | `docs/conventions/vibe-coding-team-collab.md` |
| 迷路时的坐标摘要 | `docs/conventions/project-map.md` |
| **按关键词/文件名精确定位** | **`docs/FILE-LOCATOR.md`**（§F 精度层） |
| 现象 → 文件（排障） | `docs/ops/code-map.md` |

### B2 · 状态 / 产品 / 记忆

| 我要 | 打开 |
|---|---|
| 做到哪、功能 DELTA | `PROGRESS.md` |
| 五 Tab · 主流程 | `docs/product-overview.md` |
| 阶段路线 | `docs/conventions/roadmap.md` |
| 决定 / 坑 / 词 | `memory/decisions.md` · `memory/pitfalls.md` · `memory/glossary.md` |

### B3 · 改功能（先 spec；客户端闭环 / 后端自部署）

| 我要 | 先读 | 再改 |
|---|---|---|
| **任意客户端 + 真机验收** | `docs/workflow/android-autonomous-loop.md` | `scripts/android/*` → `evidence/` |
| 设备能否验收 | `docs/workflow/android-device-env.md` | `scripts/android/env-check.ps1` |
| **后端行为变更自部署** | `docs/workflow/server-autodeploy.md` · `AGENTS` §7.5 | `verify-server` → `deploy-server` → `/ready` |
| 登录 | `docs/specs/auth-login.md` | `feature/login` · `internal/auth` |
| 私聊 / IM | `docs/specs/chat-im.md` + `docs/05` | `feature/message` · `ChatActivity` · `common/realtime` |
| 交友 | （UI/列表）质量杠 + 闭环 | `feature/friend`（`FriendFragment` · `fragment_friend_tab.xml`） |
| 访客 | `docs/specs/visitors.md` | `VisitorsActivity` · `internal/user` / social |
| 广场 | `docs/specs/trends.md` | `feature/trend` · `internal/trend` |
| 语音房 | `docs/specs/voiceroom.md` + `docs/05` | `feature/voiceroom` · `internal/party` |
| 钱包 / 支付 | `docs/specs/wallet-pay.md` | `Wallet*` · `internal/wallet` · `internal/pay` |
| U 币 / 会员视觉 | `docs/specs/u-coin-membership-redesign.md` | `feature/mine` · wallet/vip UI |
| 商城 | **`docs/12`** + `docs/specs/mall.md` | `feature/mall` · `internal/mall` |
| **Web 管理后台** | `docs/specs/web-admin-console.md` · `ugb-admin/README.md` | `ugb-admin/src/` · `/api/ugb/admin/*` · `scripts/deploy/deploy-admin.ps1` |
| **产品官网** | `ugb-office/README.md` | `ugb-office/src/`（Vite/React · Motion/Lenis；本地 `npm run dev`） |
| 玩法（总表） | `docs/specs/games.md` | `feature/game` · `internal/{gomoku,littlego,mines,drawguess,fight,minigame,cards}` |
| **掼蛋真·2v2 + 匹配（交接）** | **`docs/specs/guandan-2v2.md`** · ADR `0007` | 新建 `internal/matchmaking` · `internal/guandan`；旧 `cards` 冻结 |
| 标枪对决 | `games.md` + `internal/fight` | `feature/game/fight`；可挂 SOLO 匹配队列 |
| 我的 / 设置 | `docs/specs/profile-mine.md` | `feature/mine`（`NewMineFragment` · `fragment_mine.xml`） |
| UI · 图片圆角 · **标准返回** · **顶栏标题居中** | 质量杠 §5–§5.6（`Widget.Ugb.BackButton`） | `feature/**` · `res/` · `common/ui` |
| XML / 属性防幻觉 | `docs/reference-index.md` | `res/` · `reference/` |
| 启动 / 动效 | `docs/14-ui-motion.md` | Splash · ChatSand |
| 新 API | `docs/07` + `docs/13a` + **自部署** | `ugb-server/internal/*` → 部署 |
| 动库 | `docs/08` + **自部署** | `ugb-server/migrations/` → 部署（`LatestVersion` ← `migrations/embed.go`，现网 **95**） |

**字段权威**：`ApiService.kt` 与对应 Go handler；specs 只写行为与约束。

### B4 · 构建 / 部署 / Release

| 我要 | 命令 / 路径 |
|---|---|
| 工具链 | `scripts\bootstrap\prepare-env.ps1` |
| 编 Android（验证） | `scripts\build\verify-android.ps1` |
| 编+装+冷启 | `scripts\android\build-install.ps1` |
| **正式签名 APK** | `ugb-android\` → `gradlew.bat :app:assembleRelease`（密钥：`ugb-android/keystore.properties` + `app/ugb-release.jks`） |
| GitHub Release | 仓 `LibreGML/broid`；产物命名 `GemorinIM-android-1.0-<stamp>.apk` |
| 编 Go | `scripts\build\verify-server.ps1` |
| 两端 | `scripts\build\build-all.ps1` |
| **生产自部署（强制）** | `scripts\deploy\deploy-server.ps1`（实现：`ugb-server/deploy/deploy.ps1`） |
| 管理端静态部署 | `scripts\deploy\deploy-admin.ps1` |
| Ready / Metrics | `scripts\diagnose\ready-check.ps1` · `scripts\diagnose\metrics-check.ps1` |

台账全文：`scripts/README.md`。

### B5 · 排障 / 高并发

| 我要 | 打开 |
|---|---|
| 症状 → 办法 | `docs/ops/troubleshooting.md` · skill `ugb-ops` |
| 现象 → 文件 | `docs/ops/code-map.md` |
| **线上事故运维 skills** | `.agents/OPS_SKILLS_INDEX.md` |
| **真实并发观测报告** | `docs/ops/concurrency-report-2026-11-02.md` |
| 高并发门槛 / 隔离 | `docs/specs/high-concurrency.md` |
| 压测脚本（阶梯 / 万级 / 写满载） | `scripts/stress/`（见 §D2） |
| 压测台账（dump 大包 gitignore） | `server-handoff/stress/<stamp>/` |
| 一键诊断 | `scripts\diagnose\diagnose.ps1` |
| 崩溃采证 | `scripts\android\diag.ps1` |
| UI 坐标 | `scripts\android\ui-dump.ps1` |
| 钱包对账 | `scripts\ops\reconcile-wallet.ps1` |

### B6 · 安全 / 容灾

| 我要 | 打开 |
|---|---|
| 红线 S1–S10 | `docs/conventions/ai-manual.md` |
| R01–R15 | `docs/13-security-hardening.md` |
| 路由授权 | `docs/13a-route-authorization.md` |
| 从零恢复 | `docs/ops/disaster-recovery.md` |
| 密钥路径（无明文） | `docs/ops/credentials-ledger.md` |
| 换机包 | `server-handoff/MANIFEST.txt` · `FILELIST.txt` |
| 安全冒烟 | `scripts/security/security-smoke.ps1` · `security-authz-smoke.ps1` |

### B7 · Agent 工具配置

| 我要 | 打开 |
|---|---|
| 事实源 | `AGENTS.md` |
| Claude 加载序 | `CLAUDE.md` |
| **零干预总章程** | `docs/workflow/ai-full-automation.md` |
| 闭环技能 | `.agents/skills/android-verify/SKILL.md` |
| 自部署技能 | `.agents/skills/server-deploy/SKILL.md` |
| 功能技能 | `.agents/skills/ugb-dev/SKILL.md` |
| 构建验证技能 | `.agents/skills/verify/SKILL.md` |
| 诊断技能 | `.agents/skills/diagnose/SKILL.md` |
| **生产运维 / 线上出事** | **`.agents/skills/ugb-ops/SKILL.md`** · 索引 `.agents/OPS_SKILLS_INDEX.md` |
| `/verify` `/loop` `/handoff` | `.claude/commands/` |
| Cursor 规则 | `.cursor/rules/000-core.mdc` |

### B8 · iOS 复刻（`ugb-ios/` · 与仓根进度隔离）

| 我要 | 打开 |
|---|---|
| **复刻规范（执行 AI）** | `ugb-ios/REPLICA_SPEC.md` |
| 全自动边界 / 真机脚本义务 | `ugb-ios/AUTOMATION.md` |
| Xcode MCP（Mac 上启用） | `ugb-ios/MCP_XCODE.md` · `ugb-ios/.cursor/mcp.json` |
| iOS 目录精定位 | `ugb-ios/FILE_INDEX.md` |
| iOS 进度（**禁止**写仓根 PROGRESS） | `ugb-ios/PROGRESS.md` |
| 187 API 附录 / 资源勾选 | `ugb-ios/APPENDIX_API.md` · `RESOURCE_MAP.md` |
| skills 索引 | `ugb-ios/SKILLS_INDEX.md` |
| 全仓指针 | `docs/FILE-LOCATOR.md` §6 |

**硬约束摘要**: 只新增/修改 `ugb-ios/`；禁止改 Android/后端；真机+真接口；见 REPLICA_SPEC H1–H10。

---

## C. 仓库文档地图

### C1 · docs/ 分层

| 路径 | 职责 |
|---|---|
| `00-INDEX.md` | **本文件** · 唯一任务导航 |
| `FILE-LOCATOR.md` | **文件精定位**（关键词 / Activity / internal / iOS） |
| `README.md` | 指向本文件 + 目录宪法 |
| `product-overview.md` | 产品形态 |
| `conventions/` | 见 §C2 |
| `workflow/` | 零干预 · Android 闭环 · 设备环境 · 服务端自部署 |
| `ops/` | 排障 · 代码图 · 容灾 · 凭证 · **并发报告** |
| `specs/` | 功能规格（完整清单 §C3） |
| `adr/` | 架构决定（完整清单 §C4） |
| `05` `07` `08` `12` `13` `13a` `14` | 领域长文 |
| `reference-index.md` | → `reference/` |

### C2 · conventions/

清单入口：`docs/conventions/README.md`。

| 文件 | 一句话 |
|---|---|
| `vibe-layout.md` | **目录宪法最终版** |
| `ai-manual.md` | 安全 · 文档格式 · 边界 |
| `ai-quality-bar.md` | 代码/架构/性能/UI 质量杠 |
| `progress-ledger.md` | PROGRESS 写法（禁记文档） |
| `roadmap.md` | 阶段与接续 |
| `agent-workflow.md` | 并行与技能纪律 |
| `vibe-coding-team-collab.md` | 可移植并行协作 |
| `project-map.md` | 工程坐标摘要 |

### C3 · specs/（12）

| 文件 | 域 |
|---|---|
| `auth-login.md` | 登录 |
| `chat-im.md` | 私聊 / IM |
| `trends.md` | 广场 |
| `visitors.md` | 访客 |
| `voiceroom.md` | 语音房 |
| `wallet-pay.md` | 钱包 / 支付 |
| `u-coin-membership-redesign.md` | U 币 / 会员 |
| `mall.md` | 商城（权威仍听 `docs/12`） |
| `games.md` | 玩法总表 |
| `guandan-2v2.md` | **掼蛋 2v2 匹配重构（交接）** |
| `profile-mine.md` | 我的 |
| `web-admin-console.md` | Web 管理端 |
| `high-concurrency.md` | 高并发门槛 / 压测隔离 |

### C4 · adr/

| 文件 | 题 |
|---|---|
| `0001-shared-db-ugb-prefix.md` | 共享库仅 `ugb_*` |
| `0002-bottom-tabs-fixed.md` | 底栏五 Tab |
| `0003-api-isomorph-or-ugb-prefix.md` | API 同构或 `/api/ugb` |
| `0004-real-device-only.md` | 真机验收 |
| `0005-mall-docs12-authority.md` | 商城 docs/12 权威 |
| `0006-tuikit-surface.md` | TUIKit 表面 |
| `0007-guandan-2v2-matchmaking.md` | 掼蛋真 2v2 + 通用匹配骨架 |

### C5 · workflow/ · ops/

| 文件 | 职责 |
|---|---|
| `workflow/ai-full-automation.md` | 零干预总章程 |
| `workflow/android-autonomous-loop.md` | Android 自治闭环 |
| `workflow/android-device-env.md` | 真机环境真值 |
| `workflow/server-autodeploy.md` | 服务端自部署 |
| `ops/troubleshooting.md` | 排障 |
| `ops/code-map.md` | 现象→文件 |
| `ops/disaster-recovery.md` | 容灾 |
| `ops/credentials-ledger.md` | 密钥路径台账 |
| `ops/concurrency-report-2026-11-02.md` | 真实并发观测报告 |

### C6 · 仓根与其它

| 路径 | 职责 |
|---|---|
| `AGENTS.md` / `CLAUDE.md` / `README.md` | 规则 / Claude 序 / 仓说明 |
| `PROGRESS.md` | 产品/代码进度 |
| `ugb-android/` | 客户端 |
| `ugb-server/` | API |
| `ugb-admin/` | Web 管理后台（Vite/React） |
| `ugb-office/` | 游个伴产品官网（Vite/React · Motion/Lenis） |
| `ugb-ios/` | **iOS 复刻**（规范/进度/MCP/skills；见 §B8） |
| `scripts/` | 可执行入口 |
| `memory/` | 决定 / 坑 / 词 |
| `evidence/` | 真机与压测证据（内容默认 gitignore；`evidence/README.md`） |
| `server-handoff/` | 换机灾备 · 压测 stamp |
| `reference/` | 平台摘录 |
| `tools/` | 本机压测二进制缓存（`tools/k6` 等，gitignore） |
| `.agents/` `.cursor/` `.claude/` `.codex/` | 工具薄包装（只 `@`） |

**已删除、勿恢复：** `cucu_*` · `yougeban` · `TUIKit_Android` · `info` · `wepay`

---

## D. 脚本一览

### D1 · 目录用途

| 目录 | 用途 |
|---|---|
| `scripts/bootstrap/` | 环境检查 |
| `scripts/build/` | 编译验证 |
| `scripts/android/` | **自治闭环** |
| `scripts/diagnose/` | ready / metrics / 综合诊断 |
| `scripts/deploy/` | 生产自部署 · 管理端部署 |
| `scripts/stress/` | **高并发展压测**（阶梯 / vegeta·k6 / 写满载） |
| `scripts/ops/` | 运维对账等 |
| `scripts/device/` | 旧真机辅助 |
| `scripts/security/` | 安全冒烟 / 审计 |
| `scripts/admin/` | 管理端辅助（若有） |

闭环细则：`scripts/android/README.md`。压测细则：`scripts/stress/README.md`。

### D2 · stress/ 入口（高并发）

| 脚本 | 用途 |
|---|---|
| `run-ladder.ps1` | 公网 Runspace 阶梯（burst≤200） |
| `run-conn-ladder.ps1` | vegeta/k6 **1k→5k→10k** 长连接（默认 loopback） |
| `run-write-load.ps1` | 业务写满载 + backup/restore |
| `install-remote-tools.ps1` | 远端安装/上传 vegeta·k6 |
| `mint-stress-token.ps1` / `mint-stress-token-pool.ps1` | 压测池 Bearer |
| `backup-pre-stress.ps1` / `restore-post-stress.ps1` | L3 闸门 |
| `k6/read-hold.js` · `k6/write-load.js` | k6 场景 |
| `_remote_pool_boost.sh` | 远端池/FD 抬升 |

---

## E. 维护本索引（最终约定）

1. 新增有价值文档或脚本 → **必须**登记 §B 或 §C / §D / §F。  
2. 删除文件 → **先**改本索引再删。  
3. **禁止**第二份「全局导航 / 总手册」与本文件或 `AGENTS.md` 并行；`FILE-LOCATOR.md` 仅作 §F 精度层。  
4. 工具目录（`.cursor` / `.claude` / `.codex`）只 `@` 引用，禁止复制正文。  
5. 纯文档优化**不**写入仓根 `PROGRESS.md`。  
6. 源码包/模块/Activity/`internal` 增减 → 同步 §F **与** `docs/FILE-LOCATOR.md`。  
7. `ugb-ios/` 内文件增减 → 同步 `ugb-ios/FILE_INDEX.md` + FILE-LOCATOR §6 + 本文件 §B8/§F4。

---

## F. 源码速查（AI 定位）

### F0 · 精确定位入口（优先）

| 粒度 | 打开 |
|---|---|
| 任务意图 | 本文件 §B |
| **关键词 / Activity 全表 / internal 全表 / iOS 树** | **`docs/FILE-LOCATOR.md`** |
| 现象排障 | `docs/ops/code-map.md` |
| iOS 树内 | `ugb-ios/FILE_INDEX.md` |

### F1 · Android（`ugb-android/app/src/main/java/ge/mo/lin/`）

| 域 | 目录 |
|---|---|
| Feature | `feature/{login,friend,trend,main,message,mine,voiceroom,game,mall,gift,web}` |
| 交友 UI | `feature/friend/FriendFragment.kt` · `res/layout/fragment_friend_tab.xml` |
| 我的 UI | `feature/mine/NewMineFragment.kt` · `res/layout/fragment_mine.xml` |
| 壳 / 微信 | `SplashActivity.kt` · `MainActivity.kt` · `wxapi/WXPayEntryActivity.kt` |
| 公共 | `common/{auth,base,config,data,location,media,model,navigation,network,prefs,realtime,security,storage,ui,util,widget}` |
| 网络契约 | `common/network/ApiService.kt`（**187** 路径；复刻附录 `ugb-ios/APPENDIX_API.md`） |
| TIM | `common/realtime/` |
| 布局 / 图 | `app/src/main/res/layout/`（185）· `res/drawable*` |
| Vendored | `tuicallkit` · `tuilivekit` · `atomic_x`（工程旁路） |
| 包名 / API | `ge.mo.lin` · `https://minip.jsxzygb.com/ugb-api` |

**Activity 逐文件表**: `docs/FILE-LOCATOR.md` §3.2。端说明：`ugb-android/README.md`。

### F2 · Server（`ugb-server/`）

| 域 | 路径 |
|---|---|
| 入口 | `cmd/server` · `cmd/migrate` |
| HTTP 组装 | `internal/server/` |
| 配置 / 池上限 | `internal/config/config.go` |
| 业务包 | `internal/{auth,user,party,chat,im,trend,gift,wallet,vip,mall,pay,notice,home,admin,cs,abuse,risk,...}` |
| 玩法包 | `internal/{gomoku,littlego,mines,drawguess,fight,minigame,fate,cards}` |
| **internal 全表** | `docs/FILE-LOCATOR.md` §4.1 |
| 存储 | `internal/store/mysql` · `internal/store/redis` · `internal/store/mysql/ugb` |
| 迁移 | `migrations/` · **`LatestVersion` ← `migrations/embed.go`（95）** |
| 部署 | `deploy/{deploy.ps1,docker-compose.yml,lb.conf,nginx-main.conf,ugb-api.conf,ugb_deploy.sh,Dockerfile.ugb}` |
| 环境模板 | `.env.example` |

端说明：`ugb-server/README.md`。现网双副本：`ugb-api` + `ugb-api-2` + lb `ugb-server`。

### F3 · Admin（`ugb-admin/`）

| 项 | 路径 |
|---|---|
| 源码 | `ugb-admin/src/`（`pages/{cs,finance,system,users}` + Login/Dashboard…） |
| 说明 | `ugb-admin/README.md` |
| 规格 | `docs/specs/web-admin-console.md` |
| 部署 | `scripts/deploy/deploy-admin.ps1` |
| 现网 | `https://minip.jsxzygb.com/ugb-admin/` |
| 细表 | `docs/FILE-LOCATOR.md` §5 |

### F3b · Office（`ugb-office/`）

| 项 | 路径 |
|---|---|
| 源码 | `ugb-office/src/`（`pages/` · `components/` · `data/`） |
| 说明 | `ugb-office/README.md` |
| 本地 | `npm run dev` / `npm run build` · 预览端口自选 |
| 证据 | `evidence/<date>/ugb-office/` |

### F4 · iOS（`ugb-ios/`）

| 项 | 路径 |
|---|---|
| 规范 | `REPLICA_SPEC.md` |
| 自动化 / MCP | `AUTOMATION.md` · `MCP_XCODE.md` · `.cursor/mcp.json` |
| 进度 / API / 资源 | `PROGRESS.md` · `APPENDIX_API.md` · `RESOURCE_MAP.md` |
| skills | `SKILLS_INDEX.md` · `.agents/skills/` |
| 目录索引 | `FILE_INDEX.md` |
| 细表 | `docs/FILE-LOCATOR.md` §6 |

### F5 · 证据与灾备速查

| 要找 | 路径 |
|---|---|
| 某日真机证据 | `evidence/<yyyy-MM-dd>/<需求>/` |
| 并发证据 | `evidence/2026-11-02/concurrency/`（conn-ladder[-v2]、write-load-v2、report-refresh） |
| iOS 真机证据 | `ugb-ios/evidence/` |
| 压测 restore stamp | `server-handoff/stress/<stamp>/`（`*.sql.gz` gitignore） |
| 运行时灾备 | `server-handoff/ugb-server-runtime/` · `opt/` · `site-minip/` |
