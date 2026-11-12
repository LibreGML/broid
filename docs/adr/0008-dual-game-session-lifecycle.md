# ADR 0008 · 私聊 1v1 对局会话生命周期

> **状态**: 已采纳（2026-11-12）  
> **范围**: `gomoku` / `littlego` / `mines` / `fight` / `pool` / `drawguess`  
> **读者**: 改双人邀约玩法的同事与 AI

## 背景

私聊 1v1 对局以 MySQL 行为权威，无 Redis 房间。退回聊天不结束会话，旧邀请 marker 可在很久以后继续进入，产品不合理；表行与 `state_json` 也会无限堆积。

## 决策

1. **短会话模型**（非多日通信棋）：邀请短时有效，局中可短时重连，双离场 / 空闲后自动结束。  
2. **状态**：`WAITING` → `PLAYING` → `FINISHED`|`DRAW`；另增终端态 `EXPIRED` / `ABANDONED` / `SUPERSEDED`。SoftClose 期间仍为 `PLAYING`，靠 `soft_close_at` 表达。  
3. **常量**（`internal/minigame/lifecycle.go`）：InviteTTL=10m，SoftCloseTTL=30m，IdleTTL=30m（与 SoftClose 对齐），PresenceStale=2m。  
4. **Presence**：`host_last_seen_at` / `guest_last_seen_at` + absent 标志；GET/动作刷新在场；`POST /:id/leave` 显式离场（不认输）。**WAITING 上 leave 不立刻 EXPIRED**（邀请方常退回聊天催对方），仍靠 InviteTTL；`PLAYING` 双方 absent（或两侧 PresenceStale）写入 `soft_close_at`。  
5. **懒过期**：读/写路径 `EnsureFresh`；不依赖先上 cron。部署批处理历史脏 `WAITING`/`PLAYING`。  
6. **新邀请**：热 `PLAYING`（未 SoftClose、未 Idle）续旧；其余活跃旧局标 `SUPERSEDED` 后新建。  
7. **Rematch**：一律新建 `gameId`，旧行保持终态。  
8. **掼蛋 / matchmaking**：本期不改表模型；私人房已有离房关房。

## 后果

- 六套 dual service/handler 接入共享 lifecycle；Android 邀请卡需识别终态。  
- Migration 104 加 presence / soft_close 列。  
- 旧聊天邀请点开后可能提示「已过期，请重新邀请」——符合预期。

## 不做

- Redis 房间层  
- 物理 DELETE 热数据（可后续归档清空 `state_json`）  
- 把五子棋做成多日异步对弈
