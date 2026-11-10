@AGENTS.md

# Claude Code 补充

> **用途**: Claude 专属加载顺序；事实只在 `AGENTS.md`  
> **最后更新**: 2026-11-10  
> **状态**: 最新

## 加载顺序（强制）

1. `docs/00-INDEX.md`（唯一任务导航 · §0 秒跳 · §B 意图 · **§F 源码** · **§F6 生产机**；精定位 `docs/FILE-LOCATOR.md`） 
2. `PROGRESS.md` 交接区（产品/代码现状）
3. **零干预总章程** → `docs/workflow/ai-full-automation.md`（自决/自部署，禁止请示）  
4. 写代码 → `docs/conventions/ai-quality-bar.md`（含 §5.5 标准返回）  
5. 目录疑惑 → `docs/conventions/vibe-layout.md` · `project-map.md`  
6. 客户端可见 → `.agents/skills/android-verify/SKILL.md`  
7. 后端行为变 → `.agents/skills/server-deploy/SKILL.md`（本会话自部署）  
8. 高并发 / 压测 → `docs/specs/high-concurrency.md` · `scripts/stress/` · 并发报告  
9. 其它 → `.agents/skills/ugb-dev/SKILL.md` 或 `diagnose/SKILL.md` / `verify/SKILL.md`

## Claude 目录

| 项 | 路径 |
|---|---|
| MCP | `.mcp.json`（可空） |
| 权限 | `.agents/claude/settings.json`（仓根 `.claude` → symlink）；个人 `.claude/settings.local.json`（gitignore） |
| 路径规则 | `.agents/claude/rules/*.md`（需 `paths:`） |
| 命令 | `.agents/claude/commands/`（`/verify` `/loop` `/handoff`） |
| 工具总览 | `.agents/README.md` |

## 收工

- [ ] 未违反 NEVER / **§6.5 零干预** / §7 / §7.5 / §11  
- [ ] 未用提问代替执行；后端行为变则**已 deploy + ready**；客户端则有截图  
- [ ] **仅代码/功能**才更新 `PROGRESS.md`（纯文档禁止写入）  
