# ADR 0007 · 掼蛋真·2v2 与通用匹配骨架

> **状态**: 已采纳（2026-11-03）  
> **范围**: `ugb-server` 玩法匹配 + `cards`→掼蛋重构；标枪可复用匹配骨架的 1v1 队列  
> **读者**: 接手掼蛋 / 标枪的同事与 AI

## 背景

现网「掼蛋」实为 **1v1 半副牌出单牌**（`internal/cards` · `host/guest`），经私聊 `MiniGameInvite` 邀约，**不是**掼蛋规则，也没有 4 人匹配。产品要求：**彻底重构**为真实 **2v2 掼蛋** + **真实匹配机制**；标枪对决继续 1v1 实时投掷，但匹配/房间能力与掼蛋对齐到同一套队列基础设施。

## 决策

1. **新建匹配域** `ugb-server/internal/matchmaking/`（禁止在旧 `cards` 上硬塞第 3、4 人）。  
2. **新建掼蛋域** `ugb-server/internal/guandan/` + 新表 `ugb_guandan_*`；旧 `ugb_cards_game` / `api/ugb/cards/*` **冻结只读兼容一期**，客户端入口文案仍叫掼蛋但切到新 API。  
3. **座位模型**：4 席 `A1 A2 B1 B2`，对家同队（A1↔A2，B1↔B2）；禁止再使用 host/guest 二元语义。  
4. **匹配模式（MUST 首期全做）**  
   - `SOLO_QUEUE`：单人进队，服务端凑 4 人并随机分队  
   - `PARTY_QUEUE`：2 人组队（队长邀请队友）→ 队进队 → 匹配另一队  
   - `PRIVATE_ROOM`：房主建房 / 房号或分享链入座 → 满 4 且全 Ready 开局  
5. **权威在服务端**：发牌、级牌、贡牌、出牌合法性、胜负与升级只在 Go；客户端只渲染与提交意图。  
6. **实时通道**：匹配态用短轮询或现有 HTTP + `updatedAt` 修订（对齐 minigame）；牌局内优先与标枪同级的权威推演；后续可加 WS，但不阻塞首期。  
7. **标枪**保留 `internal/fight` 1v1 引擎；可选接入 `matchmaking` 的 `FIGHT_SOLO_QUEUE`，不与掼蛋牌桌耦合。

## 后果

- 工作量大：规则引擎几乎重写；迁移新表；Android `feature/game/cards` 改为四座 UI。  
- 旧私聊「掼蛋邀请」marker 需版本化（`ugb_guandan:`），旧 `ugb_cards:` 进局提示「请更新」或引导新匹配大厅。  
- 需压测匹配队列与锁（参考 `minigame` 行锁与并发测试习惯）。

## 不做（本期）

- 赌博/筹码结算  
- 跨服多区域匹配  
- 用 UIKit 重做整 App（Android 继续现有栈）
