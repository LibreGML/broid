# 00 · 全局索引（唯一任务导航 · 最终版）

> **用途**: 按意图跳到正确文档/脚本/源码/生产目录；全仓**禁止**另起第二份全局导航  
> **适用对象**: 任何 AI / 运维 / 接手开发  
> **最后更新**: 2026-12-08  
> **状态**: 最新 · **最终版**（含 `ugb-ios` + `ugb-office` + **Gitea Actions CI/CD** + **生产机路径** + **FILE-LOCATOR** + **测试体系**）  
> **可信度**: 高（对照 tip `5a1657b` · schema **117** · Go **1.27.4** · 现网 Actions 绿）  
> **测试**: 718 服务端用例 · 431 Android 用例（见 `docs/specs/testing-strategy.md`）

**读完应知道**：规则在哪、进度在哪、质量杠在哪、当前任务打开哪一篇、源码落在哪一棵树、**推 main 后哪条 pipeline 会跑**、生产机 App 目录在哪。  
**找不到具体文件时**：立刻打开 [`docs/FILE-LOCATOR.md`](./FILE-LOCATOR.md)（关键词 / Activity / internal / workflows / iOS / **生产机**）。

---

## 0. AI 秒跳算法（MUST）

```
意图 → 本文件 §B（我要做什么）
     → 源码包/模块 → §F；文件名/关键词 → docs/FILE-LOCATOR.md
     → CI/CD / 推代码会发生什么 → §B4 · §B4a · docs/ops/gitea-actions.md
     → 生产机目录/域名路由 → §F6 + FILE-LOCATOR §7.4
     → 排障现象 → docs/ops/code-map.md
     → 状态 → PROGRESS.md 交接区（iOS 只用 ugb-ios/PROGRESS.md）
禁止：Glob 扫已删目录；臆造路径；另起第二份全局导航
```

| 找什么 | 先开 |
|---|---|
| 规则 / NEVER / 闭环 | `AGENTS.md` |
| **任务路由（本文）** | `docs/00-INDEX.md` §B |
| **任意文件精定位** | `docs/FILE-LOCATOR.md` |
| **Gitea 工作流 / 自动部署** | §B4a · `.gitea/workflows/` · `docs/ops/gitea-actions.md` |
| 产品/代码进度 | `PROGRESS.md` |
| 目录为什么长这样 | `docs/conventions/vibe-layout.md` |
| 生产机复刻 / 换机 | §F6 · `docs/ops/disaster-recovery.md` · `server-handoff/MANIFEST.txt` |

---

## 权威分层（冲突时自上而下）

| 层 | 文件 | 管什么 |
|---|---|---|
| 1 | `AGENTS.md` | 铁律 / NEVER / 闭环 / 质量摘要 / 优先级 |
| 2 | **本文件** | 「我要做什么」→ 路径 |
| 3 | `PROGRESS.md` | **仅**产品与代码状态（**禁记纯文档**） |
| 4 | `docs/conventions/*` | 安全、质量杠、目录宪法、进度写法 |
| 5 | `docs/specs/` · 领域长文 · ADR | 功能契约与取舍 |
| 6 | 源码 / 生产机 | 字段与实现 / 运行时真相 |

目录「为什么长这样」：`docs/conventions/vibe-layout.md`（**目录宪法最终版**）。  
迷路坐标摘要：`docs/conventions/project-map.md`（仍以本文件 §B / §F 为任务路由）。

---

## A. 60 秒开工

| # | 动作 |
|---|---|
| 1 | 本文件 §B 找到目标行；源码落点查 §F；**精定位**查 `docs/FILE-LOCATOR.md`；生产机查 §F6 |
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
| **docs 入口说明** | `docs/README.md` |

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
| **后端行为变更自部署** | `docs/workflow/server-autodeploy.md` · `AGENTS` §7.5 | `deploy-server.ps1` → `/ready` |
| 登录 | `docs/specs/auth-login.md` | `feature/login` · `internal/auth` |
| 私聊 / IM（含 **有限 MD / 任务清单 / 闪照**） | `docs/specs/chat-im.md` §3 + `docs/05` | `ChatActivity` · `ChatLimitedMarkdown` · `common/realtime` |
| 交友 | （UI/列表）质量杠 + 闭环 | `feature/friend`（`FriendFragment` · `fragment_friend_tab.xml`） |
| 访客 | `docs/specs/visitors.md` | `VisitorsActivity` · `internal/user` / social |
| 广场 | `docs/specs/trends.md` | `feature/trend` · `internal/trend` |
| 语音房 | `docs/specs/voiceroom.md` + `docs/05` | `feature/voiceroom` · `internal/party` |
| 钱包 / 支付 | `docs/specs/wallet-pay.md` | `Wallet*` · `internal/wallet` · `internal/pay` |
| U 币 / 会员视觉 | `docs/specs/u-coin-membership-redesign.md` | `feature/mine` · wallet/vip UI |
| 随缘匹配筛选 / 头像资料 / 会员定价 | `docs/specs/fate-filter-vip-pricing.md` | `FateMatchActivity` · `internal/fate` · `internal/vip` · `ugb-admin/src/pages/vip` |
| 商城 | **`docs/12`** + `docs/specs/mall.md` | `feature/mall` · `internal/mall` |
| **Web 管理后台** | `docs/specs/web-admin-console.md` · `ugb-admin/README.md` | `ugb-admin/src/` · `/api/ugb/admin/*` · `scripts/deploy/deploy-admin.ps1` |
| **产品官网** | `ugb-office/README.md` · §F3b | `ugb-office/src/` · `scripts/deploy/deploy-office.ps1` · 下载 URL 见 §B4 |
| 玩法（总表） | `docs/specs/games.md` | `feature/game` · `internal/{gomoku,littlego,mines,drawguess,fight,minigame,cards}` |
| **掼蛋真·2v2 + 匹配（交接）** | **`docs/specs/guandan-2v2.md`** · ADR `0007` | `internal/matchmaking` · `internal/guandan`；旧 `cards` 冻结 |
| 标枪对决 | `games.md` + `internal/fight` | `feature/game/fight`；可挂 SOLO 匹配队列 |
| 我的 / 设置 | `docs/specs/profile-mine.md` | `feature/mine`（`NewMineFragment` · `fragment_mine.xml`） |
| UI · 图片圆角 · **标准返回** · **顶栏标题居中** | 质量杠 §5–§5.6（`Widget.Ugb.BackButton`） | `feature/**` · `res/` · `common/ui` |
| XML / 属性防幻觉 | `docs/reference-index.md` | `res/` · `reference/` |
| 启动 / 动效 | `docs/14-ui-motion.md` | Splash · ChatSand |
| 新 API | `docs/07` + `docs/13a` + **自部署** | `ugb-server/internal/*` → 部署 |
| 动库 | `docs/08` + **自部署** | `ugb-server/migrations/` → 部署（`LatestVersion` ← `migrations/embed.go`，现网 **117**） |
| **在线状态 / presence** | `docs/specs/presence-online.md` | `common/presence/` · `internal/presence` |

**字段权威**：`ApiService.kt` 与对应 Go handler；specs 只写行为与约束。

### B4 · 构建 / 部署 / Release

| 我要 | 命令 / 路径 |
|---|---|
| 工具链 | `scripts/bootstrap/prepare-env.ps1` |
| 编 Android（本机） | `scripts/build/verify-android.ps1` 或 `ugb-android/` → `gradlew` |
| **编 Android（CI 权威）** | `scripts/build/verify-android.sh`（debug + 单测 + releaseValidation） |
| 编+装+冷启 | `scripts/android/build-install.ps1` |
| **正式签名 APK（本机）** | `gradlew :app:assembleRelease`（密钥本地：`keystore.properties` + `app/ugb-release.jks`，**永不进 Git**） |
| **正式 APK（自动 CD）** | `scripts/deploy/deploy-android-apk.sh` ← Secrets；公网 `.../download/GemorinIM-android-latest.apk` |
| **官网静态** | `deploy-office.ps1` / **`deploy-office.sh`（Runner）** → 域名根 `/`（exclude admin/download） |
| 编 Go（CI） | `scripts/build/verify-server.sh` |
| **生产自部署** | 本机 `deploy-server.ps1` · **Runner `deploy-server.sh`**（失败 rollback） |
| 管理端 | `deploy-admin.ps1` / **`deploy-admin.sh`** |
| **Gitea Actions（主路径）** | **§B4a** · `docs/ops/gitea-actions.md` · `docs/workflow/gitea-cicd.md` |
| Ready / Metrics | `scripts/diagnose/ready-check.ps1` · 公网 `/ugb-api/ready` · 指标 `scripts/diagnose/metrics-check.ps1`（经 SSH，公网 403）· **`docs/ops/prometheus-metrics.md`** |
| 脚本台账 | `scripts/README.md` |

### B4a · Gitea Actions（推代码会发生什么 · 全自动）

> **策略 2A**：`main` + `paths` 命中 → CI 绿后自动 CD。PR **只 CI 不部署**。  
> Runner：`192.168.1.111` · labels `ugb-linux` · Secrets 见 `docs/ops/gitea-actions.md`。

| 工作流文件 | 触发 paths（摘要） | CI 做什么 | CD（仅 main） |
|---|---|---|---|
| `.gitea/workflows/ci-security.yml` | 任意 main push/PR | `secret-scan.sh` · `validate-workflows.sh` · 大二进制拦截 | 无 |
| `.gitea/workflows/pipeline-server.yml` | `ugb-server/**` · verify/deploy-server · `scripts/ci/install-go.sh` · lib | Go 门禁 + Docker 镜像门禁 | `deploy-server.sh` → `/ugb-api/ready` |
| `.gitea/workflows/pipeline-admin.yml` | `ugb-admin/**` · verify/deploy-admin · node 安装脚本 | npm lint/build（`npm-cn.sh`） | `deploy-admin.sh` → `/ugb-admin/` |
| `.gitea/workflows/pipeline-office.yml` | `ugb-office/**` · verify/deploy-office · proxy conf | npm lint/build | `deploy-office.sh` → `/` |
| `.gitea/workflows/pipeline-android.yml` | `ugb-android/**` · verify/deploy-apk · SDK/gradle mirrors | SDK + Gradle CI（无正式 jks） | Secrets 签名 → 上传 latest APK |

**配套脚本（必找）**

| 文件 | 职责 |
|---|---|
| `scripts/ci/secret-scan.sh` | 密钥进仓执法 |
| `scripts/ci/validate-workflows.sh` | workflow 契约静态校验 |
| `scripts/ci/checkout.sh` | Act Runner 轻量 checkout（避开 actions/checkout 挂死） |
| `scripts/ci/install-go.sh` · `install-node22.sh` · `ensure-packages.sh` | CI 工具链 |
| `scripts/ci/npm-cn.sh` | 国内 npm 镜像 + `npm ci` 重试 |
| `scripts/ci/setup-android-sdk.sh` · `setup-gradle-mirrors.sh` | Android CI |
| `scripts/deploy/lib/ssh.sh` · `lib/smoke.sh` | CD SSH / 冒烟（可叠加 EXIT hook） |
| `scripts/ci/_remote_*.sh` | **仅运维机一次性**（装 Runner/Secrets/派发）；非日常开发入口 |

### B5 · 排障 / 高并发

| 我要 | 打开 |
|---|---|
| 症状 → 办法 | `docs/ops/troubleshooting.md` · skill `ugb-ops` |
| 现象 → 文件 | `docs/ops/code-map.md` |
| **BottomSheet 按住返回底变黑** | **`docs/ops/bottomsheet-predictive-back.md`** · `UgbSheets.kt` |
| **线上事故运维 skills** | `.agents/OPS_SKILLS_INDEX.md` |
| **真实并发观测报告** | `docs/ops/concurrency-report-2026-11-02.md` |
| 高并发门槛 / 隔离 | `docs/specs/high-concurrency.md` |
| **Prometheus 指标接入（运维）** | `docs/ops/prometheus-metrics.md` · `scripts/diagnose/metrics-fetch.ps1` · ADR `0010` |
| 压测脚本（阶梯 / 万级 / 写满载） | `scripts/stress/`（见 §D2） |
| 压测台账（dump 大包 gitignore） | `server-handoff/stress/<stamp>/` |
| 一键诊断 | `scripts/diagnose/diagnose.ps1` |
| 崩溃采证 | `scripts/android/diag.ps1` |
| UI 坐标 | `scripts/android/ui-dump.ps1` |
| 钱包对账 | `scripts/ops/reconcile-wallet.ps1` |
| 补发已付 U 币 | `scripts/ops/credit-paid-u.ps1` |

### B6 · 安全 / 容灾

| 我要 | 打开 |
|---|---|
| 红线 S1–S10 | `docs/conventions/ai-manual.md` |
| R01–R15 | `docs/13-security-hardening.md` |
| 路由授权 | `docs/13a-route-authorization.md` |
| 从零恢复 | `docs/ops/disaster-recovery.md` |
| **腾讯云采购 / 经典双机（≤5 万/年）** | `docs/ops/tencent-cloud-deploy-plan.md` |
| 密钥路径（无明文） | `docs/ops/credentials-ledger.md` |
| 换机包 | `server-handoff/MANIFEST.txt` · `FILELIST.txt` |
| 安全冒烟 | `scripts/security/security-smoke.ps1` · `security-authz-smoke.ps1` · `metrics-exposure-smoke.ps1`（公网取不到 `/metrics`） |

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
| `/verify` `/loop` `/handoff` | `.agents/claude/commands/` |
| Cursor 规则 | `.agents/cursor/rules/000-core.mdc` |
| Codex 配置 | `.agents/codex/config.toml` |
| **工具目录总览** | `.agents/README.md` |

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
| `FILE-LOCATOR.md` | **文件精定位**（关键词 / Activity / internal / iOS / 生产机） |
| `README.md` | 指向本文件 + 目录宪法 |
| `product-overview.md` | 产品形态 |
| `conventions/` | 见 §C2 |
| `workflow/` | 零干预 · Android 闭环 · 设备环境 · 服务端自部署 · Gitea CI/CD |
| `ops/` | 排障 · 代码图 · 容灾 · 凭证 · **并发报告** |
| `specs/` | 功能规格（完整清单 §C3） |
| `adr/` | 架构决定（完整清单 §C4） |
| `05` `07` `08` `12` `13` `13a` `14` | 领域长文 |
| `reference-index.md` | → `reference/` |

### C2 · conventions/（全文件）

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
| `README.md` | conventions 入口 |

### C3 · specs/（全文件）

| 文件 | 域 |
|---|---|
| `auth-login.md` | 登录 |
| `chat-im.md` | 私聊 / IM |
| `trends.md` | 广场 |
| `visitors.md` | 访客 |
| `voiceroom.md` | 语音房 |
| `wallet-pay.md` | 钱包 / 支付 |
| `u-coin-rules.md` | U 币规则汇总（获取 / 消费 / 流转 / 退款 / 商家结算；不替代原始规格） |
| `u-coin-change-strategy.md` | U 币修改策略（规则统一 / 退款闭环 / 账务约束 / 分阶段验收） |
| `u-coin-membership-redesign.md` | U 币 / 会员 |
| `mall.md` | 商城（权威仍听 `docs/12`） |
| `games.md` | 玩法总表 |
| `guandan-2v2.md` | **掼蛋 2v2 匹配重构（交接）** |
| `profile-mine.md` | 我的 |
| `web-admin-console.md` | Web 管理端 |
| `presence-online.md` | 在线状态 / presence |
| `high-concurrency.md` | 高并发门槛 / 压测隔离 |
| `testing-strategy.md` | **测试体系：四层测试、八类覆盖维度、断言标准、CI 矩阵** |

### C4 · adr/（全文件）

| 文件 | 题 |
|---|---|
| `0001-shared-db-ugb-prefix.md` | 共享库仅 `ugb_*` |
| `0002-bottom-tabs-fixed.md` | 底栏五 Tab |
| `0003-api-isomorph-or-ugb-prefix.md` | API 同构或 `/api/ugb` |
| `0004-real-device-only.md` | 真机验收 |
| `0005-mall-docs12-authority.md` | 商城 docs/12 权威 |
| `0006-tuikit-surface.md` | TUIKit 表面 |
| `0007-guandan-2v2-matchmaking.md` | 掼蛋真 2v2 + 通用匹配骨架 |
| `0008-dual-game-session-lifecycle.md` | 私聊双人局短会话生命周期 |
| `0009-mall-merchant-u-coin.md` | 周边商家 U币 购买 + 商家应付结算（覆盖 docs/12 收款口径） |
| `0010-prometheus-metrics-endpoint.md` | 指标端点：`client_golang` + nginx 层收紧公网访问 |

### C5 · workflow/ · ops/（全文件）

| 文件 | 职责 |
|---|---|
| `workflow/ai-full-automation.md` | 零干预总章程 |
| `workflow/android-autonomous-loop.md` | Android 自治闭环 |
| `workflow/android-device-env.md` | 真机环境真值 |
| `workflow/server-autodeploy.md` | 服务端自部署 |
| `workflow/gitea-cicd.md` | Gitea Actions CI/CD 章程 |
| `ops/gitea-actions.md` | Runner / Secrets / 自动部署运维 |
| `ops/troubleshooting.md` | 排障 |
| `ops/code-map.md` | 现象→文件 |
| `ops/bottomsheet-predictive-back.md` | 手势导航预测返回 BottomSheet 底黑条 |
| `ops/disaster-recovery.md` | 容灾 |
| `ops/tencent-cloud-deploy-plan.md` | 腾讯云经典双机采购（≤5 万/年） |
| `ops/credentials-ledger.md` | 密钥路径台账 |
| `ops/concurrency-report-2026-11-02.md` | 真实并发观测报告 |
| `ops/prometheus-metrics.md` | **Prometheus 指标接入说明**（端点、抓取目标、指标清单、上线判据） |

### C6 · 领域长文（docs 根）

| 文件 | 域 |
|---|---|
| `05-tuikit-integration.md` | TIM / 语聊 / 通话 |
| `07-go-backend-design.md` | Go API 设计 |
| `08-go-db-decoupling.md` | DB / `ugb_*` |
| `12-mall-platform-design.md` | **商城权威** |
| `13-security-hardening.md` | 安全 R01–R15 |
| `13a-route-authorization.md` | 路由授权 |
| `14-ui-motion.md` | 启动 / 动效 |

### C7 · 仓根与其它树

| 路径 | 职责 |
|---|---|
| `AGENTS.md` / `CLAUDE.md` / `README.md` | 规则 / Claude 序 / 仓说明 |
| `PROGRESS.md` | 产品/代码进度 |
| `ugb-android/` | 客户端 |
| `ugb-server/` | API |
| `ugb-admin/` | Web 管理后台（Vite/React） |
| `ugb-office/` | 产品官网（Vite/React） |
| `ugb-ios/` | **iOS 复刻**（见 §B8） |
| `.gitea/workflows/` | **Gitea Actions** 五条 pipeline（§B4a） |
| `scripts/` | 可执行入口（§D） |
| `memory/` | `decisions.md` · `pitfalls.md` · `glossary.md` |
| `evidence/` | 真机与压测证据（内容默认 gitignore；`evidence/README.md`） |
| `server-handoff/` | 换机灾备 · 站点 conf · 压测 stamp（§F5） |
| `reference/` | 平台摘录（经 `docs/reference-index.md`） |
| `tools/` | 本机压测二进制缓存（gitignore） |
| `.agents/` | 技能正文 + `cursor/` `claude/` `codex/` 工具配置（**唯一**落点；见 `.agents/README.md`） |

**已删除、勿恢复：** `cucu_*` · `yougeban` · `TUIKit_Android` · `info` · `wepay`

---

## D. 脚本一览

### D1 · 目录用途

| 目录 | 用途 |
|---|---|
| `scripts/bootstrap/` | 环境检查 |
| `scripts/build/` | **CI 编译门禁**（`.sh` 权威 · `.ps1` 本机） |
| `scripts/ci/` | **Gitea Runner 工具链** · secret-scan · 镜像/SDK · `_remote_*` 运维 |
| `scripts/android/` | **自治闭环**（真机） |
| `scripts/diagnose/` | ready / metrics / 综合诊断 |
| `scripts/deploy/` | 生产自部署 · 管理端 · 官网 · **APK** · `lib/` |
| `scripts/stress/` | **高并发展压测** |
| `scripts/ops/` | 运维对账 / 补发 |
| `scripts/device/` | 旧真机辅助 |
| `scripts/security/` | 安全冒烟 / 审计 |

闭环细则：`scripts/android/README.md`。压测细则：`scripts/stress/README.md`。台账：`scripts/README.md`。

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

### D3 · 脚本文件全表（相对 `scripts/`）

| 目录 | 文件 |
|---|---|
| `bootstrap/` | `prepare-env.ps1` |
| `build/` | **`verify-{server,admin,office,android}.sh`**（CI）· 可选 `.ps1` |
| `ci/` | **`secret-scan.sh` · `validate-workflows.sh` · `checkout.sh` · `ensure-packages.sh` · `install-go.sh` · `install-node22.sh` · `npm-cn.sh` · `setup-android-sdk.sh` · `setup-gradle-mirrors.sh`** · `_remote_*.{sh,py}`（运维一次性） |
| `android/` | `build-install.ps1` · `verify-loop.ps1` · `capture.ps1` · `env-check.ps1` · `diag.ps1` · `ui-dump.ps1`（及同名 `.sh`） |
| `deploy/` | **`deploy-{server,admin,office}.ps1` + `.sh`** · **`deploy-android-apk.sh`** · `lib/ssh.sh` · `lib/smoke.sh` |
| `diagnose/` | `diagnose.ps1` · `ready-check.ps1` · `metrics-check.ps1` · `metrics-fetch.ps1` |
| `ops/` | `reconcile-wallet.ps1` · `credit-paid-u.ps1`（+ `.sh`） |
| `security/` | `security-smoke.ps1` · `security-authz-smoke.ps1` · `metrics-exposure-smoke.ps1` |
| `device/` | `device.ps1` · `dump.ps1` · `shot.ps1` |
| `stress/` | 见 §D2 |

---

## E. 维护本索引（最终约定）

1. 新增有价值文档或脚本 → **必须**登记 §B 或 §C / §D / §F。  
2. 删除文件 → **先**改本索引再删。  
3. **禁止**第二份「全局导航 / 总手册」与本文件或 `AGENTS.md` 并行；`FILE-LOCATOR.md` 仅作 §F 精度层。  
4. 工具配置只改 `.agents/cursor|claude|codex/`；**禁止**仓根再建 `.cursor`/`.claude`/`.codex`（含软链接）；只 `@` 引用，禁止复制正文。  
5. 纯文档优化**不**写入仓根 `PROGRESS.md`。  
6. 源码包/模块/Activity/`internal` 增减 → 同步 §F **与** `docs/FILE-LOCATOR.md`。  
7. `ugb-ios/` 内文件增减 → 同步 `ugb-ios/FILE_INDEX.md` + FILE-LOCATOR §6 + 本文件 §B8/§F4。  
8. 生产机目录/域名路由变更 → 同步 **§F6** + FILE-LOCATOR §7.4 +（必要时）`server-handoff/site-minip/`。  
9. **新增/改名 `.gitea/workflows/*` 或 CI/CD 脚本** → 同步 **§B4a** + FILE-LOCATOR §1/§8 + `scripts/README.md` +（运维）`docs/ops/gitea-actions.md`。  
10. **迁移 `LatestVersion` 变更** → 同步本文件 §B3/§F2/§F6 + FILE-LOCATOR 关键词表 + `project-map.md`。

---

## F. 源码速查（AI 定位）

### F0 · 精确定位入口（优先）

| 粒度 | 打开 |
|---|---|
| 任务意图 | 本文件 §B |
| **关键词 / Activity 全表 / internal 全表 / iOS / 生产机** | **`docs/FILE-LOCATOR.md`** |
| 现象排障 | `docs/ops/code-map.md` |
| iOS 树内 | `ugb-ios/FILE_INDEX.md` |
| **生产机 App 目录** | 本文件 **§F6** |

### F1 · Android（`ugb-android/app/src/main/java/ge/mo/lin/`）

| 域 | 目录 |
|---|---|
| Feature | `feature/{login,friend,trend,main,message,mine,voiceroom,game,mall,gift,web}` |
| 交友 UI | `feature/friend/FriendFragment.kt` · `res/layout/fragment_friend_tab.xml` |
| 我的 UI | `feature/mine/NewMineFragment.kt` · `res/layout/fragment_mine.xml` |
| 壳 / 微信 | `SplashActivity.kt` · `MainActivity.kt` · `wxapi/WXPayEntryActivity.kt` |
| 公共 | `common/{auth,base,config,data,location,media,model,navigation,network,prefs,presence,realtime,security,storage,ui,util,widget}` |
| 网络契约 | `common/network/ApiService.kt`（复刻附录 `ugb-ios/APPENDIX_API.md`） |
| TIM | `common/realtime/` |
| 布局 / 图 | `app/src/main/res/layout/`（约 **169**） · `res/drawable*` |
| Vendored | `tuicallkit` · `tuilivekit` · `atomic_x` · `svga-player` · `normal-render-check` |
| 包名 / API | `ge.mo.lin` · `https://minip.jsxzygb.com/ugb-api` |
| 签名（本地/CD Secrets） | `keystore.properties` · `app/ugb-release.jks`（**gitignore**；CD 见 §B4a） |
| Gradle daemon | `ugb-android/gradle/gradle-daemon-jvm.properties`（CI 固定 JDK **21**） |

**Activity 逐文件表**: `docs/FILE-LOCATOR.md` §3.2。端说明：`ugb-android/README.md`。

### F2 · Server（`ugb-server/`）

| 域 | 路径 |
|---|---|
| 入口 | `cmd/server` · `cmd/migrate` · `cmd/familypurge` |
| HTTP 组装 | `internal/server/` |
| 配置 / 池上限 | `internal/config/config.go` |
| 业务包 | `internal/{auth,user,party,chat,im,trend,gift,wallet,vip,mall,pay,notice,home,admin,cs,abuse,risk,presence,office,cos,upload,...}` |
| 玩法包 | `internal/{gomoku,littlego,mines,drawguess,fight,minigame,fate,cards,guandan,matchmaking}` |
| **internal 全表** | `docs/FILE-LOCATOR.md` §4.1 |
| 存储 | `internal/store/mysql` · `internal/store/redis` · `internal/store/mysql/ugb` |
| 迁移 | `migrations/` · **`LatestVersion` ← `migrations/embed.go`（现网 **117**）** |
| 部署 | `deploy/{deploy.ps1,docker-compose.yml,lb.conf,nginx-main.conf,ugb-api.conf,ugb_deploy.sh,Dockerfile.ugb}` |
| 环境模板 | `.env.example`（生产密钥只在机上 `.env`，见 §F6） |
| CI/CD | §B4a · `scripts/build/verify-server.sh` · `scripts/deploy/deploy-server.sh` |

端说明：`ugb-server/README.md`。现网双副本：`ugb-api` + `ugb-api-2` + lb `ugb-server`。

### F3 · Admin（`ugb-admin/`）

| 项 | 路径 |
|---|---|
| 源码 | `ugb-admin/src/`（`pages/{cs,finance,system,users}` + Login/Dashboard…） |
| 说明 | `ugb-admin/README.md` |
| 规格 | `docs/specs/web-admin-console.md` |
| 部署 | `deploy-admin.ps1` · **`deploy-admin.sh`（Actions）** |
| CI | `scripts/build/verify-admin.sh` · `pipeline-admin.yml` |
| 现网 | `https://minip.jsxzygb.com/ugb-admin/` |
| 细表 | `docs/FILE-LOCATOR.md` §5 |

### F3b · Office（`ugb-office/`）

| 项 | 路径 |
|---|---|
| 说明 | `ugb-office/README.md` |
| 入口 | `ugb-office/src/main.tsx` · `src/App.tsx` |
| 文案 / 下载链 | **`ugb-office/src/data/site.ts`**（`brand.downloadUrl`） |
| 组件 | `ugb-office/src/components/`（Hero / DeviceShowcase / ContactFooter…） |
| 页面 | `ugb-office/src/pages/` |
| 样式 | `ugb-office/src/styles/` |
| 真机图 | `ugb-office/public/assets/devices/`（若有）· `src/assets/` |
| 本地 | `npm run dev` / `npm run build` |
| **生产部署** | `deploy-office.ps1` · **`deploy-office.sh`（Actions）** → `/`（exclude `ugb-admin/` `download/`） |
| CI | `scripts/build/verify-office.sh` · `pipeline-office.yml` |
| **下载包 URL** | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（非 GitHub；CD=`deploy-android-apk.sh`） |
| 灾备 conf | `server-handoff/site-minip/proxy/ugb.conf` · `ugb-apk-download.conf` |
| 证据 | `evidence/<date>/ugb-office/` |

### F4 · iOS（`ugb-ios/`）

| 项 | 路径 |
|---|---|
| 规范 | `REPLICA_SPEC.md` |
| 自动化 / MCP | `AUTOMATION.md` · `MCP_XCODE.md` · `ugb-ios/.cursor/mcp.json` |
| 进度 / API / 资源 | `PROGRESS.md` · `APPENDIX_API.md` · `RESOURCE_MAP.md` |
| skills | `SKILLS_INDEX.md` · `.agents/skills/` |
| 目录索引 | `FILE_INDEX.md` |
| 细表 | `docs/FILE-LOCATOR.md` §6 |

### F5 · 证据与灾备速查（仓内）

| 要找 | 路径 |
|---|---|
| 某日真机证据 | `evidence/<yyyy-MM-dd>/<需求>/` |
| 并发证据 | `evidence/2026-11-02/concurrency/` |
| iOS 真机证据 | `ugb-ios/evidence/` |
| 压测 restore stamp | `server-handoff/stress/<stamp>/` |
| 换机清单 | `server-handoff/MANIFEST.txt` · `FILELIST.txt` |
| 运行时灾备 | `server-handoff/ugb-server-runtime/`（`.env` · `docker-compose.yml` · `certs/wechat/`） |
| 部署脚本灾备 | `server-handoff/deploy/` · `server-handoff/opt/` |
| **站点反代灾备** | `server-handoff/site-minip/proxy/{ugb,ugb-api,ugb-admin,ugb-apk-download}.conf` · `ssl/` |

### F6 · 生产机 App 目录（`minip.jsxzygb.com` · 主机 124.220.198.219）

> **盘根真相**：`/opt/200gb-cvm`（`/dev/vdb1`）。  
> **软链**：`/opt/200gb-ssd` → `/opt/200gb-cvm`；`/opt/1panel` → `/opt/200gb-cvm/1panel`。  
> OpenResty 容器内 `/www` = 宿主机 `/opt/200gb-cvm/1panel/www`。  
> 细节关键词表：`docs/FILE-LOCATOR.md` §7.4。密钥**只写路径**，见 `docs/ops/credentials-ledger.md`。

| 角色 | 宿主机路径 | 公网 / 说明 |
|---|---|---|
| API 运行根 | `/opt/200gb-ssd/ugb-server/` | compose · `.env` · `certs/wechat/` · `releases/<id>/` |
| 当前 release | `.../ugb-server/.current-release` | 例：`20261115-171940-*` · schema **117** |
| 本机媒体 | `/opt/200gb-ssd/docker-volumes/ugb_ugb-media/_data/` | 挂载容器 `/data/ugb-media` |
| MySQL 数据 | `/opt/200gb-cvm/1panel/apps/mysql/mysql/data/` | 库 **`yougeban`**（`ugb_*` 表） |
| Redis 数据 | `/opt/200gb-cvm/1panel/apps/redis/redis/data/` | App 用 DB **1** |
| 官网发布仓 | `/opt/200gb-ssd/ugb-office/releases/<stamp>/` → `current` | 同步到站点 index |
| 管理端发布仓 | `/opt/200gb-ssd/ugb-admin/releases/<stamp>/` → `current` | → `.../index/ugb-admin/` |
| **站点对外根** | `/opt/200gb-cvm/1panel/www/sites/minip.jsxzygb.com/index/` | `https://minip.jsxzygb.com/` |
| APK | `.../index/download/` | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk` |
| 管理端静态 | `.../index/ugb-admin/` | `https://minip.jsxzygb.com/ugb-admin/` |
| 站点 proxy | `.../minip.jsxzygb.com/proxy/*.conf` | `/` `/ugb-api/` `/ugb-admin/` `/download/` |
| HTTPS | `.../minip.jsxzygb.com/ssl/` | `fullchain.pem` · `privkey.pem` |
| vhost | `/opt/200gb-cvm/1panel/www/conf.d/minip.jsxzygb.com.conf` | `include proxy/*.conf` |
| 容器 | `ugb-api` · `ugb-api-2` · `ugb-server`(lb:8080) · `1Panel-mysql-*` · `1Panel-redis-*` · `1Panel-openresty-*` | 网：`1panel-network` |
| SSH 密钥（本机） | `%USERPROFILE%\.ssh\shanghai_cvm_ugb.pem` | 或 `id_ed25519_1panel` |

**复刻最小集合（目录级）**：`ugb-server/`（含 `.env`+certs）+ `docker-volumes/ugb_ugb-media/_data/` + MySQL `data/` +（建议）Redis `data/` + `1panel/www/sites/minip.jsxzygb.com/` + vhost conf。  
**目录 alone 不够**：COS/`pic.jsxzygb.com`、腾讯 IM、微信支付云侧；Android 源码/签名在仓内 `ugb-android/`（机上仅有 APK）。
