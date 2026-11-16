# 后端全局搜索索引（人 / 轻量编辑器 / AI）
> 用法：在整个仓库或 `ugb-server/` 下 **全文搜索** 下表左侧关键词，或源码里的 `LOC:` / `搜:` / `ERR:` / `API:` 前缀。
> 配合：`JAVA-ONBOARDING.md`；每个 `.go` 文件在首个声明上方都有同结构锚点。

## 1. 现象 → 建议搜索词

| 你脑子里想的 | 请搜索（任一） | 优先打开 |
|---|---|---|
| 登录失败 / 401 / 未授权 | `AUTH_UNAUTHORIZED 登录 session JWT /api/auth` | `internal/auth` |
| 被踢下线 / 其它设备 | `RevokeOthers 踢下线 session` | `internal/auth` |
| 支付已扣款未到账 | `MarkPaid 支付回调 notify 到账 /api/ugb/pay/wechat/notify` | `internal/pay/service.go` |
| 充值下单失败 | `CreateWechatAppOrder requestId 幂等 /api/ugb/pay` | `internal/pay` |
| 钻石余额不对 | `钱包 Credit Debit ledger wallet` | `internal/wallet` |
| 会员权益不通 | `MemberActive ActiveTier 紫钻 /api/ugb/vip` | `internal/vip` |
| 图片/视频看不了 | `GatedImageKind 审核 Media 403 /api/ugb/media` | `internal/upload` |
| COS 审核回调 | `ParseReviewImageCallback CI 图片审核` | `internal/cos` |
| 匹配不上 / 排队 | `Enqueue ensureNotInGame /api/ugb/matchmaking` | `internal/matchmaking` |
| 私房码进不去 | `CreateRoom 房间码 JoinRoom` | `internal/matchmaking/room.go` |
| 掼蛋出牌报错 | `BotAct EnumeratePlays /api/ugb/guandan` | `internal/guandan` |
| 对局冲突 / 版本冲突 | `GAME_VERSION_CONFLICT revision WithGameLock` | `internal/minigame/lock.go` |
| 语聊房上麦失败 | `seat 语聊房 /api/party` | `internal/party` |
| 动态评论 | `TrendComment 删评 /api/ugb/trends` | `internal/trend` |
| 管理台没权限 | `ADMIN_FORBIDDEN CurrentAdmin HasPerm /api/ugb/admin` | `internal/admin` |
| 触发限流 429 | `RATE_LIMITED 限流 abuse Apply` | `internal/abuse` |
| 启动直接退出 | `schema_guard 迁移 表结构 Run` | `internal/schema_guard` |
| 响应格式 / requestId | `response.Error Data meta requestId` | `internal/server/response` |
| JSON 参数报错 | `DecodeJSON 未知字段 重复键 VALIDATION_FAILED` | `internal/server/request` |
| IM 收不到 | `IM callback /api/integrations/im` | `internal/im` |
| 缘分次数用尽 | `FateDaily day_key unlimited_unlocked` | `internal/fate` |
| 商城订单 | `MallOrder 发货 退款 /api/ugb/mall` | `internal/mall` |

## 2. error.code → 文件

| ERR 码 | 出现文件（搜 `ERR: CODE` 或码本身） |
|---|---|
| `ADMIN_DISABLED` | `ugb-server/internal/admin/handlers.go` |
| `ADMIN_FORBIDDEN` | `ugb-server/internal/admin/auth.go` |
| `ADMIN_LOGIN_FAILED` | `ugb-server/internal/admin/handlers.go` |
| `ADMIN_UNAUTHORIZED` | `ugb-server/internal/admin/auth.go` |
| `AI_UNAVAILABLE` | `ugb-server/internal/cs/ai_stream.go` |
| `AUTH_SESSION_INVALID` | `ugb-server/internal/im/handler.go` |
| `AUTH_UNAUTHORIZED` | `ugb-server/internal/cards/handler.go`, `ugb-server/internal/chat/handler.go`, `ugb-server/internal/drawguess/handler.go`, `ugb-server/internal/fate/fate.go`, `ugb-server/internal/gift/handler.go`, `ugb-server/internal/gomoku/handler.go` 等25处 |
| `BALLS_MOVING` | `ugb-server/internal/pool/service.go` |
| `CONFLICT` | `ugb-server/internal/admin/handlers.go` |
| `CONVERSATION_NOT_FOUND` | `ugb-server/internal/minigame/peer.go` |
| `DEGRADED` | `ugb-server/internal/server/degrade.go` |
| `FORBIDDEN` | `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/drawguess/service.go`, `ugb-server/internal/mine/mine.go` |
| `FROZEN_FLOOR` | `ugb-server/internal/admin/handlers_finance.go` |
| `GAME_ABANDONED` | `ugb-server/internal/minigame/lifecycle.go` |
| `GAME_ACTIVE` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/drawguess/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/pool/service.go` |
| `GAME_BUSY` | `ugb-server/internal/minigame/lock.go` |
| `GAME_ENDED` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/minigame/lifecycle.go` |
| `GAME_EXPIRED` | `ugb-server/internal/minigame/lifecycle.go` |
| `GAME_MIGRATED` | `ugb-server/internal/cards/handler.go` |
| `GAME_NOT_FOUND` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/drawguess/service.go`, `ugb-server/internal/guandan/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/minigame/lock.go` 等7处 |
| `GAME_NOT_READY` | `ugb-server/internal/drawguess/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/pool/service.go` |
| `GAME_REMOVED` | `ugb-server/internal/fight/handler.go` |
| `GAME_SUPERSEDED` | `ugb-server/internal/minigame/lifecycle.go` |
| `GAME_VERSION_CONFLICT` | `ugb-server/internal/guandan/service.go`, `ugb-server/internal/minigame/lock.go` |
| `GIFT_ROOM_MEMBER_REQUIRED` | `ugb-server/internal/gift/handler.go` |
| `IDEMPOTENCY_CONFLICT` | `ugb-server/internal/admin/handlers.go` |
| `IDEMPOTENCY_REQUIRED` | `ugb-server/internal/admin/handlers.go` |
| `IM_ACCOUNTS_UNAVAILABLE` | `ugb-server/internal/im/handler.go` |
| `IM_ENVELOPE_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_GROUP_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_IMPORT_FAILED` | `ugb-server/internal/im/handler.go` |
| `IM_PEER_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_VENDOR_CONFIG_MISSING` | `ugb-server/internal/im/handler.go` |
| `INSUFFICIENT` | `ugb-server/internal/admin/handlers.go` |
| `INTERNAL_ERROR` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_content.go`, `ugb-server/internal/admin/handlers_cs.go`, `ugb-server/internal/admin/handlers_finance.go`, `ugb-server/internal/admin/handlers_im.go`, `ugb-server/internal/admin/handlers_ims.go` 等42处 |
| `INVALID_CODE` | `ugb-server/internal/admin/handlers_mfa.go` |
| `INVALID_CONFIRM` | `ugb-server/internal/drawguess/service.go` |
| `INVALID_FROZEN` | `ugb-server/internal/admin/handlers_finance.go` |
| `INVALID_GUESS` | `ugb-server/internal/drawguess/service.go` |
| `INVALID_ID` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_games.go`, `ugb-server/internal/admin/handlers_mall.go`, `ugb-server/internal/admin/handlers_p2.go`, `ugb-server/internal/admin/handlers_users.go` |
| `INVALID_IDEMPOTENCY_KEY` | `ugb-server/internal/admin/handlers.go` |
| `INVALID_JUDGE` | `ugb-server/internal/drawguess/service.go` |
| `INVALID_KEY` | `ugb-server/internal/admin/handlers.go` |
| `INVALID_KIND` | `ugb-server/internal/admin/handlers_games.go` |
| `INVALID_MOVE` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/pool/service.go` |
| `INVALID_POOL` | `ugb-server/internal/admin/handlers.go` |
| `INVALID_REQUEST` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_content.go`, `ugb-server/internal/admin/handlers_cs.go`, `ugb-server/internal/admin/handlers_finance.go`, `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/admin/handlers_mall.go` 等16处 |
| `INVALID_STATE` | `ugb-server/internal/admin/handlers_finance.go` |
| `INVALID_STATUS` | `ugb-server/internal/admin/handlers.go` |
| `MEDIA_STREAM_UNAVAILABLE` | `ugb-server/internal/upload/upload.go` |
| `MEDIA_TOO_LARGE` | `ugb-server/internal/upload/upload.go` |
| `MEDIA_TYPE_UNSUPPORTED` | `ugb-server/internal/upload/upload.go` |
| `METHOD_NOT_ALLOWED` | `ugb-server/internal/server/server.go` |
| `MFA_NOT_SETUP` | `ugb-server/internal/admin/handlers_mfa.go` |
| `NOT_CONFIGURED` | `ugb-server/internal/admin/handlers_ims.go` |
| `NOT_FOUND` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_content.go`, `ugb-server/internal/admin/handlers_games.go`, `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/admin/handlers_ops.go`, `ugb-server/internal/admin/handlers_p2.go` 等14处 |
| `NOT_ROLLING` | `ugb-server/internal/pool/service.go` |
| `NOT_SHOOTER` | `ugb-server/internal/pool/service.go` |
| `NOT_YOUR_TURN` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/pool/service.go` |
| `PARTY_ROOM_NOT_FOUND` | `ugb-server/internal/gift/handler.go` |
| `PARTY_ROOM_NOT_OPEN` | `ugb-server/internal/gift/handler.go` |
| `PAY_CHANNEL_UNAVAILABLE` | `ugb-server/internal/mall/hub.go` |
| `PAY_UNAVAILABLE` | `ugb-server/internal/pay/status.go` |
| `PRESENCE_UNAVAILABLE` | `ugb-server/internal/presence/handler.go` |
| `RATE_LIMITED` | `ugb-server/internal/abuse/limits.go`, `ugb-server/internal/risk/handler.go`, `ugb-server/internal/server/redis_rate_limit.go`, `ugb-server/internal/server/security.go` |
| `RESOURCE_NOT_FOUND` | `ugb-server/internal/server/server.go` |
| `RISK_UNAVAILABLE` | `ugb-server/internal/risk/handler.go` |
| `SERVICE_UNAVAILABLE` | `ugb-server/internal/server/ready.go` |
| `UNAUTHORIZED` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/cs/ai_stream.go`, `ugb-server/internal/cs/cs.go`, `ugb-server/internal/relation/relation.go`, `ugb-server/internal/vip/vip.go` |
| `USER_NOT_FOUND` | `ugb-server/internal/minigame/peer.go` |
| `VALIDATION_ERROR` | `ugb-server/internal/mine/mine.go`, `ugb-server/internal/risk/handler.go` |
| `VALIDATION_FAILED` | `ugb-server/internal/cards/handler.go`, `ugb-server/internal/cards/service.go`, `ugb-server/internal/chat/handler.go`, `ugb-server/internal/cs/ai_stream.go`, `ugb-server/internal/cs/cs.go`, `ugb-server/internal/drawguess/handler.go` 等34处 |
| `WALLET_INVARIANT` | `ugb-server/internal/admin/handlers.go` |
| `WELFARE_POOL_EXHAUSTED` | `ugb-server/internal/admin/handlers.go` |
| `WRONG_PHASE` | `ugb-server/internal/drawguess/service.go` |

## 3. API 路径 → 文件

| API | 文件 |
|---|---|
| `/api/auth` | `ugb-server/internal/auth/handler.go`, `ugb-server/internal/server/server.go` |
| `/api/blocks` | `ugb-server/internal/user/handler.go` |
| `/api/conversations` | `ugb-server/internal/chat/handler.go`, `ugb-server/internal/im/outbound_http.go` |
| `/api/conversations/` | `ugb-server/internal/abuse/limits.go` |
| `/api/integrations/im` | `ugb-server/internal/im/handler.go` |
| `/api/integrations/im/callback` | `ugb-server/internal/im/callback.go` |
| `/api/party` | `ugb-server/internal/party/handler.go` |
| `/api/party/media/room-cover-catalog` | `ugb-server/internal/party/handler.go` |
| `/api/party/media/room-covers/` | `ugb-server/internal/party/createroom.go` |
| `/api/party/media/room-covers/:filename` | `ugb-server/internal/party/handler.go` |
| `/api/party/rooms/` | `ugb-server/internal/abuse/limits.go` |
| `/api/ugb` | `ugb-server/internal/gift/handler.go`, `ugb-server/internal/notice/handler.go` |
| `/api/ugb/admin` | `ugb-server/internal/admin/register.go` |
| `/api/ugb/cards` | `ugb-server/internal/cards/handler.go` |
| `/api/ugb/cs` | `ugb-server/internal/cs/cs.go`, `ugb-server/internal/server/server.go` |
| `/api/ugb/cs/ai/stream` | `ugb-server/internal/server/server.go` |
| `/api/ugb/drawguess` | `ugb-server/internal/drawguess/handler.go` |
| `/api/ugb/fate` | `ugb-server/internal/fate/fate.go` |
| `/api/ugb/fight` | `ugb-server/internal/fight/handler.go` |
| `/api/ugb/geo/cities` | `ugb-server/internal/user/handler.go` |
| `/api/ugb/gift/send` | `ugb-server/internal/abuse/limits.go` |
| `/api/ugb/gomoku` | `ugb-server/internal/gomoku/handler.go` |
| `/api/ugb/guandan` | `ugb-server/internal/guandan/handler.go` |
| `/api/ugb/home` | `ugb-server/internal/home/home.go` |
| `/api/ugb/home/room-visit` | `ugb-server/internal/server/degrade.go` |
| `/api/ugb/integrations/cos/image-audit/callback/:secret` | `ugb-server/internal/admin/register.go` |
| `/api/ugb/littlego` | `ugb-server/internal/littlego/handler.go` |
| `/api/ugb/mall` | `ugb-server/internal/mall/mall.go` |
| `/api/ugb/mall/admin` | `ugb-server/internal/mall/mall.go` |
| `/api/ugb/matchmaking` | `ugb-server/internal/matchmaking/handler.go` |
| `/api/ugb/media` | `ugb-server/internal/abuse/limits.go`, `ugb-server/internal/server/server.go`, `ugb-server/internal/upload/upload.go` |
| `/api/ugb/media/file/` | `ugb-server/internal/chat/flash.go`, `ugb-server/internal/mall/admin.go`, `ugb-server/internal/mall/hub.go`, `ugb-server/internal/trend/comment_media.go` |
| `/api/ugb/media/file/*filepath` | `ugb-server/internal/upload/upload.go` |
| `/api/ugb/mine` | `ugb-server/internal/mine/mine.go` |
| `/api/ugb/mine/password` | `ugb-server/internal/auth/handler.go` |
| `/api/ugb/mines` | `ugb-server/internal/mines/handler.go` |
| `/api/ugb/office` | `ugb-server/internal/office/handler.go` |
| `/api/ugb/office/download-click` | `ugb-server/internal/server/server.go` |
| `/api/ugb/pay` | `ugb-server/internal/pay/handler.go` |
| `/api/ugb/pay/wechat/notify` | `ugb-server/internal/pay/handler.go` |
| `/api/ugb/pool` | `ugb-server/internal/pool/handler.go` |
| `/api/ugb/presence` | `ugb-server/internal/presence/handler.go` |
| `/api/ugb/relations` | `ugb-server/internal/relation/relation.go` |
| `/api/ugb/security/risk` | `ugb-server/internal/risk/handler.go` |
| `/api/ugb/social` | `ugb-server/internal/social/social.go`, `ugb-server/internal/user/handler.go` |
| `/api/ugb/social/fans/read` | `ugb-server/internal/server/degrade.go` |
| `/api/ugb/social/visitors/read` | `ugb-server/internal/server/degrade.go` |
| `/api/ugb/stickers` | `ugb-server/internal/sticker/handler.go` |
| `/api/ugb/trends` | `ugb-server/internal/trend/handler.go` |
| `/api/ugb/user-notices/read-all` | `ugb-server/internal/server/degrade.go` |
| `/api/ugb/users` | `ugb-server/internal/mine/mine.go`, `ugb-server/internal/user/handler.go` |
| `/api/ugb/vip` | `ugb-server/internal/vip/vip.go` |
| `/api/users` | `ugb-server/internal/user/handler.go` |
| `/api/users/media/platform-avatars/` | `ugb-server/internal/chat/service.go`, `ugb-server/internal/fate/fate.go`, `ugb-server/internal/guandan/avatar.go`, `ugb-server/internal/notice/inbox.go` |
| `/api/users/media/platform-avatars/:filename` | `ugb-server/internal/user/handler.go` |

## 4. 给 AI Agent 的固定提问模板

```
请在 ugb-server 内搜索锚点：
1) LOC: ugb-server/internal/<包>/<文件>.go
2) 或 ERR: <error.code>
3) 或 API: <路径>
4) 或 搜: <中文现象词>
定位到文件后，从 Register / Service 方法继续向下读。
```

## 5. 文件 LOC 一览（全文搜 `LOC: ugb-server/`）

- `ugb-server/cmd/familypurge/main.go`
- `ugb-server/cmd/imcleanup/diagnose.go`
- `ugb-server/cmd/imcleanup/main.go`
- `ugb-server/cmd/imcleanup/sweep.go`
- `ugb-server/cmd/migrate/main.go`
- `ugb-server/cmd/migrate/validation.go`
- `ugb-server/cmd/server/main.go`
- `ugb-server/internal/abuse/cooldown.go`
- `ugb-server/internal/abuse/limits.go`
- `ugb-server/internal/admin/audit.go`
- `ugb-server/internal/admin/auth.go`
- `ugb-server/internal/admin/deps.go`
- `ugb-server/internal/admin/doc.go`
- `ugb-server/internal/admin/handlers.go`
- `ugb-server/internal/admin/handlers_content.go`
- `ugb-server/internal/admin/handlers_cs.go`
- `ugb-server/internal/admin/handlers_finance.go`
- `ugb-server/internal/admin/handlers_games.go`
- `ugb-server/internal/admin/handlers_im.go`
- `ugb-server/internal/admin/handlers_ims.go`
- `ugb-server/internal/admin/handlers_mall.go`
- `ugb-server/internal/admin/handlers_mfa.go`
- `ugb-server/internal/admin/handlers_ops.go`
- `ugb-server/internal/admin/handlers_p2.go`
- `ugb-server/internal/admin/handlers_party.go`
- `ugb-server/internal/admin/handlers_social.go`
- `ugb-server/internal/admin/handlers_system.go`
- `ugb-server/internal/admin/handlers_users.go`
- `ugb-server/internal/admin/handlers_vip.go`
- `ugb-server/internal/admin/handlers_virtual.go`
- `ugb-server/internal/admin/ims.go`
- `ugb-server/internal/admin/mfa.go`
- `ugb-server/internal/admin/models.go`
- `ugb-server/internal/admin/register.go`
- `ugb-server/internal/admin/service.go`
- `ugb-server/internal/admin/wallet_ops.go`
- `ugb-server/internal/auth/backoff.go`
- `ugb-server/internal/auth/doc.go`
- `ugb-server/internal/auth/handler.go`
- `ugb-server/internal/auth/password.go`
- `ugb-server/internal/auth/refresh.go`
- `ugb-server/internal/auth/service.go`
- `ugb-server/internal/auth/sessions.go`
- `ugb-server/internal/auth/sms.go`
- `ugb-server/internal/auth/types.go`
- `ugb-server/internal/cards/engine.go`
- `ugb-server/internal/cards/handler.go`
- `ugb-server/internal/cards/service.go`
- `ugb-server/internal/chat/delivered.go`
- `ugb-server/internal/chat/direct.go`
- `ugb-server/internal/chat/doc.go`
- `ugb-server/internal/chat/edit.go`
- `ugb-server/internal/chat/flash.go`
- `ugb-server/internal/chat/handler.go`
- `ugb-server/internal/chat/outbound.go`
- `ugb-server/internal/chat/reaction.go`
- `ugb-server/internal/chat/service.go`
- `ugb-server/internal/config/config.go`
- `ugb-server/internal/cos/callback.go`
- `ugb-server/internal/cos/client.go`
- `ugb-server/internal/cos/rand.go`
- `ugb-server/internal/cos/reason.go`
- `ugb-server/internal/cs/ai_stream.go`
- `ugb-server/internal/cs/content.go`
- `ugb-server/internal/cs/cs.go`
- `ugb-server/internal/drawguess/engine.go`
- `ugb-server/internal/drawguess/handler.go`
- `ugb-server/internal/drawguess/service.go`
- `ugb-server/internal/fate/fate.go`
- `ugb-server/internal/fate/planet.go`
- `ugb-server/internal/fight/handler.go`
- `ugb-server/internal/geo/geo.go`
- `ugb-server/internal/gift/doc.go`
- `ugb-server/internal/gift/handler.go`
- `ugb-server/internal/gift/service.go`
- `ugb-server/internal/gomoku/engine.go`
- `ugb-server/internal/gomoku/handler.go`
- `ugb-server/internal/gomoku/service.go`
- `ugb-server/internal/guandan/avatar.go`
- `ugb-server/internal/guandan/engine/bot.go`
- `ugb-server/internal/guandan/engine/cards.go`
- `ugb-server/internal/guandan/engine/combo.go`
- `ugb-server/internal/guandan/engine/game.go`
- `ugb-server/internal/guandan/engine/hosting.go`
- `ugb-server/internal/guandan/handler.go`
- `ugb-server/internal/guandan/live.go`
- `ugb-server/internal/guandan/practice.go`
- `ugb-server/internal/guandan/service.go`
- `ugb-server/internal/guandan/view.go`
- `ugb-server/internal/home/home.go`
- `ugb-server/internal/im/accounts.go`
- `ugb-server/internal/im/admin_rest.go`
- `ugb-server/internal/im/auto_reply.go`
- `ugb-server/internal/im/callback.go`
- `ugb-server/internal/im/envelope.go`
- `ugb-server/internal/im/handler.go`
- `ugb-server/internal/im/im.go`
- `ugb-server/internal/im/outbound_http.go`
- `ugb-server/internal/level/doc.go`
- `ugb-server/internal/littlego/engine.go`
- `ugb-server/internal/littlego/handler.go`
- `ugb-server/internal/littlego/service.go`
- `ugb-server/internal/mall/address.go`
- `ugb-server/internal/mall/admin.go`
- `ugb-server/internal/mall/apply.go`
- `ugb-server/internal/mall/hub.go`
- `ugb-server/internal/mall/mall.go`
- `ugb-server/internal/mall/merchant_admin.go`
- `ugb-server/internal/mall/money.go`
- `ugb-server/internal/mall/order.go`
- `ugb-server/internal/mall/shelf.go`
- `ugb-server/internal/matchmaking/handler.go`
- `ugb-server/internal/matchmaking/party.go`
- `ugb-server/internal/matchmaking/room.go`
- `ugb-server/internal/matchmaking/service.go`
- `ugb-server/internal/mine/mine.go`
- `ugb-server/internal/mines/engine.go`
- `ugb-server/internal/mines/handler.go`
- `ugb-server/internal/mines/service.go`
- `ugb-server/internal/minigame/errors.go`
- `ugb-server/internal/minigame/invite.go`
- `ugb-server/internal/minigame/lifecycle.go`
- `ugb-server/internal/minigame/lifecycle_bind.go`
- `ugb-server/internal/minigame/lock.go`
- `ugb-server/internal/minigame/peer.go`
- `ugb-server/internal/notice/doc.go`
- `ugb-server/internal/notice/handler.go`
- `ugb-server/internal/notice/inbox.go`
- `ugb-server/internal/notice/publisher.go`
- `ugb-server/internal/notice/service.go`
- `ugb-server/internal/office/handler.go`
- `ugb-server/internal/office/service.go`
- `ugb-server/internal/party/barrage.go`
- `ugb-server/internal/party/createroom.go`
- `ugb-server/internal/party/events.go`
- `ugb-server/internal/party/handler.go`
- `ugb-server/internal/party/membership.go`
- `ugb-server/internal/party/membership_export.go`
- `ugb-server/internal/party/seats.go`
- `ugb-server/internal/party/service.go`
- `ugb-server/internal/party/settings.go`
- `ugb-server/internal/party/types.go`
- `ugb-server/internal/party/visibility.go`
- `ugb-server/internal/pay/handler.go`
- `ugb-server/internal/pay/service.go`
- `ugb-server/internal/pay/status.go`
- `ugb-server/internal/pool/handler.go`
- `ugb-server/internal/pool/service.go`
- `ugb-server/internal/pool/state.go`
- `ugb-server/internal/post/doc.go`
- `ugb-server/internal/presence/handler.go`
- `ugb-server/internal/presence/presence.go`
- `ugb-server/internal/relation/relation.go`
- `ugb-server/internal/risk/doc.go`
- `ugb-server/internal/risk/handler.go`
- `ugb-server/internal/schema_guard/guard.go`
- `ugb-server/internal/securejson/bind.go`
- `ugb-server/internal/securityops/gate.go`
- `ugb-server/internal/securityops/operation.go`
- `ugb-server/internal/sensitive/filter.go`
- `ugb-server/internal/server/degrade.go`
- `ugb-server/internal/server/metrics.go`
- `ugb-server/internal/server/ready.go`
- `ugb-server/internal/server/redis_rate_limit.go`
- `ugb-server/internal/server/request/json.go`
- `ugb-server/internal/server/response/response.go`
- `ugb-server/internal/server/security.go`
- `ugb-server/internal/server/server.go`
- `ugb-server/internal/social/social.go`
- `ugb-server/internal/sticker/handler.go`
- `ugb-server/internal/sticker/service.go`
- `ugb-server/internal/store/mysql/legacy/conversation.go`
- `ugb-server/internal/store/mysql/legacy/doc.go`
- `ugb-server/internal/store/mysql/legacy/party.go`
- `ugb-server/internal/store/mysql/legacy/platform_avatar.go`
- `ugb-server/internal/store/mysql/legacy/recharge.go`
- `ugb-server/internal/store/mysql/legacy/social.go`
- `ugb-server/internal/store/mysql/legacy/user.go`
- `ugb-server/internal/store/mysql/store.go`
- `ugb-server/internal/store/mysql/ugb/cards.go`
- `ugb-server/internal/store/mysql/ugb/chat_sticker.go`
- `ugb-server/internal/store/mysql/ugb/cs_message.go`
- `ugb-server/internal/store/mysql/ugb/doc.go`
- `ugb-server/internal/store/mysql/ugb/drawguess.go`
- `ugb-server/internal/store/mysql/ugb/fate.go`
- `ugb-server/internal/store/mysql/ugb/fight.go`
- `ugb-server/internal/store/mysql/ugb/gift.go`
- `ugb-server/internal/store/mysql/ugb/gomoku.go`
- `ugb-server/internal/store/mysql/ugb/guandan.go`
- `ugb-server/internal/store/mysql/ugb/home.go`
- `ugb-server/internal/store/mysql/ugb/intimate_relation.go`
- `ugb-server/internal/store/mysql/ugb/item.go`
- `ugb-server/internal/store/mysql/ugb/littlego.go`
- `ugb-server/internal/store/mysql/ugb/mall.go`
- `ugb-server/internal/store/mysql/ugb/mall_shop.go`
- `ugb-server/internal/store/mysql/ugb/match.go`
- `ugb-server/internal/store/mysql/ugb/media.go`
- `ugb-server/internal/store/mysql/ugb/mines.go`
- `ugb-server/internal/store/mysql/ugb/notice.go`
- `ugb-server/internal/store/mysql/ugb/password.go`
- `ugb-server/internal/store/mysql/ugb/pool.go`
- `ugb-server/internal/store/mysql/ugb/recharge.go`
- `ugb-server/internal/store/mysql/ugb/room_visit.go`
- `ugb-server/internal/store/mysql/ugb/security.go`
- `ugb-server/internal/store/mysql/ugb/social_badge.go`
- `ugb-server/internal/store/mysql/ugb/topic.go`
- `ugb-server/internal/store/mysql/ugb/trend.go`
- `ugb-server/internal/store/mysql/ugb/user_avatar.go`
- `ugb-server/internal/store/mysql/ugb/user_ext.go`
- `ugb-server/internal/store/mysql/ugb/user_notice.go`
- `ugb-server/internal/store/mysql/ugb/user_photo.go`
- `ugb-server/internal/store/mysql/ugb/user_remark.go`
- `ugb-server/internal/store/mysql/ugb/vip.go`
- `ugb-server/internal/store/mysql/ugb/vip_privacy.go`
- `ugb-server/internal/store/mysql/ugb/wallet_ensure.go`
- `ugb-server/internal/store/redis/store.go`
- `ugb-server/internal/trend/comment_delete.go`
- `ugb-server/internal/trend/comment_media.go`
- `ugb-server/internal/trend/handler.go`
- `ugb-server/internal/trend/trend.go`
- `ugb-server/internal/upload/audit.go`
- `ugb-server/internal/upload/doc.go`
- `ugb-server/internal/upload/preview.go`
- `ugb-server/internal/upload/private.go`
- `ugb-server/internal/upload/reference.go`
- `ugb-server/internal/upload/stream_video.go`
- `ugb-server/internal/upload/upload.go`
- `ugb-server/internal/user/doc.go`
- `ugb-server/internal/user/errors.go`
- `ugb-server/internal/user/handler.go`
- `ugb-server/internal/user/list.go`
- `ugb-server/internal/user/service.go`
- `ugb-server/internal/user/types.go`
- `ugb-server/internal/vip/active.go`
- `ugb-server/internal/vip/auto_reply.go`
- `ugb-server/internal/vip/privacy.go`
- `ugb-server/internal/vip/vip.go`
- `ugb-server/internal/wallet/doc.go`
- `ugb-server/internal/wallet/pool.go`
- `ugb-server/internal/wallet/wallet.go`
- `ugb-server/internal/zodiac/zodiac.go`
- `ugb-server/migrations/embed.go`
