# `.agents/` — 工具与技能唯一落点

> **用途**: 仓内 Agent 工具配置与技能正文的权威目录  
> **最后更新**: 2026-11-10  
> **状态**: 最新

## 布局（精确）

| 路径 | 内容 |
|---|---|
| `.agents/skills/` | 技能**正文**（权威） |
| `.agents/OPS_SKILLS_INDEX.md` | 运维 / SRE skills 索引 |
| `.agents/cursor/` | Cursor：`rules/` · `skills/` 指针 · `mcp.json` |
| `.agents/claude/` | Claude：`commands/` · `agents/` · `hooks/` · `rules/` · `skills/` · `settings.json` |
| `.agents/codex/` | Codex：`config.toml` · `agents/` · `rules/` · `skills/` |

**禁止**在仓根再建 `.cursor` / `.claude` / `.codex`（含软链接）；一律只改本树。

## 技能正文入口（常用）

| 技能 | 路径 |
|---|---|
| Android 闭环 | `skills/android-verify/SKILL.md` |
| 服务端自部署 | `skills/server-deploy/SKILL.md` |
| 功能开发 | `skills/ugb-dev/SKILL.md` |
| 构建验证 | `skills/verify/SKILL.md` |
| 诊断 | `skills/diagnose/SKILL.md` |
| 生产运维 | `skills/ugb-ops/SKILL.md` · 见 `OPS_SKILLS_INDEX.md` |

## 维护

1. 新增技能 → 写入 `.agents/skills/<name>/`，并登记 `docs/00-INDEX.md` §B7（运维类另登 `OPS_SKILLS_INDEX.md`）。  
2. 改 Cursor / Claude / Codex 配置 → **只改** `.agents/cursor|claude|codex/`。  
3. 全文事实仍只在 `AGENTS.md`；本树只 `@` 引用，禁止复制铁律正文。  
4. 全局导航：`docs/00-INDEX.md`；目录宪法：`docs/conventions/vibe-layout.md` §2 / §5。
