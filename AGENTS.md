# AGENTS.md — UGB 唯一事实源

@docs/00-INDEX.md

> **用途**: 全仓规则与动作序列；其它工具文件只 `@` 引用，禁止复制正文  
> **最后更新**: 2026-11-26  
> **状态**: 最新

**第 0 步：`@docs/00-INDEX.md`（最终版导航 · §0 秒跳 · §B · **§B4a Gitea CI/CD** · §F 源码 · **§F6 生产机**）→ `PROGRESS.md` 交接区 → 按 INDEX §B / §F / §F6 跳转；精定位 `@docs/FILE-LOCATOR.md`（含 **§8 workflows**）。**

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 目标与产品 |
| §2 | 仓库地图 |
| §3 | 铁律 |
| §4 | 验证命令 |
| §5 | NEVER |
| §6 | 变更流程 |
| §6.5 | **全自动零干预（强制）** |
| §7 | **Android 自治闭环（强制）** |
| §7.5 | **服务端自部署（强制）** |
| §8 | 排障流程 |
| §9 | 进度账本 |
| §10 | 优先级 |
| §11 | **质量杠（代码/架构/UI）** |

## 1. 目标与产品

**Gemorin IM** = Android `ugb-android`（`ge.mo.lin`）+ Go `ugb-server` + Web `ugb-admin` + 官网 `ugb-office`。  
主线：功能增删 + 界面迭代 + 长期维护 + **Gitea main 自动 CI/CD**。产品：`@docs/product-overview.md`。  
阶段：`PROGRESS.md` 交接区 + §SNAPSHOT。

## 2. 仓库地图

| 路径 | 说明 |
|---|---|
| `ugb-android/` | 客户端；`ugb-android/README.md` |
| `ugb-server/` | API；`ugb-server/README.md` · `deploy/` |
| `ugb-admin/` | Web 管理后台；`ugb-admin/README.md` |
| `docs/00-INDEX.md` | **唯一任务导航**（§B · **§B4a CI/CD** · §F · **§F6 生产机** · §B8 iOS） |
| `docs/FILE-LOCATOR.md` | **文件精定位**（关键词 / Activity / internal / **§8 workflows** / office / 生产机 §7.4；非第二导航） |
| `.gitea/workflows/` | Gitea Actions 五条 pipeline（main 路径过滤自动 CD） |
| `ugb-office/` | 产品官网；`deploy-office.ps1` / `.sh` → 域名根 |
| `ugb-ios/` | iOS 复刻树（规范/进度隔离；见 INDEX §B8） |
| `docs/conventions/vibe-layout.md` | 目录宪法（最终版） |
| `docs/conventions/ai-quality-bar.md` | **代码/架构/性能/UI 质量杠** |
| `docs/workflow/` | **全自动零干预** + Android 闭环 + 服务端自部署 + **Gitea CI/CD** |
| `docs/ops/` | 排障 / 容灾 / 凭证 / 并发报告 / **gitea-actions** |
| `scripts/ci/` | Runner 工具链与 secret-scan（`_remote_*` 仅运维机） |
| `docs/specs/high-concurrency.md` | 高并发门槛 |
| `PROGRESS.md` | 产品/代码进度（**禁记纯文档**） |
| `scripts/android/` | 闭环脚本 |
| `scripts/stress/` | 万级长连接 / 写满载压测 |
| `evidence/` | 采证（默认 gitignore） |
| `server-handoff/` `memory/` `reference/` | 灾备 / 记忆 / 摘录 |

## 3. 铁律

1. 安全：`@docs/conventions/ai-manual.md`。  
2. 质量：`@docs/conventions/ai-quality-bar.md`（健壮/性能/架构；**图片圆角**；**标准返回无圆底**；**顶栏标题整栏居中**）。  
3. 契约→`docs/`；**产品/代码状态**→`PROGRESS.md`（**禁记纯文档改动**）；导航→`docs/00-INDEX.md`。  
4. 库归 Go 全权（原 Nest 已下线）；新表优先 `ugb_*`，历史表变更走迁移（`docs/08`）。  
5. 底栏：**交友 \| 广场 \| 首页 \| 消息 \| 我的**；简体中文。  
6. API：稳定路径保持；新能力 `/api/ugb/...`（`docs/07`）。勿再按 Nest 共库假设排障。  
7. PowerShell 5.1；**真机 adb**；密钥灾备且文档禁抄明文。  

## 4. 验证命令

| 目标 | 命令 |
|---|---|
| 环境 | `scripts\bootstrap\prepare-env.ps1` / `scripts\android\env-check.ps1` |
| Android 仅编译 | `scripts\build\verify-android.sh`（CI）/ `.ps1`（本机） |
| 闭环安装 | `scripts\android\build-install.ps1` |
| 单轮闭环 | `scripts\android\verify-loop.ps1 -EvidenceDir ...` |
| Go | `scripts\build\verify-server.sh`（CI）/ `.ps1`（本机） |
| **生产自部署** | `deploy-server.ps1` / **`.sh`（Actions 权威）**（行为变更**强制**；有回滚≠可跳过） |
| **Gitea Actions** | `docs/00-INDEX.md` §B4a · `docs/ops/gitea-actions.md` · `.gitea/workflows/` |
| 诊断 | `scripts\diagnose\diagnose.ps1` |
| Ready | `GET https://minip.jsxzygb.com/ugb-api/ready` |
| Metrics | `scripts\diagnose\metrics-check.ps1`（经 SSH；公网 `/ugb-api/metrics` 为 403）· 接入 `docs/ops/prometheus-metrics.md` |
| 万级/写压测 | `scripts\stress\run-conn-ladder.ps1` · `run-write-load.ps1` |
| LatestVersion | `ugb-server/migrations/embed.go`（现网 **112**；以 `embed.go` + 生产 `.schema-version` 为准） |
| 官网 / APK | `deploy-office.sh` · `deploy-android-apk.sh` · `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk` |

## 5. NEVER

1. 专项技术先查 `docs/00-INDEX.md` / `reference/`；读不到写 `TODO：待补充`。  
2. 生产表结构变更必须走迁移；不用旧密钥 / `*.wemogu.net`。  
3. 用户 ID 用 String；TIM wire=`{gen}_u_{id}`。  
4. 支付服务端计价；上传禁路径穿越；需登录必鉴权。  
5. 禁无差别 Glob；禁扫已删历史目录。  
6. **禁毁设备**（恢复出厂 / 擦 `/data` `/system` / fastboot）；`pm clear` 仅限包 `ge.mo.lin` 且闭环必需。  

## 6. 变更流程

1. `docs/00-INDEX.md` → `PROGRESS.md` 交接区。  
2. 读/补 `docs/specs/<feature>.md`（商城只认 `docs/12`）。  
3. 最小改动 + 边界用例；对照 **§11 质量杠**。  
4. **凡触及客户端可见行为 → 必须走 §7 闭环**（不可只跑 compile）。  
5. **凡触及 `ugb-server` 线上行为 → 必须走 §7.5 自部署**（不可只 verify；禁止等用户催）。  
6. 有**代码/功能**改动才更新 `PROGRESS.md`；**纯文档改动禁止写入**（`progress-ledger` §2）。  
7. 架构取舍 → `docs/adr/` + `memory/decisions.md`（**自行拍板**，不请示用户）。  

## 6.5 全自动零干预（强制）

全文：`@docs/workflow/ai-full-automation.md`

1. 开发相关默认 **AI 自决 + 自改 + 自验 + 自部署 + 自收口**；用户只给目标。  
2. **禁止**用提问代替执行（「要不要部署/装机/选方案？」一律不做）。  
3. 客户端 → §7；服务端行为 → §7.5；双端同一会话两边做完。  
4. 唯一可停：§5 NEVER、仓外 BLOCKED 依赖、主机/设备物理不可达、用户本回合显式叫停。  
5. git commit/push **仅当用户明确要求**（其余自动化不受影响）。  

## 7. 需求执行：Android 自治闭环（强制）

全文：`@docs/workflow/android-autonomous-loop.md` · 环境：`@docs/workflow/android-device-env.md` · 技能：`.agents/skills/android-verify/SKILL.md`

1. 收到涉 `ugb-android` 功能/UI 需求：先读闭环规范，再拆**可目视验收清单**。  
2. 每轮必须：编译 → 装真机 → adb 导航 → 截图/录屏 → **视觉自检**（看图）。  
3. **无截图证据不得声称完成**；禁止「代码看起来对/构建成功/应该没问题」。  
4. FAIL → 最小修复 → 重走全套；至多 6 轮；同缺陷连修 3 轮则终止并报告。  
5. 证据：`evidence/<日期>/<需求名>/iter-NN/` + `verdict.md` + `final/`。  
6. 对测试设备 adb 全权清障，**不向用户提问代替动手**；唯一禁毁机（§5.6）。  
7. 终止：轮次用尽 / 需求无法判定 / 缺仓外依赖 / 设备不可达。架构取舍 **自行 ADR**，不拿「要决策」当停工理由。  

## 7.5 需求执行：服务端自部署（强制）

全文：`@docs/workflow/server-autodeploy.md` · 技能：`.agents/skills/server-deploy/SKILL.md`

1. 改 `ugb-server` 且影响 API/过滤/鉴权/消息/支付等**线上行为**：本会话内 **verify → deploy → /ready 冒烟**（**自动执行，不请示**）。  
2. 命令：`scripts/build/verify-server.sh`（或本机 `.ps1`）→ `scripts/deploy/deploy-server.ps1`/`.sh` → ready-check。合入 `main` 后 Gitea 亦会自动 CD。  
3. **无生产部署不得声称后端完成**；禁止「先本地绿、部署等你说」；有回滚/禁毁生产 **≠ 可跳过**。  
4. 仅主线程部署；失败 rollback 后报告；SSH/主机不可达立即报阻塞（仍禁止问「要不要我部署」）。  
5. `PROGRESS` 写明 release id 与 ready 事实。  
6. 不确定是否算「行为变」→ **按要部署处理**。  

## 8. 排障流程

```
现象 → docs/ops/troubleshooting.md → docs/ops/code-map.md
 → 复现 → 修复 → §7 / §7.5 或 §4 验证 → PROGRESS
```

## 9. 进度账本

唯一载体：`PROGRESS.md`（交接区 + SNAPSHOT + 近 5 条 DELTA）。  
写法：`@docs/conventions/progress-ledger.md`。  
**铁律：只记代码与功能**；`docs/`、AGENTS、技能、索引、规范等文档类改动**一律不写**进交接区/DELTA。

## 10. 优先级

用户本次指令 > §5 NEVER / **§6.5 零干预** / §7 闭环 / **§7.5 自部署** / §11 质量杠 > `docs/specs/`（及 `docs/12`）> 当前 SKILL > 本文件其余 > 既有代码模式 > 框架默认。

## 11. 质量杠（强制摘要）

全文：`@docs/conventions/ai-quality-bar.md`

1. 代码：可维护、错误显式、复用既有组件；禁吞异常与无关大重构。  
2. 健壮：防重复提交；生命周期安全；服务端幂等/事务；鉴权完整。  
3. 性能：主线程无重活；列表分页；图用既有加载器。  
4. 架构：高内聚、松耦合、按域扩展；禁跨 feature 偷耦。  
5. **UI：现代圆润；图片四角必圆角；页面返回统一 `ic_about_back` 无圆底**（`Widget.Ugb.BackButton`；见质量杠 §5.5）；**顶栏标题相对整栏水平居中，左右加减控件不得挤偏**（质量杠 §5.6）。  
