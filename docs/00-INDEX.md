# 00 · 全局索引（唯一任务导航 · 最终版）

> **用途**: 按意图跳到正确文档/脚本；全仓**禁止**另起第二份全局导航  
> **适用对象**: 任何 AI / 运维 / 接手开发  
> **最后更新**: 2026-10-24  
> **状态**: 最新 · **最终版**  
> **可信度**: 高

**读完应知道**：规则在哪、进度在哪、质量杠在哪、当前任务打开哪一篇。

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

---

## A. 60 秒开工

| # | 动作 |
|---|---|
| 1 | 本文件 §B 找到目标行 |
| 2 | 读 `PROGRESS.md` **交接区**（阶段 / 上次功能 / 下一步 / 坑） |
| 3 | 写代码前扫一眼 `docs/conventions/ai-quality-bar.md` |
| 4 | **零干预**：`docs/workflow/ai-full-automation.md`；客户端 §7；后端 §7.5 自部署（不问、不催） |
| 5 | 收工：有**代码/功能**才改 `PROGRESS.md`；纯文档**不写进度** |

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

### B2 · 状态 / 产品 / 记忆

| 我要 | 打开 |
|---|---|
| 做到哪、功能 DELTA | `PROGRESS.md` |
| 五 Tab · 主流程 | `docs/product-overview.md` |
| 阶段路线 | `docs/conventions/roadmap.md` |
| 决定 / 坑 / 词 | `memory/decisions.md` · `pitfalls.md` · `glossary.md` |

### B3 · 改功能（先 spec；客户端闭环 / 后端自部署）

| 我要 | 先读 | 再改 |
|---|---|---|
| **任意客户端 + 真机验收** | `docs/workflow/android-autonomous-loop.md` | `scripts/android/*` → `evidence/` |
| 设备能否验收 | `docs/workflow/android-device-env.md` | `scripts/android/env-check.ps1` |
| **后端行为变更自部署** | `docs/workflow/server-autodeploy.md` · `AGENTS` §7.5 | `verify-server` → `deploy-server` → `/ready` |
| 登录 | `docs/specs/auth-login.md` | `feature/login` · `internal/auth` |
| 私聊 / IM | `docs/specs/chat-im.md` + `docs/05` | `ChatActivity` · `common/realtime` |
| 访客 | `docs/specs/visitors.md` | `VisitorsActivity` |
| 广场 | `docs/specs/trends.md` | `feature/trend` |
| 语音房 | `docs/specs/voiceroom.md` + `docs/05` | `feature/voiceroom` |
| 钱包 / 支付 | `docs/specs/wallet-pay.md` | `Wallet*` · `internal/wallet\|pay` |
| 商城 | **`docs/12`** + `docs/specs/mall.md` | `feature/mall` |
| **Web 管理后台** | `docs/specs/web-admin-console.md` · `ugb-admin/README.md` | 现网 `https://minip.jsxzygb.com/ugb-admin/` · `/api/ugb/admin/*` |
| 玩法 | `docs/specs/games.md` | `feature/game` |
| 我的 / 设置 | `docs/specs/profile-mine.md` | `NewMineFragment` 等 |
| UI · 图片圆角 · **标准返回** · **顶栏标题居中** | 质量杠 §5–§5.6（`Widget.Ugb.BackButton`；标题勿被左右控件挤偏） | `feature/**` · `res/` |
| XML / 属性防幻觉 | `docs/reference-index.md` | `res/` · `reference/` |
| 启动 / 动效 | `docs/14-ui-motion.md` | Splash · ChatSand |
| 新 API | `docs/07` + `docs/13a` + **自部署** | `ugb-server/internal/*` → 部署 |
| 动库 | `docs/08` + **自部署** | `migrations/` → 部署 |

**字段权威**：`ApiService.kt` 与对应 Go handler；specs 只写行为与约束。

### B4 · 构建 / 部署

| 我要 | 命令 |
|---|---|
| 工具链 | `scripts\bootstrap\prepare-env.ps1` |
| 编 Android | `scripts\build\verify-android.ps1` |
| 编+装+冷启 | `scripts\android\build-install.ps1` |
| 编 Go | `scripts\build\verify-server.ps1` |
| 两端 | `scripts\build\build-all.ps1` |
| **生产自部署（强制）** | `scripts\deploy\deploy-server.ps1`（行为变更本会话内执行；有回滚；**禁止等用户催**；见 `docs/workflow/server-autodeploy.md`） |
| Ready | `scripts\diagnose\ready-check.ps1` |

台账：`scripts/README.md`。

### B5 · 排障

| 我要 | 打开 |
|---|---|
| 症状 → 办法 | `docs/ops/troubleshooting.md` |
| 现象 → 文件 | `docs/ops/code-map.md` |
| **真实并发观测报告（2026-11-02）** | `docs/ops/concurrency-report-2026-11-02.md` |
| 高并发门槛 / 压测隔离 | `docs/specs/high-concurrency.md` · `scripts/stress/` |
| 一键诊断 | `scripts\diagnose\diagnose.ps1` |
| 崩溃采证 | `scripts\android\diag.ps1` |
| UI 坐标 | `scripts\android\ui-dump.ps1` |

### B6 · 安全 / 容灾

| 我要 | 打开 |
|---|---|
| 红线 S1–S10 | `docs/conventions/ai-manual.md` |
| R01–R15 | `docs/13-security-hardening.md` |
| 路由授权 | `docs/13a-route-authorization.md` |
| 从零恢复 | `docs/ops/disaster-recovery.md` |
| 密钥路径（无明文） | `docs/ops/credentials-ledger.md` |
| 换机包 | `server-handoff/MANIFEST.txt` |

### B7 · Agent 工具配置

| 我要 | 打开 |
|---|---|
| 事实源 | `AGENTS.md` |
| Claude 加载序 | `CLAUDE.md` |
| **零干预总章程** | `docs/workflow/ai-full-automation.md` |
| 闭环技能 | `.agents/skills/android-verify/SKILL.md` |
| 自部署技能 | `.agents/skills/server-deploy/SKILL.md` |
| 功能技能 | `.agents/skills/ugb-dev/SKILL.md` |
| `/verify` `/loop` | `.claude/commands/` |
| Cursor 规则 | `.cursor/rules/000-core.mdc` |

---

## C. 仓库文档地图

### C1 · docs/ 分层

| 路径 | 职责 |
|---|---|
| `00-INDEX.md` | **本文件** · 唯一任务导航 |
| `README.md` | 指向本文件 + 目录宪法 |
| `product-overview.md` | 产品形态 |
| `conventions/` | 见 §C2 |
| `workflow/` | **零干预总章程** + Android 闭环 + 服务端自部署 |
| `ops/` | 排障 · 代码图 · 容灾 · 凭证 |
| `specs/` | 功能规格（改前必读） |
| `adr/` | 架构决定（短） |
| `05` `07` `08` `12` `13` `13a` `14` | 领域长文 |
| `reference-index.md` | → `reference/` |

### C2 · conventions/ 文件清单

清单入口：`docs/conventions/README.md`。

| 文件 | 一句话 |
|---|---|
| `vibe-layout.md` | **目录宪法最终版** |
| `ai-manual.md` | 安全 · 文档格式 · 边界 |
| `ai-quality-bar.md` | 代码/架构/性能/UI 质量杠 |
| `progress-ledger.md` | PROGRESS 写法（禁记文档） |
| `roadmap.md` | 阶段与接续 |
| `agent-workflow.md` | 并行与技能纪律 |
| `project-map.md` | 工程坐标摘要（任务仍查 INDEX §B） |

### C3 · 仓根与其它

| 路径 | 职责 |
|---|---|
| `AGENTS.md` | 规则事实源 |
| `CLAUDE.md` | Claude 加载序 |
| `PROGRESS.md` | 产品/代码进度 |
| `ugb-android/` `ugb-server/` | 源码 + 端 README |
| `scripts/` | 可执行入口 |
| `memory/` | 决定 / 坑 / 词 |
| `evidence/` | 真机证据（内容默认 gitignore） |
| `server-handoff/` | 换机灾备 |

---

## D. 脚本一览

| 目录 | 用途 |
|---|---|
| `scripts/bootstrap/` | 环境检查 |
| `scripts/build/` | 编译验证 |
| `scripts/android/` | **自治闭环** |
| `scripts/diagnose/` | ready / 综合诊断 |
| `scripts/deploy/` | 生产**自部署**（行为变更强制；§7.5） |
| `scripts/device/` | 旧真机辅助 |
| `scripts/security/` | 安全冒烟 / 审计 |

闭环细则：`scripts/android/README.md`。

---

## E. 维护本索引（最终约定）

1. 新增有价值文档或脚本 → **必须**登记 §B 或 §C / §D。  
2. 删除文件 → **先**改本索引再删。  
3. **禁止**第二份「全局导航 / 总手册」与本文件或 `AGENTS.md` 并行。  
4. 工具目录（`.cursor` / `.claude` / `.codex`）只 `@` 引用，禁止复制正文。  
5. 纯文档优化**不**写入 `PROGRESS.md`。  
