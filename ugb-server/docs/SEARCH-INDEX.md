# 后端全局搜索索引（真实生产问题向）

> 全文搜索源码锚点：`LOC:` / `搜:` / `ERR:` / `API:` / `表:`  
> 本表按**真实代码里的 error.code、slog、环境变量、降级开关**整理，覆盖线上常见故障。

## 1. 生产现象 → 搜索词（优先看这张表）

| 线上现象 / 你可能想到的词 | 全局搜索这些 | 优先文件 |
|---|---|---|
| 登录失败 / 401 | `AUTH_UNAUTHORIZED /api/auth session JWT` | `internal/auth` |
| 被踢下线 | `RevokeOthers 踢下线` | `internal/auth` |
| 支付已扣款未到账 | `MarkPaid notify 到账 /api/ugb/pay/wechat/notify` | `internal/pay/service.go` |
| 钻石余额不对 | `wallet Credit Debit ledger FOR UPDATE` | `internal/wallet` |
| 会员权益不通 | `MemberActive ActiveTier` | `internal/vip` |
| 媒体 403 / 审核 | `GatedImageKind MediaAudit /api/ugb/media` | `internal/upload` |
| 匹配/排队异常 | `Enqueue ensureNotInGame /api/ugb/matchmaking` | `internal/matchmaking` |
| 对局版本冲突 | `GAME_VERSION_CONFLICT revision WithGameLock` | `internal/minigame/lock.go` |
| 管理台无权限 | `ADMIN_FORBIDDEN CurrentAdmin` | `internal/admin` |
| 进程起不来 / 配置加载失败 | `load configuration cannot load .env UGB_MYSQL_DSN` | `cmd/server/main.go / internal/config` |
| MySQL 连不上 | `open mysql ping UGB_MYSQL_DSN Dial` | `internal/store/mysql/store.go` |
| Redis 连不上或超时 | `UGB_REDIS_ADDR PoolTimeout DialTimeout fail-open` | `internal/store/redis/store.go` |
| 启动被 schema 守卫拒绝 | `schema_guard Run MinRuntimeVersion LatestVersion 归属` | `internal/schema_guard/guard.go` |
| 迁移 dirty / 版本不一致 | `dirty migration reviewed migration ended dirty` | `cmd/migrate` |
| 就绪探针失败 | `ready 探针 /ready 2s timeout` | `internal/server/ready.go` |
| 生产管理台 JWT 密钥过短告警 | `ADMIN_JWT_ACCESS_SECRET short or empty` | `internal/config/config.go` |
| 登录被打回 / 疑似刷接口 | `auth login rejected backoff` | `internal/auth/backoff.go` |
| 刷新令牌无效 | `invalid refresh receipt refresh` | `internal/auth/refresh.go` |
| 短信验证码环境配错 | `sms dev fixed code auth secrets must` | `internal/auth/types.go` |
| 会话失效进 IM | `AUTH_SESSION_INVALID` | `internal/im/handler.go` |
| 高峰返回 503 DEGRADED | `DEGRADED UGB_DEGRADE_NONCRITICAL_WRITES 高峰降级` | `internal/server/degrade.go` |
| 限流但 Redis 故障仍放行 | `Fail open redis_rate_limit abuse budget unavailable` | `internal/server/redis_rate_limit.go / abuse` |
| 指标取不到 / 公网 `/metrics` 403 | `metrics deny all ugb-api.conf metrics-fetch prometheus-metrics` | `ugb-server/deploy/ugb-api.conf` · `internal/server/metrics.go` |
| 哪个接口慢或报 5xx | `ugb_http_requests_total route status histogram_quantile request_duration_seconds` | `internal/server/metrics.go` |
| 429 限流 | `RATE_LIMITED UGB_ABUSE_LIMITS Apply` | `internal/abuse/limits.go` |
| 支付回调验签失败 | `notify validateNotify 验签 微信` | `internal/pay/handler.go` |
| 支付回调金额不一致 | `MarkPaid amountFen 金额` | `internal/pay/service.go` |
| 重复支付通知 / 幂等 | `requestId 幂等 MarkPaid IDEMPOTENCY` | `internal/pay / securityops` |
| 资金操作参数与幂等键冲突 | `ErrConflict idempotency key different parameters` | `internal/securityops` |
| 缺幂等键 | `ErrMissingID IDEMPOTENCY_REQUIRED` | `internal/securityops / admin` |
| 钱包不足 | `INSUFFICIENT Spend 钻石` | `internal/wallet` |
| 钱包不变量被破坏 | `WALLET_INVARIANT` | `internal/admin/handlers.go / wallet` |
| 福利池耗尽 | `WELFARE_POOL_EXHAUSTED DebitWelfareOnly` | `internal/admin / wallet` |
| 冻结金额异常 | `FROZEN_FLOOR INVALID_FROZEN` | `internal/admin/handlers_finance.go` |
| 会员重复开通冲突 | `IDEMPOTENCY_CONFLICT vip` | `internal/vip` |
| 送礼失败 TIM 发不出 | `gift tim custom send failed` | `internal/gift/service.go` |
| 送礼消息落库失败 | `gift chat persist failed` | `internal/gift/service.go` |
| 非房间成员送礼 | `GIFT_ROOM_MEMBER_REQUIRED` | `internal/gift/handler.go` |
| 审核回调密钥/URL | `IMAGE_AUDIT_CALLBACK_SECRET COS_IMAGE_AUDIT_CALLBACK_URL` | `internal/cos / admin/register` |
| 视频转码卡住 | `needsMobileEncode ffprobe 15s Timeout stream_video` | `internal/upload/stream_video.go` |
| 媒体已焚毁仍访问 | `已焚毁 flash 阅后即焚` | `internal/upload / chat/flash.go` |
| IM REST 报错 | `im rest error TENCENT_IM` | `internal/im/admin_rest.go` |
| IM 厂商配置缺失 | `IM_VENDOR_CONFIG_MISSING TENCENT_IM_SDK_APP_ID` | `internal/im/handler.go` |
| IM 账号导入失败 | `IM_IMPORT_FAILED import sender` | `internal/im` |
| IM 信封不可用 | `IM_ENVELOPE_UNAVAILABLE MESSAGE_ENVELOPE_SECRET` | `internal/im` |
| 对局锁抢不到 | `GAME_BUSY GET_LOCK WithGameLock` | `internal/minigame/lock.go` |
| 对局被新局替代 | `GAME_SUPERSEDED SupersedeOpen` | `internal/minigame/lifecycle.go` |
| 对局过期/废弃 | `GAME_EXPIRED GAME_ABANDONED` | `internal/minigame/lifecycle.go` |
| 掼蛋 tick 失败 | `guandan tick failed live` | `internal/guandan/live.go` |
| 台球仍在滚动不能打 | `BALLS_MOVING` | `internal/pool/service.go` |
| 不是你的回合 | `NOT_YOUR_TURN` | `各游戏 service` |
| 语聊房状态冲突需刷新 | `PARTY_ROOM_REVISION_CONFLICT BaseRevision` | `internal/party/settings.go` |
| 建单聊失败 | `direct conversation failed` | `internal/chat/handler.go` |
| 已读时间不准（安静读） | `quiet read membership lookup failed` | `internal/chat/outbound.go` |
| 缘分配额失败 | `fate quota failed` | `internal/fate/fate.go` |
| 缘分匹配失败 | `fate match failed` | `internal/fate/fate.go` |
| 管理台要 MFA | `need mfa MFA_NOT_SETUP MFA` | `internal/admin` |
| 客服 AI 不可用 | `AI_UNAVAILABLE UGB_CS_AI_API_KEY` | `internal/cs/ai_stream.go` |
| 特殊账号发放失败 | `special account grant failed` | `internal/auth/service.go` |
| 家庭号清理 / TIM destroy | `destroy_group FAMILY_PURGE TENCENT_IM` | `cmd/familypurge` |
| IM 清理任务失败 | `cleanup failed sweep failed IMCLEANUP` | `cmd/imcleanup` |

## 2. 环境变量 / 开关异常 → 搜索

| 变量/开关 | 典型问题 | 搜索 |
|---|---|---|
| `UGB_MYSQL_DSN` | 库连不上/迁移失败 | `UGB_MYSQL_DSN open mysql` |
| `UGB_REDIS_ADDR / PASSWORD` | 限流/在线/缓存异常 | `UGB_REDIS_ADDR fail-open` |
| `UGB_DEGRADE_NONCRITICAL_WRITES=true` | 非关键写返回 503 | `DEGRADED NonCriticalWriteDegrade` |
| `UGB_ABUSE_LIMITS` | 接口被限流 | `RATE_LIMITED abuse` |
| `UGB_JWT_* / UGB_AUTH_HMAC_SECRET` | 登录/刷新失败 | `auth secrets JWT` |
| `ADMIN_JWT_ACCESS_SECRET` | 管理台鉴权/告警 | `ADMIN_JWT short or empty` |
| `ADMIN_MFA_ENCRYPTION_KEY` | MFA 无法启用 | `MFA_NOT_SETUP mfa` |
| `TENCENT_IM_*` | IM 全挂 | `IM_VENDOR_CONFIG_MISSING im rest error` |
| `TENCENT_IM_CALLBACK_TOKEN` | IM 回调拒收 | `callback token IM` |
| `IMAGE_AUDIT_CALLBACK_SECRET` | 审核回调 403 | `IMAGE_AUDIT_CALLBACK_SECRET` |
| `COS_IMAGE_AUDIT_CALLBACK_URL` | 审核回调配错 | `COS_IMAGE_AUDIT_CALLBACK_URL` |
| `UGB_CS_AI_*` | 客服 AI 挂 | `AI_UNAVAILABLE` |
| `UGB_RASP_MODE` | 风控模式 | `UGB_RASP_MODE risk` |
| `UGB_MALL_ADMIN_TOKEN` | 商城管理口 | `UGB_MALL_ADMIN_TOKEN` |
| `UGB_MEDIA_*` | 媒体读写路径 | `UGB_MEDIA_DIR PUBLIC_BASE_URL` |

## 3. 日志原文（slog Error/Warn）→ 文件

| 日志关键字（搜原文） | 文件 |
|---|---|
| `TENCENT_IM_SDK_APP_ID / TENCENT_IM_SECRET_KEY required` | `ugb-server/cmd/imcleanup/main.go` |
| `TENCENT_IM_SDK_APP_ID / TENCENT_IM_SECRET_KEY required for TIM destroy` | `ugb-server/cmd/familypurge/main.go` |
| `UGB_MYSQL_DSN is required for migration` | `ugb-server/cmd/migrate/main.go` |
| `abuse budget unavailable` | `ugb-server/internal/abuse/limits.go` |
| `admin JWT secret is short or empty in production; set ADMIN_JWT_ACCESS_SECRET or UGB_JWT_ACCESS_SECRET` | `ugb-server/internal/config/config.go` |
| `anonymous visit membership lookup failed; skip visit write` | `ugb-server/internal/user/service.go` |
| `appears online privacy lookup failed; hide online` | `ugb-server/internal/vip/privacy.go` |
| `auth backoff reset unavailable` | `ugb-server/internal/auth/backoff.go` |
| `auth backoff update unavailable` | `ugb-server/internal/auth/backoff.go` |
| `auth login rejected` | `ugb-server/internal/auth/backoff.go` |
| `auto-reply cooldown redis failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply envelope failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply friend check failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply load failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply persist failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply ping failed` | `ugb-server/internal/im/auto_reply.go` |
| `auto-reply send failed` | `ugb-server/internal/im/auto_reply.go` |
| `backup conversations` | `ugb-server/cmd/familypurge/main.go` |
| `cascade delete` | `ugb-server/cmd/familypurge/main.go` |
| `cleanup failed` | `ugb-server/cmd/imcleanup/main.go` |
| `cos put object failed` | `ugb-server/internal/upload/upload.go` |
| `cos submit image audit failed` | `ugb-server/internal/upload/upload.go` |
| `create migration driver` | `ugb-server/cmd/migrate/main.go` |
| `destroy_group failed (rerunnable)` | `ugb-server/cmd/familypurge/main.go` |
| `direct conversation failed` | `ugb-server/internal/chat/handler.go` |
| `fate match failed` | `ugb-server/internal/fate/fate.go` |
| `fate match log insert failed` | `ugb-server/internal/fate/fate.go` |
| `fate planet preview failed` | `ugb-server/internal/fate/fate.go` |
| `fate quota failed` | `ugb-server/internal/fate/fate.go` |
| `fate records failed` | `ugb-server/internal/fate/fate.go` |
| `fate unlock unlimited failed` | `ugb-server/internal/fate/fate.go` |
| `get mysql handle` | `ugb-server/cmd/migrate/main.go` |
| `gift audit append failed` | `ugb-server/internal/gift/service.go` |
| `gift chat persist failed` | `ugb-server/internal/gift/service.go` |
| `gift request failed with unknown error` | `ugb-server/internal/gift/handler.go` |
| `gift tim custom send failed` | `ugb-server/internal/gift/service.go` |
| `guandan tick failed` | `ugb-server/internal/guandan/live.go` |
| `im callback after-send rejected` | `ugb-server/internal/im/callback.go` |
| `im callback read-report rejected` | `ugb-server/internal/im/callback.go` |
| `im callback rejected` | `ugb-server/internal/im/callback.go` |
| `im deleted orphan account` | `ugb-server/internal/im/admin_rest.go` |
| `im freed account slot` | `ugb-server/internal/im/admin_rest.go` |
| `im import peer` | `ugb-server/internal/im/outbound_http.go` |
| `im import sender` | `ugb-server/internal/im/outbound_http.go` |
| `im import sender for admin c2c` | `ugb-server/internal/im/admin_rest.go` |
| `im import sender for custom c2c` | `ugb-server/internal/im/admin_rest.go` |
| `im orphan delete batch failed` | `ugb-server/internal/im/admin_rest.go` |
| `im rest error` | `ugb-server/internal/im/admin_rest.go` |
| `init im` | `ugb-server/cmd/familypurge/main.go`, `ugb-server/cmd/imcleanup/main.go` |
| `list FAMILY conversations` | `ugb-server/cmd/familypurge/main.go` |
| `load active users` | `ugb-server/cmd/imcleanup/main.go` |
| `load configuration` | `ugb-server/cmd/familypurge/main.go`, `ugb-server/cmd/imcleanup/main.go`, `ugb-server/cmd/migrate/main.go`, `ugb-server/cmd/server/main.go` |
| `load embedded migrations` | `ugb-server/cmd/migrate/main.go` |
| `load migrations` | `ugb-server/cmd/migrate/main.go` |
| `mkdir backup` | `ugb-server/cmd/familypurge/main.go` |
| `open mysql` | `ugb-server/cmd/familypurge/main.go`, `ugb-server/cmd/imcleanup/main.go`, `ugb-server/cmd/migrate/main.go` |
| `party request failed with unknown error` | `ugb-server/internal/party/handler.go` |
| `quiet read membership lookup failed; skip peer readAt` | `ugb-server/internal/chat/outbound.go` |
| `relation envelope sign failed; fallback ping` | `ugb-server/internal/relation/relation.go` |
| `relation status tim notify failed` | `ugb-server/internal/relation/relation.go` |
| `relation tim deliver failed; fallback ping` | `ugb-server/internal/relation/relation.go` |
| `relation tim ping failed` | `ugb-server/internal/relation/relation.go` |
| `reviewed migration failed` | `ugb-server/cmd/migrate/main.go` |
| `special account grant failed` | `ugb-server/internal/auth/service.go` |
| `sweep failed` | `ugb-server/cmd/imcleanup/main.go` |
| `tim withdraw c2c failed` | `ugb-server/internal/im/outbound_http.go` |
| `tim withdraw group failed` | `ugb-server/internal/im/outbound_http.go` |
| `trend request failed` | `ugb-server/internal/trend/handler.go` |
| `user notice insert failed` | `ugb-server/internal/notice/publisher.go` |
| `vip allow view fans lookup failed` | `ugb-server/internal/vip/privacy.go` |
| `vip block share lookup failed` | `ugb-server/internal/vip/privacy.go` |
| `vip hide popularity lookup failed` | `ugb-server/internal/vip/privacy.go` |
| `wechat app prepay failed` | `ugb-server/internal/pay/service.go` |

## 4. error.code → 文件（含 errorCode 字段）

| ERR | 文件 |
|---|---|
| `ADMIN_DISABLED` | `ugb-server/internal/admin/handlers.go` |
| `ADMIN_FORBIDDEN` | `ugb-server/internal/admin/auth.go` |
| `ADMIN_LOGIN_FAILED` | `ugb-server/internal/admin/handlers.go` |
| `ADMIN_UNAUTHORIZED` | `ugb-server/internal/admin/auth.go` |
| `AI_UNAVAILABLE` | `ugb-server/internal/cs/ai_stream.go` |
| `ALREADY_ACTIVE` | `ugb-server/internal/relation/relation.go` |
| `ALREADY_PURPLE` | `ugb-server/internal/vip/vip.go` |
| `AUTH_SESSION_INVALID` | `ugb-server/internal/im/handler.go` |
| `AUTH_UNAUTHORIZED` | `ugb-server/internal/cards/handler.go`, `ugb-server/internal/chat/handler.go`, `ugb-server/internal/drawguess/handler.go`, `ugb-server/internal/fate/fate.go`, `ugb-server/internal/gift/handler.go`, `ugb-server/internal/gomoku/handler.go` 等25处 |
| `BALLS_MOVING` | `ugb-server/internal/pool/service.go` |
| `COMMENT_NOT_FOUND` | `ugb-server/internal/trend/comment_delete.go` |
| `CONFLICT` | `ugb-server/internal/admin/handlers.go` |
| `CONVERSATION_NOT_FOUND` | `ugb-server/internal/minigame/peer.go` |
| `COUPLE_LIMIT` | `ugb-server/internal/relation/relation.go` |
| `DEGRADED` | `ugb-server/internal/server/degrade.go` |
| `DIAMOND_INSUFFICIENT` | `ugb-server/internal/fate/fate.go` |
| `DOWNGRADE_FORBIDDEN` | `ugb-server/internal/vip/vip.go` |
| `FAMILY_RETIRED` | `ugb-server/internal/chat/outbound.go` |
| `FATE_NO_CANDIDATE` | `ugb-server/internal/fate/fate.go` |
| `FATE_QUOTA_EXHAUSTED` | `ugb-server/internal/fate/fate.go` |
| `FORBIDDEN` | `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/chat/flash.go`, `ugb-server/internal/drawguess/service.go`, `ugb-server/internal/mine/mine.go`, `ugb-server/internal/relation/relation.go` |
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
| `GIFT_BLOCKED` | `ugb-server/internal/gift/service.go` |
| `GIFT_NOT_FOUND` | `ugb-server/internal/gift/service.go` |
| `GIFT_RECEIVER_INVALID` | `ugb-server/internal/gift/service.go` |
| `GIFT_RECEIVER_REQUIRED` | `ugb-server/internal/gift/service.go` |
| `GIFT_RETRY_CONFLICT` | `ugb-server/internal/gift/service.go` |
| `GIFT_ROOM_MEMBER_REQUIRED` | `ugb-server/internal/gift/handler.go`, `ugb-server/internal/gift/service.go` |
| `GIFT_SELF_FORBIDDEN` | `ugb-server/internal/gift/service.go` |
| `GIFT_SPENT` | `ugb-server/internal/vip/vip.go` |
| `GIFT_WALLET_INVARIANT` | `ugb-server/internal/gift/service.go` |
| `IDEMPOTENCY_CONFLICT` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/fate/fate.go`, `ugb-server/internal/gift/service.go`, `ugb-server/internal/vip/vip.go` |
| `IDEMPOTENCY_REQUIRED` | `ugb-server/internal/admin/handlers.go` |
| `IM_ACCOUNTS_UNAVAILABLE` | `ugb-server/internal/im/handler.go` |
| `IM_ENVELOPE_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_GROUP_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_IMPORT_FAILED` | `ugb-server/internal/im/handler.go` |
| `IM_PEER_UNAVAILABLE` | `ugb-server/internal/im/outbound_http.go` |
| `IM_VENDOR_CONFIG_MISSING` | `ugb-server/internal/im/handler.go` |
| `INSUFFICIENT` | `ugb-server/internal/admin/handlers.go` |
| `INSUFFICIENT_BALANCE` | `ugb-server/internal/gift/service.go` |
| `INTERNAL_ERROR` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_content.go`, `ugb-server/internal/admin/handlers_cs.go`, `ugb-server/internal/admin/handlers_finance.go`, `ugb-server/internal/admin/handlers_im.go`, `ugb-server/internal/admin/handlers_ims.go` 等44处 |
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
| `INVALID_STATUS` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/relation/relation.go` |
| `LEGAL_AGREEMENT_VERSION_MISMATCH` | `ugb-server/internal/auth/password.go`, `ugb-server/internal/auth/service.go` |
| `MEDIA_AUDIT_BLOCKED` | `ugb-server/internal/chat/outbound.go`, `ugb-server/internal/trend/trend.go` |
| `MEDIA_AUDIT_PENDING` | `ugb-server/internal/chat/outbound.go`, `ugb-server/internal/trend/trend.go` |
| `MEDIA_NOT_FOUND` | `ugb-server/internal/chat/outbound.go` |
| `MEDIA_STREAM_UNAVAILABLE` | `ugb-server/internal/upload/upload.go` |
| `MEDIA_TOO_LARGE` | `ugb-server/internal/upload/upload.go` |
| `MEDIA_TYPE_UNSUPPORTED` | `ugb-server/internal/upload/upload.go` |
| `MESSAGE_REQUEST_CONFLICT` | `ugb-server/internal/chat/outbound.go` |
| `METHOD_NOT_ALLOWED` | `ugb-server/internal/server/server.go` |
| `MFA_NOT_SETUP` | `ugb-server/internal/admin/handlers_mfa.go` |
| `NOT_CONFIGURED` | `ugb-server/internal/admin/handlers_ims.go` |
| `NOT_FOUND` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_content.go`, `ugb-server/internal/admin/handlers_games.go`, `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/admin/handlers_ops.go`, `ugb-server/internal/admin/handlers_p2.go` 等18处 |
| `NOT_ROLLING` | `ugb-server/internal/pool/service.go` |
| `NOT_SHOOTER` | `ugb-server/internal/pool/service.go` |
| `NOT_YOUR_TURN` | `ugb-server/internal/cards/service.go`, `ugb-server/internal/littlego/service.go`, `ugb-server/internal/mines/service.go`, `ugb-server/internal/pool/service.go` |
| `ORDER_NOT_FOUND` | `ugb-server/internal/vip/vip.go` |
| `ORDER_NOT_PAID` | `ugb-server/internal/vip/vip.go` |
| `PARTY_CATEGORY_INVALID` | `ugb-server/internal/party/createroom.go` |
| `PARTY_MEMBER_NOT_ACTIVE` | `ugb-server/internal/party/seats.go` |
| `PARTY_MEMBER_REQUIRED` | `ugb-server/internal/party/barrage.go` |
| `PARTY_MEMBER_STATE_INVALID` | `ugb-server/internal/party/membership.go`, `ugb-server/internal/party/seats.go` |
| `PARTY_ROOM_ALREADY_OPEN` | `ugb-server/internal/party/createroom.go` |
| `PARTY_ROOM_FORBIDDEN` | `ugb-server/internal/party/membership.go` |
| `PARTY_ROOM_FULL` | `ugb-server/internal/party/membership.go` |
| `PARTY_ROOM_ID_INVALID` | `ugb-server/internal/party/handler.go` |
| `PARTY_ROOM_NOT_FOUND` | `ugb-server/internal/gift/handler.go`, `ugb-server/internal/party/membership.go` |
| `PARTY_ROOM_NOT_OPEN` | `ugb-server/internal/gift/handler.go`, `ugb-server/internal/party/membership.go` |
| `PARTY_ROOM_OWNER_REQUIRED` | `ugb-server/internal/party/membership.go`, `ugb-server/internal/party/seats.go`, `ugb-server/internal/party/settings.go` |
| `PARTY_ROOM_REVISION_CONFLICT` | `ugb-server/internal/party/settings.go` |
| `PARTY_SEAT_INVALID` | `ugb-server/internal/party/seats.go` |
| `PARTY_SEAT_LOCKED` | `ugb-server/internal/party/seats.go` |
| `PARTY_SEAT_NOT_FOUND` | `ugb-server/internal/party/seats.go` |
| `PARTY_SEAT_OCCUPIED` | `ugb-server/internal/party/seats.go` |
| `PARTY_SEAT_STATE_INVALID` | `ugb-server/internal/party/seats.go` |
| `PAY_CHANNEL_UNAVAILABLE` | `ugb-server/internal/mall/hub.go` |
| `PAY_UNAVAILABLE` | `ugb-server/internal/pay/status.go` |
| `PENDING_EXISTS` | `ugb-server/internal/relation/relation.go` |
| `PLAN_NOT_FOUND` | `ugb-server/internal/vip/vip.go` |
| `PRESENCE_UNAVAILABLE` | `ugb-server/internal/presence/handler.go` |
| `RATE_LIMITED` | `ugb-server/internal/abuse/limits.go`, `ugb-server/internal/risk/handler.go`, `ugb-server/internal/server/redis_rate_limit.go`, `ugb-server/internal/server/security.go` |
| `REFUND_NOT_LATEST` | `ugb-server/internal/vip/vip.go` |
| `REFUND_WINDOW` | `ugb-server/internal/vip/vip.go` |
| `RESOURCE_NOT_FOUND` | `ugb-server/internal/server/server.go` |
| `RISK_UNAVAILABLE` | `ugb-server/internal/risk/handler.go` |
| `SENSITIVE_WORD` | `ugb-server/internal/trend/trend.go`, `ugb-server/internal/vip/auto_reply.go` |
| `SERVICE_UNAVAILABLE` | `ugb-server/internal/server/ready.go` |
| `SMS_PROVIDER_DISABLED` | `ugb-server/internal/auth/sms.go` |
| `SMS_PROVIDER_UNAVAILABLE` | `ugb-server/internal/auth/sms.go` |
| `TREND_CLEANUP_REQUIRED` | `ugb-server/internal/trend/trend.go` |
| `TREND_FORBIDDEN` | `ugb-server/internal/trend/trend.go` |
| `TREND_LIMIT_REACHED` | `ugb-server/internal/trend/trend.go` |
| `TREND_NOT_FOUND` | `ugb-server/internal/trend/trend.go` |
| `UNAUTHORIZED` | `ugb-server/internal/admin/handlers.go`, `ugb-server/internal/admin/handlers_ims.go`, `ugb-server/internal/cs/ai_stream.go`, `ugb-server/internal/cs/cs.go`, `ugb-server/internal/relation/relation.go`, `ugb-server/internal/vip/vip.go` |
| `USER_NOT_FOUND` | `ugb-server/internal/gift/service.go`, `ugb-server/internal/minigame/peer.go` |
| `VALIDATION_ERROR` | `ugb-server/internal/auth/handler.go`, `ugb-server/internal/mine/mine.go`, `ugb-server/internal/risk/handler.go` |
| `VALIDATION_FAILED` | `ugb-server/internal/cards/handler.go`, `ugb-server/internal/cards/service.go`, `ugb-server/internal/chat/direct.go`, `ugb-server/internal/chat/flash.go`, `ugb-server/internal/chat/handler.go`, `ugb-server/internal/chat/outbound.go` 等51处 |
| `VIP_CASH_ONLY` | `ugb-server/internal/vip/vip.go` |
| `VIP_REQUIRED` | `ugb-server/internal/chat/outbound.go`, `ugb-server/internal/vip/auto_reply.go`, `ugb-server/internal/vip/privacy.go` |
| `WALLET_INVARIANT` | `ugb-server/internal/admin/handlers.go` |
| `WELFARE_DAILY_LIMIT` | `ugb-server/internal/gift/service.go` |
| `WELFARE_POOL_EXHAUSTED` | `ugb-server/internal/admin/handlers.go` |
| `WRONG_PHASE` | `ugb-server/internal/drawguess/service.go` |

## 5. API → 文件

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

## 6. AI / 同事排障口令（可直接粘贴）

```
在 ugb-server 搜索：
- 若有 error.code：搜 ERR: <CODE> 或裸 CODE
- 若有 HTTP 路径：搜 API: <path> 或裸 path
- 若有日志行：把 slog 引号内原文整段搜索
- 若只有现象：用本文件 §1 表格左侧现象对应的搜索词
- 落到文件后看 LOC: 行确认路径，再读 Register → Service
```

## 7. 全量 LOC 列表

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
