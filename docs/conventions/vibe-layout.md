# Vibe Coding · 目录宪法（最终版）

> **用途**: 规定「文件放哪、谁是权威、禁止复制什么」——一人可维护、AI 友好  
> **适用对象**: 任何改目录结构或新增文档/脚本的人  
> **最后更新**: 2026-11-10  
> **状态**: 最新 · **最终版**（冻结结构；增文件只登记不另起体系）  
> **可信度**: 高

**本文不替代导航。** 干活入口永远是 `docs/00-INDEX.md`（§0 秒跳 · §B · §F · **§F6 生产机**）。  
文件名精定位：`docs/FILE-LOCATOR.md`。  
读完应能：指出任意新文件该进哪一层，以及与 `AGENTS` / INDEX / PROGRESS 的关系。

---

## 0. 三分钟心智模型

```
意图（用户需求）
  → docs/00-INDEX.md     找对文档/脚本
  → AGENTS.md            铁律与流程
  → PROGRESS.md          产品/代码现状（禁记纯文档）
  → conventions / specs  怎么写好、写什么行为
  → ugb-android|server   改代码
  → scripts/android      真机证明（可见 UI）
  → evidence/            截图证据
```

---

## 1. 设计原则（5 条）

| # | 原则 | 含义 |
|---|---|---|
| 1 | **单一事实源** | 规则→`AGENTS.md`；导航→`00-INDEX`；产品进度→`PROGRESS`（禁记纯文档） |
| 2 | **按意图分层** | 产品 → 规格 → 实现 → 脚本 → 证据；禁止同一内容抄三份 |
| 3 | **工具薄包装** | `.agents/`（含 `cursor`/`claude`/`codex`）**只 `@`**，禁复制 `AGENTS` 正文；仓根三目录仅为 symlink |
| 4 | **证据可审计** | 客户端可见变更 → `evidence/`；大文件默认 gitignore |
| 5 | **密钥仓内灾备** | 约定路径入库；**文档只写路径不写明文** |

---

## 2. 根目录树

```
Test/
├── AGENTS.md                 # ★ 规则唯一事实源（宜短）
├── CLAUDE.md                 # Claude 加载序；@AGENTS.md
├── PROGRESS.md               # ★ 仅产品/代码进度
├── README.md                 # 仓说明（产品名 Gemorin IM）
├── .gitignore
├── docs/                     # 契约与导航（§3）
├── memory/                   # 决定 / 坑 / 词
├── reference/                # 平台摘录；经 reference-index 进入
├── scripts/                  # ★ 可执行（.ps1 权威；含 stress/）
├── ugb-android/              # 客户端 + README
├── ugb-server/               # 服务端 + README + deploy/
├── ugb-admin/                # Web 管理后台（Vite/React）
├── ugb-office/               # 游个伴产品官网（Vite/React · Motion/Lenis）
├── ugb-ios/                  # iOS 复刻（规范/进度/MCP；禁污染仓根 PROGRESS）
├── server-handoff/           # 换机密钥 · 压测 stamp · 反代快照
├── evidence/                 # 真机/压测证据（内容默认忽略）
├── tools/                    # 本机压测二进制缓存（gitignore）
├── .agents/                  # 工具与技能唯一落点（见 .agents/README.md）
│   ├── skills/               # 技能正文（权威）
│   ├── cursor/               # Cursor rules / skills 指针 / mcp
│   ├── claude/               # commands / agents / hooks / rules
│   └── codex/                # config / skills 指针
├── .cursor -> .agents/cursor # symlink（工具发现用）
├── .claude -> .agents/claude
└── .codex  -> .agents/codex
```

**根目录禁止：**

- 第二份全局手册（与 `AGENTS` / `00-INDEX` 并行）  
- 散落 `.tools/`、根级临时 `SKILL.md`、未登记任务草稿  
- 构建产物、随意 `captures/` / `screenshots/`（应用 `evidence/` 或 gitignore）

**已删除、勿恢复目录名：** `cucu_*` · `yougeban` · `TUIKit_Android` · `info` · `wepay`

---

## 3. docs/ 分层

| 路径 | 职责 | 何时改 |
|---|---|---|
| `00-INDEX.md` | **唯一任务导航** | 增删任何有价值文档/脚本后 |
| `FILE-LOCATOR.md` | **文件精定位**（非第二导航） | 模块/Activity/路径变更时 |
| `README.md` | 指向 INDEX + 本宪法 | 入口文案变时 |
| `product-overview.md` | 产品长什么样 | 产品形态变时 |
| `conventions/` | 协作元规范（清单见 INDEX §C2） | 流程/质量标准变时 |
| `workflow/` | 零干预总章程 + Android 闭环 + 服务端自部署 | 流程变时 |
| `ops/` | 排障 · 代码图 · 容灾 · 凭证 · **并发报告** | 运维事实变时 |
| `specs/` | 功能**行为**与约束（非字段百科；含 high-concurrency） | 功能变前/后 |
| `adr/` | 架构取舍（短文） | 有取舍时 |
| `05,07,08,12,13,13a,14` | 领域长文 | 领域变更时 |
| `reference-index.md` | → `reference/` | 增平台摘录时 |

### 权威冲突（听谁）

| 主题 | 权威 |
|---|---|
| 任务「打开哪篇」 | `docs/00-INDEX.md` |
| 铁律 / NEVER / 闭环 | `AGENTS.md` |
| 商城设计 | `docs/12` > `specs/mall.md` |
| API 形状 | Nest 同构见 `docs/07`；否则 `/api/ugb/...`；**字段以源码为准** |
| 安全 | `ai-manual.md` + `docs/13` / `13a` |
| 代码与 UI 质量 | `ai-quality-bar.md`（含**图片四角圆角**） |
| 进度记什么 | `progress-ledger.md`（**禁记纯文档**） |
| 底栏顺序 | `AGENTS` + ADR 0002 |
| 目录结构 | **本文** |

---

## 4. scripts/ 约定

| 目录 | 唯一用途 |
|---|---|
| `bootstrap/` | 本机工具链 |
| `build/` | 编译验证 |
| `android/` | **自治闭环**（装机 / 截图 / dump / 诊断） |
| `diagnose/` | ready / metrics + 综合诊断 |
| `deploy/` | 生产自部署 + 管理端部署（有回滚；行为变更**强制**，见 `server-autodeploy.md`） |
| `stress/` | 高并发展压测（阶梯 / vegeta·k6 / 写满载 / restore） |
| `ops/` | 运维对账等 |
| `device/` | 旧真机辅助 |
| `security/` | 冒烟 / 审计 |
| `admin/` | 管理端辅助脚本（若有） |

- **PowerShell 5.1 权威**；`.sh` 仅包装。  
- 新脚本 → `scripts/README.md` + `docs/00-INDEX.md` §D。

---

## 5. 工具目录约定

| 路径 | 放什么 | 禁止 |
|---|---|---|
| `.agents/skills/*/SKILL.md` | 技能**正文** | 与 AGENTS 矛盾的第二套铁律 |
| `.agents/cursor|claude|codex/skills` | 指向 `.agents/skills` 的短指针 | 复制全文；在仓根再建实体目录 |
| `.agents/cursor/rules/*.mdc` | `@AGENTS.md` + 极短约束 | 长篇手册 |
| `.agents/claude/agents/*.md` | 只读探索角色 | **代主线程**生产部署（部署只主 Agent） |
| 仓根 `.cursor`/`.claude`/`.codex` | **仅 symlink** → `.agents/<同名>/` | 改成实体目录或第二份副本 |

---

## 6. 证据与进度

| 产物 | 位置 | 规则 |
|---|---|---|
| 截图 / dump / logcat | `evidence/<任务>/` | 内容默认 gitignore |
| 产品/代码进度 | `PROGRESS.md` | **只记代码与功能**；纯文档会话不碰 |
| 文档变更 | 留在 `docs/` 等自身 | **不进** PROGRESS DELTA / 交接区「本次」 |

写法：`docs/conventions/progress-ledger.md`。

---

## 7. 增文件检查清单

1. 能否改已有文档一行解决？  
2. 应落入 `specs` / `adr` / `ops` / `workflow` / `conventions` 哪一层？  
3. 是否已登记 `docs/00-INDEX.md`？  
4. 是否复制了 `AGENTS` / INDEX 正文？（禁止）  
5. 是否含密钥明文？（禁止）  
6. 若仅文档 → 确认**未**改 `PROGRESS.md`  

---

## 8. 已冻结取舍（本版拍板）

| 项 | 决定 |
|---|---|
| 全局导航 | **仅** `docs/00-INDEX.md` |
| 目录宪法 | **本文**为最终结构说明 |
| SSH 私钥 | **不进仓**；宿主机 `~/.ssh/` |
| yinsheng 证书 | **保留灾备**；当前 Go 未引用，勿删 |
| specs 字段表 | **不维护第二份**；指向源码 |
| Go / JDK | `go.mod` 权威；JDK **17+** + `JAVA_HOME` |
| 弱网 | 可选加分；非闭环阻塞 |
| TUIKit | `docs/05` + ADR 0006 |
| UI 图片 | **四角必圆角**（质量杠 §5） |
| 页面返回 | **`ic_about_back` + 透明底**（`Widget.Ugb.BackButton`；质量杠 §5.5）；禁圆底 |
| 顶栏标题 | **相对整栏水平居中**（质量杠 §5.6）；左右加减控件不得挤偏标题 |
| PROGRESS | **只记代码/功能** |

结构再演进时：改 INDEX 登记 + 改本节对应表；**禁止**平行发明第三套目录故事。  
