# 工程地图（坐标摘要）

> **用途**: 迷路时的路径速查；**任务路由以 INDEX 为准**  
> **适用对象**: 不知改哪个目录时  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高  
> **权威**: 导航 → `docs/00-INDEX.md`；目录 → `docs/conventions/vibe-layout.md`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 任务摘要（详查 INDEX §B） |
| §2 | 树摘要 |
| §3 | 客户端坐标 |
| §4 | 服务端坐标 |
| §5 | 换机 |

## 1. 任务摘要

| 事 | 先读 | 落点 |
|---|---|---|
| Tab / 页面 UI | spec + 质量杠 §5 + **闭环** | `ugb-android/.../feature/<域>` |
| 接口 / 加表 | `docs/07` · `docs/08` | `ugb-server/internal/<域>` + `migrations/` |
| IM / 通话 / 语聊 | `docs/05` + ADR 0006 | `common/realtime` + vendored |
| 商城 | **`docs/12`** | `feature/mall` + `internal/mall` |
| 玩法 | `docs/specs/games.md` | `feature/game/**` |
| 部署 / 换机 | `docs/ops/disaster-recovery.md` | `ugb-server/deploy/` |
| 安全 | `ai-manual` + `docs/13` / `13a` | 依波次 |

## 2. 树摘要

权威全树：`vibe-layout.md` §2。

```
AGENTS.md · CLAUDE.md · PROGRESS.md
docs/ · memory/ · reference/ · scripts/ · evidence/
ugb-android/ · ugb-server/ · server-handoff/
.agents/ · .cursor/ · .claude/ · .codex/
```

勿恢复：`cucu_*` / `yougeban` / `TUIKit_Android` / `info` / `wepay`。

## 3. 客户端

| 项 | 值 |
|---|---|
| 包名 | `ge.mo.lin` |
| 主工程 | `ugb-android/app/` |
| Feature | `login friend trend main message mine voiceroom game mall gift web`（`family`/圈子已下线） |
| 网络 / TIM | `common/network` · `common/realtime` |
| Vendored | `tuicallkit` · `tuilivekit` · `atomic_x` |
| API | `https://minip.jsxzygb.com/ugb-api` |
| SDK | min 24 · compile 37 |

## 4. 服务端

| 项 | 值 |
|---|---|
| 入口 | `ugb-server/cmd/server` |
| 业务 | `internal/{auth,user,party,chat,im,trend,...}` |
| 迁移 | `migrations/` · `LatestVersion` ← `embed.go` |
| 部署 | `ugb-server/deploy/deploy.ps1` |

## 5. 换机

`docs/ops/disaster-recovery.md` · `docs/ops/credentials-ledger.md` · `scripts/README.md`
