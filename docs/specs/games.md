# Spec · 玩法

> **ROLE**: 单机/双人/多人游戏改动前必读  
> **READ_WHEN**: 改 `feature/game/**` 或 minigame / matchmaking / guandan API  
> **FACT_CHECK**: 2026-11-12

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 清单 |
| §2 | 邀请协议 |
| §2.5 | **私聊 1v1 会话生命周期** |
| §3 | 权威源码 |
| §4 | 重构中（掼蛋 2v2） |

## 1. 清单

| 玩法 | 入口 | 状态 |
|---|---|---|
| 消消乐 Match3 | 交友一起玩 / 首页 | DONE（单机） |
| 五子棋 | 私聊一起玩 | DONE（1v1 邀约） |
| 小围棋 | 同上 | DONE |
| 双人扫雷 | 同上 | DONE |
| **掼蛋** | 私聊一起玩 → **匹配大厅**（单人 / 组队 / 私人房） | **CODE DONE · 待部署+真机**（真·2v2；见 `docs/specs/guandan-2v2.md` §11）；旧 1v1 冻结 |
| **标枪对决** | 已下线 | API `410 GAME_REMOVED`；旧聊天邀请不可进局 |
| **台球** | 私聊一起玩 | CODE：1v1 邀约 + 结算态同步（migration 103）；待部署 |
| 你画我猜 | 同上 | DONE |

## 2. 邀请协议

`feature/game/dual/MiniGameInvite`（marker 如 `ugb_gomoku:<gameId>`；服务端解析 `internal/minigame/invite.go`，两端 marker 表必须同步）。

| marker | 数字含义 | 点开行为 |
|---|---|---|
| `ugb_gomoku:` `ugb_littlego:` `ugb_mines:` `ugb_fight:` `ugb_pool:` `ugb_drawguess:` | 对局 ID | 进双人对局页 |
| `ugb_guandan:` | **6 位房号**（非对局 ID） | 进掼蛋大厅并自动入座 |
| `ugb_guandanparty:` | partyId | 进掼蛋大厅并加入队伍（即准备） |
| `ugb_cards:`（废弃） | 旧 1v1 对局 ID | 进掼蛋大厅 + 迁移提示；服务端 invite/accept/rematch 返回 410 `GAME_MIGRATED` |

掼蛋不再走「双人邀约 → 直接进局」：私聊只负责分享房号 / 组队邀请，开局由 matchmaking 决定。

## 2.5 私聊 1v1 会话生命周期

覆盖：`gomoku` / `littlego` / `mines` / `fight` / `pool` / `drawguess`。权威实现：`internal/minigame/lifecycle.go` + ADR `0008`。

| 规则 | 行为 |
|---|---|
| 邀请 TTL | `WAITING` 超过 **10m** → `EXPIRED`（不可再应邀） |
| SoftClose | 双方离场（`leave` 或两侧 `last_seen` 超过 **2m**）写入 `soft_close_at`；满 **30m** → `ABANDONED` |
| Idle | `PLAYING` 且无有效操作超过 **30m** → `ABANDONED`（与 SoftCloseTTL 对齐） |
| 新邀请 | 热 `PLAYING`（未 SoftClose）→ 续旧局；否则旧活跃局 → `SUPERSEDED` 并新建 |
| Rematch | 新建 `gameId`；旧局保持终态 |
| Leave | `POST /api/ugb/{game}/:id/leave`：离场、不认输；**WAITING 不立刻过期**（可退回聊天催对方，仍受 InviteTTL 10m） |
| 终态 | `FINISHED` / `DRAW` / `EXPIRED` / `ABANDONED` / `SUPERSEDED` → 聊天卡不可续玩，需重新邀请 |
| 懒过期 | Get/Invite/Accept/动作路径先 `EnsureFresh`；关闭态 Get/Accept 返回 410 |
| 标枪 | `api/ugb/fight/*` 一律 `410 GAME_REMOVED`；客户端旧邀请不可进局 |
| 脏局批处理 | migration 106：`created_at` 超 30m 强制关闭；**107**：WAITING 超 **10m** → EXPIRED（对齐 InviteTTL） |

客户端：返回/显式退出调 leave；邀请卡按 `status` 显示可进入 / 已过期 / 已结束。

## 3. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `ugb-android/.../feature/game/**` |
| 邀请 | `feature/game/dual/` |
| Go 旧双人 | `internal/{gomoku,littlego,mines,cards,fight,pool,drawguess,minigame}` |
| Android 掼蛋 | `feature/game/guandan/`（大厅 + 四座桌） |
| Go 新匹配/掼蛋 | `internal/matchmaking` · `internal/guandan`（`engine/` 为纯规则；migration 96） |

## 4. 掼蛋真·2v2（代码已落，待部署/真机）

| 文档 | 用途 |
|---|---|
| `docs/specs/guandan-2v2.md` | **行为规格 + 同事任务拆分** |
| `docs/adr/0007-guandan-2v2-matchmaking.md` | 架构决策 |

字段 / 幂等 / 断线恢复：以新 handler 与迁移为准，禁止在本文件复制第二份表。
