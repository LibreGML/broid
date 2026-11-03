# Spec · 掼蛋真·2v2 + 匹配（交接专用）

> **ROLE**: 掼蛋重构唯一行为规格；接手同事 / AI 开工必读  
> **READ_WHEN**: 改匹配、掼蛋规则、四座牌桌 UI、`api/ugb/guandan/*` / `matchmaking/*`  
> **FACT_CHECK**: 2026-11-03 · 对照现仓 `internal/cards`（**现状非真掼蛋**）  
> **ADR**: `docs/adr/0007-guandan-2v2-matchmaking.md`  
> **并列任务**: 标枪见 `docs/specs/games.md` + `internal/fight`（可共用匹配骨架）

---

## 0. INDEX

| 节 | 内容 |
|---|---|
| 1 | 现状与差距（必读） |
| 2 | 产品目标 / DoD |
| 3 | 匹配架构 |
| 4 | 牌局状态机与规则边界 |
| 5 | API 草案（落点） |
| 6 | 数据模型 |
| 7 | Android 改造 |
| 8 | 工作拆分（给同事） |
| 9 | 验证与禁区 |
| 10 | 源码锚点 |

---

## 1. 现状与差距（仓库事实）

| 项 | 现仓事实 | 目标 |
|---|---|---|
| 名义 | UI/文案「掼蛋」 | 真掼蛋 2v2 |
| 人数 | **2**（`hostUserId`/`guestUserId`） | **4**（两队对家） |
| 牌具 | 一副牌切半，各 13 张；出**单张**比大小 | 双副牌掼蛋完整牌型 + 级牌/逢人配等（见 §4） |
| 进局 | 私聊 `MiniGameInvite` → `POST api/ugb/cards/invite` | 匹配队列 / 组队 / 房间为主；私聊仅分享房号或组队邀请 |
| 表 | `ugb_cards_game` | 新 `ugb_guandan_match` · `ugb_guandan_game` · `ugb_guandan_party`（名可微调，须 `ugb_`） |
| 引擎 | `internal/cards/engine.go` | **新建** `internal/guandan/engine`；旧 cards **冻结** |

**结论**: 不是「加两个座位」能完成；**匹配 + 规则 + UI + API** 整链重构。

---

## 2. 产品目标 / DoD

### 2.1 MUST

- [ ] 单人排队可在合理时间匹配到 4 人局并自动分队开局  
- [ ] 两人组队排队，只与另一支两人队对阵（对家固定为队友）  
- [ ] 私人房间：创建 → 邀请/房号 → 四人 Ready → 开局  
- [ ] 牌桌四座布局；己方手牌私密；对家/对方手牌仅数量  
- [ ] 出牌/过牌/胜负/升级由服务端裁决；防篡改  
- [ ] 断线重连：拉 `GET game` 恢复座位与手牌视角  
- [ ] Android 真机闭环（§7）+ 服务端自部署（§7.5）  
- [ ] 旧 `cards` 入口不导致崩溃（引导或只读提示）

### 2.2 标枪（同批同事可并行）

- [ ] 保持现有实时投掷权威（`fight` schema v4）  
- [ ] 可选：`FIGHT_SOLO_QUEUE` 走同一 `matchmaking`（1v1）  
- [ ] 不阻塞掼蛋主路径

### 2.3 完成定义

交接方可勾选 §2.1 全部 + `PROGRESS` 写明 release / 证据路径。

---

## 3. 匹配架构

```
Client                    matchmaking                      guandan
  |-- enqueue SOLO ------>| 队列(Redis或DB) |                |
  |-- create PARTY ------->| party + 成员   |                |
  |-- enqueue PARTY ------>| 队队列配对     |-- createGame ->| 4 seats deal
  |-- create/join ROOM --->| room seats     |-- start ------>|
  |<-- ticket/status ------|                |                |
  |-- poll/ready --------->|                |                |
```

### 3.1 组件（Go）

| 包 | 职责 |
|---|---|
| `internal/matchmaking` | 队列、票证 Ticket、房间、Ready、超时踢出、配对算法 |
| `internal/guandan` | 牌局引擎、HTTP、与 matchmaking 的 `OnMatchFound` |
| `internal/minigame` | 继续提供锁/错误类型/修订中间件；**不再**假设仅 2 人 |

### 3.2 配对规则（SOLO）

1. FIFO 或分桶（首期 FIFO 即可）  
2. 凑满 4 人 → 随机洗座位 → 固定对家为队友  
3. 创建 `guandan` 局 `WAITING_READY` → 全体 Ready 或倒计时强制开 → `PLAYING`  
4. 超时（建议队列 120s / Ready 30s）回队或取消并通知

### 3.3 组队（PARTY）

1. 队长 `POST party` → 邀请好友（IM marker 或站内邀请）  
2. 满 2 人且都 Ready → `enqueue party`  
3. 与另一 party 配对；**禁止**拆队；座位保证队友对家

### 3.4 并发

- 配对与入座用事务 / `SELECT FOR UPDATE` 或 Redis 原子脚本  
- 参考 `internal/minigame` 行锁与 `concurrency_mysql_test.go` 写匹配并发测

---

## 4. 牌局状态机与规则边界

### 4.1 状态

`MATCHING` → `SEATING` → `READY` → `PLAYING` → `SETTLING` → `FINISHED`  
（可用更细子状态；写入 API 文档）

### 4.2 规则范围（首期 MUST）

以大众掼蛋约定为准，服务端实现并单测：

- 双副牌（含大小王）  
- 四人轮流出牌；对家协作  
- 基础牌型：单、对、三带、顺子、连对、钢板、炸弹、同花顺、天王炸（具体枚举在引擎常量表冻结）  
- 级牌 / 逢人配（红心级牌）  
- 头游/末游与升级、是否继续打本级  

**首期可不做**（登记差异即可）：网络级段位、贡还贡复杂变体之外的地方规则、录像分享。

### 4.3 与旧 engine 关系

`cards/engine.go` **禁止**再扩功能；新逻辑只进 `guandan/`。

---

## 5. API 草案（路径落在 `/api/ugb/`）

> 最终字段以 handler + migration 为准；此处约束资源形状。鉴权：全部 `RequireAuth`。

### 5.1 matchmaking

| Method | Path | 说明 |
|---|---|---|
| POST | `matchmaking/queue` | body: `{gameType:"GUANDAN"\|"FIGHT", mode:"SOLO"\|"PARTY", partyId?}` |
| DELETE | `matchmaking/queue` | 取消排队 |
| GET | `matchmaking/ticket` | 当前票：排队中 / 已分配 matchId |
| POST | `matchmaking/party` | 创建两人队 |
| POST | `matchmaking/party/{id}/invite` | 邀请 |
| POST | `matchmaking/party/{id}/ready` | 队员 Ready |
| POST | `matchmaking/rooms` | 建私人房 |
| POST | `matchmaking/rooms/{code}/join` | 加入 |
| POST | `matchmaking/rooms/{id}/ready` | 座位 Ready |
| POST | `matchmaking/rooms/{id}/start` | 房主开（或满员自动） |

### 5.2 guandan

| Method | Path | 说明 |
|---|---|---|
| GET | `guandan/{id}` | 视角快照（手牌仅自己） |
| POST | `guandan/{id}/ready` | |
| POST | `guandan/{id}/play` | 出牌意图 |
| POST | `guandan/{id}/pass` | |
| POST | `guandan/{id}/resign` | 认输/解散策略产品定（默认整队判负） |

旧 `api/ugb/cards/*`：保留至多一个版本周期，返回明确错误码 `GAME_MIGRATED`。

---

## 6. 数据模型（新表 · 仅 `ugb_`）

示意（迁移号接手时取 `LatestVersion+1`）：

- `ugb_match_ticket`：user_id, game_type, mode, party_id, status, created_at  
- `ugb_match_party`：id, game_type, leader_id, status  
- `ugb_match_party_member`：party_id, user_id, ready  
- `ugb_match_room`：code, game_type, host_id, status  
- `ugb_match_room_seat`：room_id, seat, user_id, ready  
- `ugb_guandan_game`：id, match_ref, level_rank, status, state_json, version, updated_at  
- `ugb_guandan_player`：game_id, user_id, seat, team, hand_count（手牌在 state 或加密列）

**禁止** `ALTER` Nest 表。

---

## 7. Android 改造

| 现路径 | 动作 |
|---|---|
| `feature/game/cards/*` | 重构为四座牌桌 + ViewModel；或新建 `feature/game/guandan/` 后旧 Activity 重定向 |
| `feature/game/dual/MiniGameInvite` | 增 `GUANDAN` marker；`CARDS` 标废弃 |
| 入口 | 私聊「一起玩」→ 匹配大厅（模式三选一）为主；保留分享房号 |
| 网络 | `ApiService` 增 matchmaking + guandan；删减对旧 cards 依赖 |
| 质量杠 | 圆角、返回 `ic_about_back`、顶栏标题居中 |

标枪：`feature/game/fight/*` 并行维护；队列入口可复用大厅。

---

## 8. 工作拆分（建议两人并行）

| 轨 | Owner 建议 | 交付 |
|---|---|---|
| A 匹配后端 | 同事 1 | `matchmaking` 包 + 迁移 + 并发测 + 部署 |
| B 掼蛋引擎 | 同事 1/2 | `guandan` engine 单测金样例 |
| C Android 大厅+牌桌 | 同事 2 | 匹配 UI + 四座桌 + 真机证据 |
| D 标枪 | 同事 2 可穿插 | 队列接入或体验打磨；不挡 A/B |

顺序：**匹配骨架可跑空房间** → 引擎可单测 → 客户端对接 → 联调。

---

## 9. 验证与禁区

- 验证：`verify-server` → `deploy-server` → ready；Android §7 截图  
- 压测：4×N 虚拟用户进 SOLO 队列（可扩 `scripts/stress`）  
- NEVER：mock 冒充匹配成功；客户端自判胜负；改非 `ugb_` 表  

---

## 10. 源码锚点（只读对照）

| 用途 | 路径 |
|---|---|
| 旧掼蛋（对照勿扩） | `ugb-server/internal/cards/` · `ugb-android/.../feature/game/cards/` |
| 邀请 | `ugb-android/.../feature/game/dual/MiniGameInvite.kt` |
| 锁/错误 | `ugb-server/internal/minigame/` |
| 标枪 | `ugb-server/internal/fight/` · `feature/game/fight/` |
| 表 | `migrations/000072_create_ugb_dual_games.up.sql`（`ugb_cards_game`） |
| 路由登记 | `docs/13a-route-authorization.md`（新路由必须补） |
| 玩法总表 | `docs/specs/games.md` |
