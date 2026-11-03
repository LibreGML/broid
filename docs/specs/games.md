# Spec · 玩法

> **ROLE**: 单机/双人/多人游戏改动前必读  
> **READ_WHEN**: 改 `feature/game/**` 或 minigame / matchmaking / guandan API  
> **FACT_CHECK**: 2026-11-03

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 清单 |
| §2 | 邀请协议 |
| §3 | 权威源码 |
| §4 | 重构中（掼蛋 2v2） |

## 1. 清单

| 玩法 | 入口 | 状态 |
|---|---|---|
| 消消乐 Match3 | 交友一起玩 / 首页 | DONE（单机） |
| 五子棋 | 私聊一起玩 | DONE（1v1 邀约） |
| 小围棋 | 同上 | DONE |
| 双人扫雷 | 同上 | DONE |
| **掼蛋** | 私聊一起玩 → **将改为匹配大厅** | **REFACTOR**（现网仍是 1v1 伪掼蛋；真·2v2 见 `docs/specs/guandan-2v2.md`） |
| **标枪对决** | 私聊一起玩 | DONE 引擎；可选接入通用匹配队列（与掼蛋并行） |
| 你画我猜 | 同上 | DONE |

## 2. 邀请协议

`feature/game/dual/MiniGameInvite`（marker 如 `ugb_gomoku:<gameId>`）。  
掼蛋新局使用 `ugb_guandan:`（见 2v2 规格）；旧 `ugb_cards:` 废弃期返回迁移提示。

## 3. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `ugb-android/.../feature/game/**` |
| 邀请 | `feature/game/dual/` |
| Go 旧双人 | `internal/{gomoku,littlego,mines,cards,fight,drawguess,minigame}` |
| Go 新匹配/掼蛋 | `internal/matchmaking` · `internal/guandan`（**建设中**，以规格为准） |

## 4. 重构中 · 掼蛋真·2v2

| 文档 | 用途 |
|---|---|
| `docs/specs/guandan-2v2.md` | **行为规格 + 同事任务拆分** |
| `docs/adr/0007-guandan-2v2-matchmaking.md` | 架构决策 |

字段 / 幂等 / 断线恢复：以新 handler 与迁移为准，禁止在本文件复制第二份表。
