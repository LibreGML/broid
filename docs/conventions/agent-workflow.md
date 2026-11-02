# 智能体工作流

> **用途**: 并行、技能选择、部署操作纪律  
> **适用对象**: 多任务 / 派子代理前  
> **最后更新**: 2026-10-24  
> **状态**: 最新  
> **可信度**: 高  
> **配对**: `AGENTS.md` · `ai-manual.md` · `ai-quality-bar.md` · `server-autodeploy.md` · **团队并行全文** `vibe-coding-team-collab.md`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 原则 |
| §2 | Subagents |
| §3 | Skills |
| §4 | 部署 |
| §5 | 任务矩阵 |

## 1. 原则

1. **零干预**：`docs/workflow/ai-full-automation.md`；开发默认自决/自验/自部署，禁止请示式提问。  
2. 双端可并行，**接口契约先写清**；收官先补 `docs/specs/`。  
3. 广搜派子代理；主线程集成收口（**部署只主线程**）。  
4. 后端行为变更 **本会话强制自部署**（`AGENTS` §7.5），不问「要不要部署」。  
5. 遵守 `AGENTS` §5/§6/§6.5/§7/§7.5/§11 与质量杠。  
6. 有代码/功能才写 `PROGRESS`（**禁记文档**）。  

## 2. Subagents

| 用途 | 约束 |
|---|---|
| 代码定位 | 限 `ugb-android` / `ugb-server`；输出路径+结论 |
| 双端并行 | 任务书自包含；默认可读 |
| Review | 只报：构建、红线、边界、缺功能 PROGRESS |
| 禁止 | 子代理生产部署；扫已删历史目录 |

## 3. Skills

| 场景 | 加载 |
|---|---|
| 功能 / UI / 接口 | `.agents/skills/ugb-dev/SKILL.md` + `ai-full-automation.md` |
| 客户端可见改动 | `.agents/skills/android-verify/SKILL.md` |
| **后端行为自部署** | `.agents/skills/server-deploy/SKILL.md` |
| 编译验证 | `.agents/skills/verify/SKILL.md` |
| 诊断 | `.agents/skills/diagnose/SKILL.md` |
| 商城 | **`docs/12`** |

## 4. 部署（自部署 · 强制）

全文：`docs/workflow/server-autodeploy.md`。

1. `scripts/build/verify-server.ps1`  
2. **立刻** `scripts/deploy/deploy-server.ps1`（禁止只 `-PackageOnly` 当完成）  
3. 失败 rollback；冒烟 `/ready`  
4. 运行时事实变 → 更新 `PROGRESS`（含 release id）  
5. 「危险」= 需回滚能力 / 禁毁 Nest，**≠ 可跳过部署**  

## 5. 任务矩阵

| 任务 | 读 | 做 |
|---|---|---|
| 改 UI | INDEX §B + spec + 质量杠 | `feature/*` + 闭环 |
| 改 API | `docs/07` · `13a` · **自部署** | `internal/*` → deploy → ready |
| 动库 | `docs/08` · **自部署** | `migrations/` → deploy |
| 商城 | `docs/12` | mall 双端 |
| 游戏 | `specs/games.md` | `feature/game` |
| 排障 | `ops/troubleshooting` | diagnose / 闭环 |
