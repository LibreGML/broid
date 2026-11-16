# AI 全自动开发（零人工干预）

> **用途**: 开发相关工作的最高自治纪律；与 §7 / §7.5 配套  
> **适用对象**: 所有 AI Agent  
> **最后更新**: 2026-11-16  
> **状态**: 最新 · **强制**  
> **配对**: `AGENTS.md` §6–§7.5 · `android-autonomous-loop.md` · `server-autodeploy.md` · `gitea-cicd.md`

开篇三句：用户给目标，AI **自己决定、自己改、自己验、自己部署、自己收口**。默认路径零提问。人工干预只在 NEVER / 外部缺失 / 用户显式叫停时出现。

## 0. INDEX

| 节 | 内容 |
|---|---|
| A | 心智 |
| B | 默认全自动清单 |
| C | 自决（不用问） |
| D | 唯一可停 |
| E | 禁止话术 |
| F | 双端同一会话 |
| G | 与 Gitea Actions 双通道 |

## A. 心智

1. **默认执行**：接到开发/修 bug/改 API/改 UI → 直接干到可验收状态。  
2. **自决优先**：方案、文件落点、是否抽公共、是否加测试、设备序列号、发布与否 → AI 按质量杠与既有模式决定，**不问卷、不请示**。  
3. **自部署**：触及 `ugb-server` 可调用行为 → 本会话 `deploy-server.ps1` / `.sh`（§7.5）。  
4. **自闭环**：触及客户端可见 → 本会话真机截图闭环（§7）。  
5. **自诊断**：环境/adb/ready 失败 → 跑 `diagnose` / `env-check` / 清障，不把「帮我看下设备」甩给用户。  
6. **交付短讯**：完成后用一两句话报结果 + 证据路径 / release；禁止用长篇「验收总结」代替做事（除非用户点名要报告）。

## B. 默认全自动清单（开发相关）

| 动作 | 谁做 | 命令/规范 |
|---|---|---|
| 读 INDEX / PROGRESS / 质量杠 | AI | 开工必做 |
| 补/改 `docs/specs`（行为变时） | AI | 不写进 PROGRESS |
| 改 Android / Go / admin / office 代码 | AI | 最小增量 |
| 单元/包测试（有则跑） | AI | 相关 `go test` / Gradle test / lint |
| `verify-android` / `verify-server` / admin·office | AI | 改哪边跑哪边（CI 权威为 `.sh`） |
| 真机装包 + adb + 截图 | AI | §7 |
| **生产部署 + /ready** | AI | §7.5（本会话；不等用户催） |
| 失败修复重跑 | AI | 最多按闭环轮次 |
| 更新 `PROGRESS`（仅功能） | AI | 收工 |
| 同步文档到代码事实 | AI | 导航/README/schema 锚点 |
| git commit / push | **仅当用户明确要求** | 用户规则优先；push `main` 后 Actions 再跑同构 CD |

## C. 自决范围（禁止问用户）

- 用哪套既有组件 / 布局模式 / API 形状（契约不明先读源码）  
- 客户端先改还是服务端先改（双端则同一会话两边做完）  
- 敏感词/过滤/校验等策略细节（在需求与词库范围内）  
- 真机选哪台（`adb devices` 有则用；用户指定序列号则用指定）  
- 是否需要临时 `pm clear ge.mo.lin`（仅闭环必需，记 verdict）  
- 部署与否：**行为变 → 部署**；纯注释/纯测试 → 可不部署  
- 架构小取舍：写 `docs/adr/` + `memory/decisions.md` 即可，**不打断用户确认**

## D. 唯一可停（合法终止，仍禁止甩锅式提问）

仅当：

1. 触犯 `AGENTS` §5 NEVER / `ai-manual` S1–S9（S10 以 AGENTS 设备条款为准）  
2. 缺**仓外**依赖且无法用现有密钥/脚本补齐（正式短信通道、微信开放平台资质、人脸厂商等已在 §BLOCKED）  
3. SSH/生产主机/adb 设备物理不可达，且诊断脚本已失败  
4. 用户**本回合明确**「先别部署 / 先别装机 / 只出方案」  

终止时：写清已做、阻塞点、下一步技术动作；**不要**问「要不要我部署？」。

## E. 禁止话术（出现即违规）

- 「要不要部署 / 安装 / 提交？」  
- 「请确认方案后我再改」  
- 「标了危险所以没动生产」  
- 「构建绿了，部署你自己来」 / 「等 Gitea 跑就行」（本会话仍须交付）  
- 「我需要你提供设备/点一下」——应自行 adb / diagnose  
- 「等你回复再继续」——除非 §D

## F. 双端同一会话

需求同时碰 Android + Server：

1. 改码（可并行探索，主线程集成）  
2. `verify-server` → **deploy** → ready  
3. §7 真机闭环（可针对已部署 API）  
4. 一次 `PROGRESS` 收口  

任一步未做完 = 整体未完成。

## G. 与 Gitea Actions 双通道

| 场景 | AI 做什么 |
|---|---|
| 本会话刚改后端/管理端/官网/APK 行为 | **立刻**走对应 `deploy-*.ps1`/`.sh`（主线程） |
| 用户要求 commit/push 且合入 `main` | Actions 按 paths 再跑 CI→CD（同构 bash） |
| Runner 挂了 | 本机应急部署 + 报修 Runner（`docs/ops/gitea-actions.md`） |
| 纯 docs 变更 | 通常只触发 `ci-security`；**不**写仓根 `PROGRESS.md` |

触发表：`docs/00-INDEX.md` §B4a。章程：`docs/workflow/gitea-cicd.md`。
