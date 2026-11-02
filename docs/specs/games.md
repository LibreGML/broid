# Spec · 玩法

> **ROLE**: 单机/双人游戏改动前必读  
> **READ_WHEN**: 改 `feature/game/**` 或 minigame API  
> **FACT_CHECK**: 2026-10-23

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 清单 |
| §2 | 邀请协议 |
| §3 | 权威源码 |

## 1. 清单（摘自 PROGRESS）

| 玩法 | 入口 | 状态 |
|---|---|---|
| 消消乐 Match3 | 交友一起玩 / 首页 | DONE（单机） |
| 五子棋 | 私聊一起玩 | DONE |
| 小围棋 | 同上 | DONE |
| 双人扫雷 | 同上 | DONE（浅紫靛 UI；长按插旗协同；8 邻数字；点数字旗齐则 chord） |
| 掼蛋（原打牌入口） | 同上 | DONE |
| 标枪对决（原双人格斗入口） | 同上 | DONE（实时自由投 schema v4；双方进局后随时可投/可同时；服务端抛物线命中头/身/腿） |
| 你画我猜 | 同上 | DONE（自由作画·答案藏心里；DRAWING 实时同步→确认→猜→画手判对错可重猜；color 用 signed ARGB） |

## 2. 邀请协议

`feature/game/dual/MiniGameInvite`（marker 如 `ugb_gomoku:<gameId>`）。

## 3. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `ugb-android/.../feature/game/**`（`cards` `drawguess` `fight` `mines` 等） |
| 邀请 | `feature/game/dual/` |
| Go | `ugb-server/internal/minigame/` 及各玩法子包（以目录名为准） |

字段 / accept 幂等 / 断线恢复：**以对应 handler 与 invite marker 实现为准**，不在本 spec 复制第二份表。
