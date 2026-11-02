# ugb-ios 目录精定位

> 仓内 iOS 树**唯一**文件索引；全局任务仍先看 `docs/00-INDEX.md`，全仓细表见 `docs/FILE-LOCATOR.md` §6。  
> **最后更新**: 2026-11-02

## 定位顺序

1. `README.md` → 入口  
2. `REPLICA_SPEC.md` → 硬约束 / 页 / 接口 / DoD  
3. `AUTOMATION.md` → 能否全自动 / 命令行 / BLOCKED  
4. `MCP_XCODE.md` → Xcode MCP  
5. `SKILLS_INDEX.md` → 按任务加载 skill  
6. `PROGRESS.md` → 仅本目录进度  
7. `APPENDIX_API.md` / `RESOURCE_MAP.md` → API 与资源勾选  
8. `scripts/` → 真机闭环骨架  

## 文件表

| 路径 | 一句话 |
|---|---|
| `README.md` | 目录说明 |
| `REPLICA_SPEC.md` | 复刻规范正文 |
| `AUTOMATION.md` | 自动化边界与 SOP |
| `MCP_XCODE.md` | MobileBuildMCP 说明 |
| `FILE_INDEX.md` | 本文件 |
| `APPENDIX_API.md` | 187 HTTP 路径 |
| `RESOURCE_MAP.md` | 安卓→iOS 资源映射勾选 |
| `SKILLS_INDEX.md` | skills 分类 |
| `PROGRESS.md` | iOS 进度（隔离仓根） |
| `BUGS.md` | 执行时创建；Open 必须归零 |
| `skills-lock.json` | skills 锁 |
| `scripts/README.md` | 脚本说明 |
| `scripts/env-check.sh` | 环境检查（占位→落地） |
| `scripts/build-install.sh` | 编装真机 |
| `scripts/capture.sh` | 真机截图 |
| `scripts/verify-loop.sh` | 单轮验收 |
| `.cursor/mcp.json` | Cursor MCP |
| `.mcp.json` | MCP 备份 |
| `.mobilebuildmcp/config.yaml` | MCP workflows |
| `.agents/skills/<name>/SKILL.md` | 各 skill 正文 |
| `evidence/` | 真机证据（执行时） |
| `Config/` `App/` `Sources/` | 实现时按 REPLICA_SPEC §2.2 创建 |

## 禁区

- 不修改 `ugb-android/`、`ugb-server/`、仓根 `PROGRESS.md`  
- 不把 iOS 进度写入仓根文档索引以外的进度账本（INDEX 可有**指针**，PROGRESS 不可有 iOS DELTA）
