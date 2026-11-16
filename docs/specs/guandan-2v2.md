# Spec · 掼蛋真·2v2 + 匹配（交接专用）

> **ROLE**: 掼蛋重构唯一行为规格；接手同事 / AI 开工必读  
> **READ_WHEN**: 改匹配、掼蛋规则、四座牌桌 UI、`api/ugb/guandan/*` / `matchmaking/*`  
> **FACT_CHECK**: 2026-11-03 · 代码已落 `internal/{matchmaking,guandan}` + migration 96 + Android `feature/game/guandan/`；**待生产部署与真机闭环**  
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

> 2026-11-03 起上表「目标」列已在代码落地（见 §11）；「现仓事实」列仅描述旧 `cards`（已冻结）。

---

## 2. 产品目标 / DoD

### 2.1 MUST

- [x] 单人排队可在合理时间匹配到 4 人局并自动分队开局（代码 + MySQL 并发测；生产待部署）  
- [x] 两人组队排队，只与另一支两人队对阵（对家固定为队友）  
- [x] 私人房间：创建 → 邀请/房号 → 四人 Ready → 开局  
- [x] 牌桌四座布局；己方手牌私密；对家/对方手牌仅数量（Android 代码；真机截图待补）  
- [x] 出牌/过牌/胜负/升级由服务端裁决；防篡改  
- [x] 断线重连：`GET matchmaking/ticket`（返回 `IN_GAME`+`gameId`）→ `GET guandan/{id}` 恢复座位与手牌视角  
- [ ] Android 真机闭环（§7）+ 服务端自部署（§7.5）  
- [x] 旧 `cards` 入口不导致崩溃（服务端 410 `GAME_MIGRATED`；客户端重定向大厅并提示）

### 2.2 标枪（同批同事可并行）

- [ ] 保持现有实时投掷权威（`fight` schema v4）  
- [ ] 可选：`FIGHT_SOLO_QUEUE` 走同一 `matchmaking`（1v1）——**首期未接**：`gameType:"FIGHT"` 统一返回 400 `GAME_TYPE_UNSUPPORTED`；队列锁行 `FIGHT` 已预置  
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
4. 超时：票 **120s** 未配上 → `EXPIRED`（客户端提示重来）；匹配局 **Ready 30s** 未齐 → 服务端强制开局（掉线者由出牌超时托管）  
5. 心跳：排队期间客户端每 2s `GET ticket`，刷新 `last_seen_at`；超过 **15s** 无心跳的票不参与配对（防幽灵玩家）  
6. 触发：入队事务内即时配对；轮询时对排队 >4s 的票补一次配对

### 3.3 组队（PARTY）

1. 队长 `POST party` → `POST party/{id}/invite`（返回 `inviteText`，由私聊代发 marker `ugb_guandanparty:<partyId>`）  
2. 被邀请人点开 → `POST party/{id}/ready {ready:true}`（INVITED→JOINED 并准备）；队长也需准备  
3. 满 2 人且都 Ready → 队长 `POST queue {mode:"PARTY",partyId}`；每名队员各持一张带 `party_id` 的票  
4. 与另一 party 配对；**禁止**拆队；座位保证队友对家（A 队 = 座 0/2，B 队 = 座 1/3）  
5. 任一成员 `leave` 或取消排队 → 整队票取消、队伍回 `OPEN` 且全员取消准备；队长离开 = 解散

### 3.4 并发

- 配对与入座：同一事务内先锁 `ugb_match_queue_lock`（按 gameType 一行）再锁 party / room 行，锁序固定防死锁  
- 牌局：`ugb_guandan_game` 行锁覆盖「读→推进超时→裁决→写」；写操作支持 `X-Game-Revision`（=上次快照 `updatedAt`），不一致 409 `GAME_VERSION_CONFLICT`  
- 并发测：`internal/matchmaking/matchmaking_mysql_test.go`（8 人并发 SOLO → 恰好 2 桌）

---

## 4. 牌局状态机与规则边界

### 4.1 状态

分两层（原草案把两层混成一条链，实现按下表冻结）：

| 层 | 状态 | 载体 |
|---|---|---|
| 匹配（每用户） | `IDLE` / `QUEUED` / `IN_PARTY` / `IN_ROOM` / `IN_GAME` | `GET matchmaking/ticket` 的 `status` |
| 票 | `QUEUED` → `MATCHED` \| `CANCELLED` \| `EXPIRED` | `ugb_match_ticket.status` |
| 队伍 | `OPEN` → `QUEUED` → `MATCHED` \| `DISBANDED` | `ugb_match_party.status` |
| 房间 | `OPEN` → `STARTED` \| `CLOSED` | `ugb_match_room.status` |
| 牌局 | `READY` → `PLAYING` ⇄ `SETTLING` → `FINISHED` | `ugb_guandan_game.status` |

- `READY`：匹配局等待四人确认（30s 后强制开局）；私人房已在房内 Ready，牌局直接 `PLAYING`  
- `SETTLING`：一副结束展示结果 6s，期间完成升级，随后自动发下一副（含进贡/还贡）  
- `FINISHED`：某队过 A，或任一玩家认输（整队判负）  
- 出牌超时 **30s**：跟牌者自动「不出」，领出者自动出最小单张（`play.auto=true`）；超时均由轮询懒推进
- 托管：玩家可一键托管；**连续 2 次**出牌超时自动托管（手动出牌/不出清零计数）。托管座位轮到时等 1.2s 后由服务端机器人（`BotActForced`，八大口诀）代打；状态 `State.hosted[4] / timeouts[4]`，整场保留至本人取消
- 服务端主动推进：`Service.Run` 每 250ms 处理到期对局（出牌超时 / 托管思考 / 练习机器人 1.6s），每 10s 全量扫一次活跃局补登记；多实例安全（行锁）。真人局四家都离线也会靠超时→托管打完；练习局只驱动机器人座位，人类座位不托管就停在其回合

### 4.2 规则范围（首期 MUST）

以大众掼蛋约定为准，服务端实现并单测：

- 双副牌（含大小王）  
- 四人轮流出牌；对家协作  
- 基础牌型：单、对、三带、顺子、连对、钢板、炸弹、同花顺、天王炸（具体枚举在引擎常量表冻结）  
- 级牌 / 逢人配（红心级牌）  
- 头游/末游与升级、是否继续打本级  

**首期可不做**（登记差异即可）：网络级段位、贡还贡复杂变体之外的地方规则、录像分享。

**引擎常量表（已冻结，`internal/guandan/engine/combo.go`）**

| 类型 | 常量 | 张数 | 说明 |
|---|---|---|---|
| 单张 | `SINGLE` | 1 | 大小：2<…<A<级牌<小王<大王 |
| 对子 | `PAIR` | 2 | 含王对（同色王） |
| 三同张 | `TRIPLE` | 3 | |
| 三带二 | `FULL_HOUSE` | 5 | 三张 + 一对；比三张点数 |
| 顺子 | `STRAIGHT` | 5 | A 可作 1 或 14；不循环（K-A-2 非法）；级牌按自然点数 |
| 连对 | `TUBE` | 6 | 三连对 |
| 钢板 | `PLATE` | 6 | 两连三张 |
| 炸弹 | `BOMB` | 4–10 | 同点数 |
| 同花顺 | `STRAIGHT_FLUSH` | 5 | 炸弹序：4炸<5炸<同花顺<6炸<…<10炸 |
| 天王炸 | `JOKER_BOMB` | 4 | 四王，最大 |

- 逢人配：红心级牌可替任意非王牌；同一组牌多种解读时，领出取最强，跟牌取「能压过的同类型最弱解读」，避免误炸  
- 升级：头游 + 对家二游 = 升 3；三游 = 升 2；末游 = 升 1；下一副打赢方的级  
- 过 A：本队级为 A 且本副打 A 时，头游且对家非末游 → 整场胜（**未做**「打 A 三次不过降级」）  
- 进贡（首期由服务端自动完成，不开放选择）：末游向头游贡最大非逢人配牌；双下时两名输家各贡、较大者给头游；头游还贡**最小的点数 ≤10 的牌**；进贡方合计持两张大王 = 抗贡，头游先出；否则贡大牌者先出

### 4.3 与旧 engine 关系

`cards/engine.go` **禁止**再扩功能；新逻辑只进 `guandan/`。

---

## 5. API 草案（路径落在 `/api/ugb/`）

> 最终字段以 handler + migration 为准；此处约束资源形状。鉴权：全部 `RequireAuth`。

### 5.1 matchmaking

| Method | Path | 说明 |
|---|---|---|
| POST | `matchmaking/queue` | body: `{gameType:"GUANDAN"\|"FIGHT", mode:"SOLO"\|"PARTY", partyId?}`；返回 Status |
| DELETE | `matchmaking/queue` | 取消排队（组队票整队取消）；返回 Status |
| GET | `matchmaking/ticket` | **唯一恢复入口**：`{status, gameId?, roomId?, partyId?, queuedSeconds, timeoutSeconds}`；兼作排队心跳 |
| POST | `matchmaking/party` | body `{gameType}`；创建两人队（自动退出旧 OPEN 队） |
| GET | `matchmaking/party/{id}` | 队伍快照（成员/准备）——原草案缺失，已补 |
| POST | `matchmaking/party/{id}/invite` | body `{peerUserId, conversationId?}`；队长邀请；返回 `inviteText` |
| POST | `matchmaking/party/{id}/ready` | body `{ready}`；被邀请人即加入 |
| POST | `matchmaking/party/{id}/leave` | 离队（队长=解散）——原草案缺失，已补 |
| POST | `matchmaking/rooms` | body `{gameType}`；建私人房，返回 6 位 `code` + `inviteText` |
| GET | `matchmaking/rooms/{ref}` | 房间快照（ref=房间 id）——已补 |
| POST | `matchmaking/rooms/{ref}/join` | ref=**6 位房号** |
| POST | `matchmaking/rooms/{ref}/ready` | ref=房间 id；body `{ready}`；四人全 Ready **自动开局** |
| POST | `matchmaking/rooms/{ref}/start` | 房主手动触发（仍要求四人 Ready） |
| POST | `matchmaking/rooms/{ref}/leave` | 离座（房主离开=关房）——已补 |

> gin 同一段通配必须同名：原草案 `rooms/{code}/join` 与 `rooms/{id}/ready` 会冲突，统一为 `:ref`，语义见上表。

常见错误码：`ALREADY_IN_GAME`(409) · `ALREADY_QUEUED`(409) · `ALREADY_IN_ROOM`(409) · `PARTY_NOT_FULL` / `PARTY_NOT_READY` / `PARTY_STATE` / `PARTY_FULL`(409) · `PARTY_FORBIDDEN`(403) · `ROOM_FULL` / `ROOM_NOT_READY`(409) · `ROOM_FORBIDDEN`(403) · `ROOM_NOT_FOUND` / `PARTY_NOT_FOUND`(404) · `GAME_TYPE_UNSUPPORTED`(400)

### 5.2 guandan

| Method | Path | 说明 |
|---|---|---|
| GET | `guandan/{id}` | 视角快照（手牌仅自己；他人 `handCount`）；同时懒推进超时。`?wait=<updatedAt>` 为长轮询：版本未变时挂起至有变化或 15s |
| POST | `guandan/{id}/ready` | 匹配局 READY 阶段确认 |
| POST | `guandan/{id}/play` | body `{cardIds:[...]}`（1–10 张）；支持 `X-Game-Revision` |
| POST | `guandan/{id}/pass` | 领出者不可过；支持 `X-Game-Revision` |
| POST | `guandan/{id}/resign` | 认输 = 整队判负，整场 FINISHED |
| POST | `guandan/{id}/hosting` | body `{on:true\|false}`：一键托管 / 取消托管（取消时清零超时计数） |

快照字段：`status round level levelLabel teamLevels[2] mySeat myTeam turnSeat myTurn canPass myHosted myTimeouts deadlineAt seats[] myHand[] lastPlay trick[4] tributes[] lastHand winnerTeam resignedSeat updatedAt`；`seats[]` 含 `hosted`（托管中）/ `bot`（练习机器人），客户端据此在头像角标显示 bot；牌 `{id,suit:S|H|C|D|J,rank:2..14|16|17,deck}`。规则错误：`NOT_YOUR_TURN`/`GAME_NOT_PLAYING`(409)、`INVALID_MOVE`(400)。

旧 `api/ugb/cards/*`：保留至多一个版本周期。`invite` / `accept` / `rematch` 返回 **410 `GAME_MIGRATED`**；`GET` / `play` / `pass` / `resign` 仍可把在途旧局打完（只读兼容）。下个版本周期整组下线。

---

## 6. 数据模型（新表 · 仅 `ugb_`）

已落 **migration 96**（`000096_guandan_matchmaking.up.sql`）：

- `ugb_match_queue_lock`：game_type（PK，预置 GUANDAN/FIGHT）——配对串行化锁行（原草案缺）  
- `ugb_match_ticket`：user_id, game_type, mode, party_id, status, **game_id, last_seen_at**, created_at  
- `ugb_match_party`：id, game_type, leader_id, status, **game_id**  
- `ugb_match_party_member`：party_id, user_id, **status(INVITED/JOINED/LEFT)**, ready  
- `ugb_match_room`：code, game_type, host_id, status, **game_id**  
- `ugb_match_room_seat`：room_id, seat, user_id, ready  
- `ugb_guandan_game`：id, match_ref(`solo`/`party`/`room:<id>`), level_rank, status, **winner_team**, state_json, version, updated_at  
- `ugb_guandan_player`：game_id, user_id, seat, team, hand_count, **active**（手牌只在 state_json，按视角裁剪下发）

表结构变更必须走迁移（新表优先 `ugb_*`）。

---

## 7. Android 改造

| 现路径 | 动作 |
|---|---|
| `feature/game/cards/*` | **已做**：`CardsActivity` 仅重定向大厅（带迁移提示）；旧牌面视图删除 |
| `feature/game/guandan/` | **已做**：`GuandanLobbyActivity`（三模式 + 房号加入）· `GuandanTableActivity`（四座：下=我/上=队友/右=下家/左=上家，多选出牌、不出、倒计时、进贡/结算展示）；操作区居中「不出 / 提示 / 出牌」；**本地提示** `GuandanHint`（与 `engine/combo.go` 同口径，跟牌小牌优先、不拆炸、炸弹最后）；发牌动画播完再按点数分组压紧，27 张横屏一屏放下；一键托管 / 托管条取消，头像 bot 角标；手牌按住横滑批量选/取消；选牌实时校验（牌型名 / 压不过 / 不是牌型，非法出牌按钮置灰）；理牌「点数 / 牌型」切换（牌型：天王炸 → 同花顺 → 炸弹 → 其余）；倒计时每 0.5s 本地刷新，轮到我剩 ≤5s 震动一次；长轮询 `?wait=`（旧服务端自动退回 1.5s 轮询） |
| `feature/game/dual/MiniGameInvite` | **已做**：`GUANDAN`（`ugb_guandan:<6位房号>`）· `GUANDAN_PARTY`（`ugb_guandanparty:<partyId>`）；`CARDS` 废弃，点开进大厅 |
| 入口 | **已做**：私聊「一起玩 → 掼蛋」打开大厅；邀请/房号文本以 Activity 结果回传私聊页代发（IM 发送依赖会话上下文），非私聊入口复制到剪贴板 |
| 网络 | **已做**：`ApiService` 增 matchmaking + guandan；旧 cards 接口方法已删（模型保留给 androidTest） |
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
- 压测：4×N 虚拟用户进 SOLO 队列（可扩 `scripts/stress`）——**未做**  
- 已有：`go test ./internal/guandan/...`（引擎金样例 + 自对局终止）；`UGB_AUTH_TEST_MYSQL_DSN=… go test ./internal/matchmaking/`（SOLO 并发 / 组队对家 / 私人房开局出牌认输）  
- NEVER：mock 冒充匹配成功；客户端自判胜负；改非 `ugb_` 表  

---

## 10. 源码锚点（只读对照）

| 用途 | 路径 |
|---|---|
| 新掼蛋 | `ugb-server/internal/guandan/`（`engine/` 纯规则）· `ugb-android/.../feature/game/guandan/` |
| 匹配 | `ugb-server/internal/matchmaking/` |
| 新表 | `migrations/000096_guandan_matchmaking.up.sql` |
| 旧掼蛋（冻结勿扩） | `ugb-server/internal/cards/` · `ugb-android/.../feature/game/cards/CardsActivity.kt`（重定向） |
| 邀请 | `ugb-android/.../feature/game/dual/MiniGameInvite.kt` |
| 锁/错误 | `ugb-server/internal/minigame/` |
| 标枪 | `ugb-server/internal/fight/` · `feature/game/fight/` |
| 表 | `migrations/000072_create_ugb_dual_games.up.sql`（`ugb_cards_game`） |
| 路由登记 | `docs/13a-route-authorization.md`（新路由必须补） |
| 玩法总表 | `docs/specs/games.md` |

---

## 11. 实现状态（2026-11-03）

| 轨 | 状态 | 证据 / 余项 |
|---|---|---|
| A 匹配后端 | 代码 DONE | MySQL 集成测 3 例通过（本地 MariaDB 10.11）；**生产未部署** |
| B 掼蛋引擎 | 代码 DONE | 引擎单测 10 例（牌型金样例、炸弹序、级牌、接风、升级、过 A、超时托管、自对局终止） |
| C Android 大厅+牌桌 | 代码 DONE | 未在本会话编译出包（缺 Android SDK）；**真机截图闭环待做** |
| D 标枪 | 未接队列 | `FIGHT` 返回 `GAME_TYPE_UNSUPPORTED` |
| 压测 | 未做 | §9 |

已知取舍（改动前先改本节）：还贡自动选最小牌、不支持玩家自选；过 A 无「三次不过」降级；无观战/录像；昵称取 `User.nickname`，无头像。
