# 13a · 路由授权与可写字段矩阵

> **用途**: 已注册接口的身份、角色、对象、字段与缺口清单  
> **适用对象**: 修改授权、私有资源、管理接口、请求字段  
> **最后更新**: 2026-10-18  
> **状态**: 最新（以代码 Register 为准，漂移时改本文）  
> **可信度**: 高

开篇三句：全路由授权矩阵。改鉴权/字段前读。读完应能判断某 path 的身份与可写字段；冲突以源码为准并回写本文。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 范围与状态 |
| §2 | 全局鉴权与公开面 |
| §3 | 全路由矩阵 |
| §4 | 已确认缺口与分工 |
| §5 | 批量删除与字段契约 |
| §6 | 私有404与公共对象 |
| §7 | 验证边界及媒体跨域接续 |
| §8 | 本轮增量 |

## 1. 范围与状态

| 项 | 事实 |
|---|---|
| 来源 | 实际Register链、handler/DTO与service/SQL；按method/path定位文件，移除会随修订漂移的旧行号；不是只按客户端调用推定接口 |
| 数量 | **240条**显式method/path（2026-11-03 +19：guandan 5 / matchmaking 14），包括GET/HEAD媒体、UserSig alias、callback GET与ready；不计NoRoute/NoMethod兜底 |
| DONE | 本地身份/字段/列出的授权链有源码证据；不是全功能、生产或负向安全验收完成 |
| PARTIAL | 注册/输入已定位，service未全面证明、隐私边界待定或确认有缺口；不能仅凭RequireAuth宣称对象安全 |
| 输入 | P=路径；Q=查询；J=JSON/multipart；H=特殊头；普通Authorization不重复列 |
| 未知JSON | 拒绝=敏感第一方strict解码并拒重复键；忽略=其余旧Gin DTO只接已知字段；未解析=handler不读取body，非严格空体合同。第三方回调保留协议扩展 |
| 并行状态 | 已按A2冻结候选源码复核；自动测试结果引用root/对应代理报告，生产验收单列，不把旧漏洞继续写作当前实现 |
| 边界 | 本矩阵只陈述路由/授权/字段证据；部署、单机与外部验收另见docs13/PROGRESS，不互相替代 |

## 2. 全局鉴权与公开面

| 层 | 当前源码事实 |
|---|---|
| JWT | 大多数Group.Use(RequireAuth)；`ugb-server/internal/auth/types.go`校验JWT及数据库会话；actor不来自body.userId |
| 角色 | 普通JWT不是管理员；房主/群主/参与者是对象角色，须service约束；mall admin独立X-Ugb-Mall-Admin |
| 公共 | auth能力/发码/登录/注册/refresh、ready、平台头像/封面/城市、media file；第三方回调改用签名鉴权 |
| OptionalAuth | CS按JWT本人或匿名guestId；自持guestId不是强身份；登录用户的body/query guestId不覆盖userId |
| body限制 | `ugb-server/internal/server/server.go`默认1MiB、POST media为65MiB传输上限；upload再按媒体种类限制大小/魔数/并发，不代替数组数量和业务频控 |
| IP频控 | auth60/IP/分钟、CS30/IP/分钟，auth另有号码/IP/动作策略；mall admin新增独立60/IP/分钟 |
| JSON | 不设破坏第三方协议的全局开关；auth/资产/动态发布/IM outbound用64KiB严格解码，party/user PATCH各自边界；回调允许厂商扩展 |
| 错误语义 | 缺登录401；私有对象不存在/无权统一404；公开摘要或已授权对象上的管理角色拒绝不应盲改成404 |

## 3. 全路由矩阵

矩阵逐项列出注册语句与handler入口。价格、签名、事务、类型/长度/枚举完整约束仍以service/DTO为准；字段是解析面，不保证每个字段都能直接更新数据库。

### 3.1 auth（14条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R001 | `GET /api/auth/capabilities` | 公开凭据入口 | 能力开关 | — | — | DONE | `ugb-server/internal/auth/handler.go` |
| R002 | `POST /api/auth/sms/send` | 公开凭据入口 | 手机号/IP频控 | J:phone | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R003 | `POST /api/auth/sms/login` | 公开凭据入口 | OTP+协议版本 | J:phone,code,device,userAgreementVersion,privacyPolicyVersion,clientVersion | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R004 | `POST /api/auth/password/login` | 公开凭据入口 | 原样密码+失败退避 | J:phone,password,code(兼容DTO可接但登录不验),device,userAgreementVersion,privacyPolicyVersion,clientVersion | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R005 | `POST /api/auth/password/register` | 公开凭据入口 | 六位OTP验证后注册/首设 | J:phone,password,code,device,userAgreementVersion,privacyPolicyVersion,clientVersion | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R006 | `POST /api/auth/refresh` | 公开凭据入口 | refresh签名+SID/nonce/requestId回执约束 | J:refreshToken,device,requestId | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R007 | `POST /api/auth/logout` | RequireAuth | 认证SID仅撤当前登录族；无SID兼容需refresh；不可自选sessionId | J:可选refreshToken；原生允许空体 | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R008 | `GET /api/auth/me` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | — | — | DONE | `ugb-server/internal/auth/handler.go` |
| R009 | `GET /api/auth/sessions` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | — | — | DONE | `ugb-server/internal/auth/handler.go` |
| R010 | `DELETE /api/auth/sessions/others` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | — | 未解析 | DONE | `ugb-server/internal/auth/handler.go` |
| R011 | `DELETE /api/auth/sessions/:id` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | P:id | 未解析 | DONE | `ugb-server/internal/auth/handler.go` |
| R012 | `DELETE /api/auth/sessions` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | — | 未解析 | DONE | `ugb-server/internal/auth/handler.go` |
| R013 | `POST /api/auth/password` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | J:oldPassword,code,newPassword | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |
| R014 | `POST /api/ugb/mine/password` | RequireAuth | 本人userId/SID；session目标归本人；改密保当前撤其它 | J:oldPassword,code,newPassword | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/auth/handler.go` |

### 3.2 cards（7条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R015 | `POST /api/ugb/cards/invite` | RequireAuth | **冻结**：恒 410 `GAME_MIGRATED`，不读 body | — | — | FROZEN | `ugb-server/internal/cards/handler.go` |
| R016 | `GET /api/ugb/cards/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | — | PARTIAL | `ugb-server/internal/cards/handler.go` |
| R017 | `POST /api/ugb/cards/:id/accept` | RequireAuth | **冻结**：恒 410 `GAME_MIGRATED` | — | — | FROZEN | `ugb-server/internal/cards/handler.go` |
| R018 | `POST /api/ugb/cards/:id/play` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:cardId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/cards/handler.go` |
| R019 | `POST /api/ugb/cards/:id/pass` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/cards/handler.go` |
| R020 | `POST /api/ugb/cards/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/cards/handler.go` |
| R021 | `POST /api/ugb/cards/:id/rematch` | RequireAuth | **冻结**：恒 410 `GAME_MIGRATED` | — | — | FROZEN | `ugb-server/internal/cards/handler.go` |

### 3.3 chat（8条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R022 | `GET /api/conversations` | RequireAuth | 只列本人成员行 | — | — | DONE | `ugb-server/internal/chat/handler.go` |
| R023 | `POST /api/conversations/direct` | RequireAuth | 当前用户与目标；好友/拉黑/用户有效性在service | J:userId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/chat/handler.go` |
| R024 | `POST /api/conversations/read-all` | RequireAuth | 仅本人全部未读 | — | 未解析 | DONE | `ugb-server/internal/chat/handler.go` |
| R025 | `PATCH /api/conversations/:id/settings` | RequireAuth | 当前会话成员；未授权404；仅本人设置 | P:id；J:pinned,muted | 拒绝未知/重复键，64KiB | DONE | `ugb-server/internal/chat/handler.go` |
| R026 | `POST /api/conversations/:id/unread` | RequireAuth | 当前会话成员；未授权404 | P:id | 未解析 | DONE | `ugb-server/internal/chat/handler.go` |
| R027 | `DELETE /api/conversations/:id` | RequireAuth | 当前会话成员；只隐藏本人；未授权404 | P:id | 未解析 | DONE | `ugb-server/internal/chat/handler.go` |
| R028 | `GET /api/conversations/:id/messages` | RequireAuth | 当前会话成员；不存在/非成员统一404；历史按本人清空水位过滤 | P:id；Q:beforeId,limit | — | PARTIAL | `ugb-server/internal/chat/handler.go` |
| R029 | `POST /api/conversations/:id/messages/text` | RequireAuth | PrepareOutbound成员校验；兼容text入口 | P:id；J:text；H:X-Client-Msg-Id | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/chat/handler.go` |

### 3.4 cs（2条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R030 | `GET /api/ugb/cs/messages` | OptionalAuth | JWT本人；匿名自持guestId，不是强身份 | Q:limit | — | PARTIAL | `ugb-server/internal/cs/cs.go` |
| R031 | `POST /api/ugb/cs/messages` | OptionalAuth | JWT本人；匿名自持guestId，不是强身份 | J:content,guestId,skipAgent | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/cs/cs.go` |
| R031a | `POST /api/ugb/cs/ai/stream` | OptionalAuth | SSE 代理智能客服；正文仅转发上游 delta | J:messages[] | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/cs/ai_stream.go` |
| R031b | `POST /api/ugb/cs/messages/agent` | OptionalAuth | 落库 AI/客服回复；JWT本人或自持 guestId | J:content,guestId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/cs/cs.go` |

### 3.5 drawguess（8条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R032 | `POST /api/ugb/drawguess/invite` | RequireAuth | 本人邀请ACTIVE peer；conversation>0须DIRECT双成员；0保旧入口 | J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R033 | `GET /api/ugb/drawguess/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；Q:afterSeq | — | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R034 | `POST /api/ugb/drawguess/:id/accept` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R035 | `POST /api/ugb/drawguess/:id/strokes` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:strokes | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R036 | `POST /api/ugb/drawguess/:id/guess` | RequireAuth | 限本局参与者；phase=GUESSING 且非画手；提交待判定答案 | P:id；J:text | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R036a | `POST /api/ugb/drawguess/:id/confirm` | RequireAuth | 限画手；phase=DRAWING 且至少一笔；进入 GUESSING | P:id | 未解析 | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R036b | `POST /api/ugb/drawguess/:id/judge` | RequireAuth | 限画手；phase=JUDGING；correct 真假推进重猜或下一回合 | P:id；J:correct | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R037 | `POST /api/ugb/drawguess/:id/clear` | RequireAuth | 限画手；phase=DRAWING | P:id | 未解析 | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R038 | `POST /api/ugb/drawguess/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/drawguess/handler.go` |
| R039 | `POST /api/ugb/drawguess/:id/rematch` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/drawguess/handler.go` |

### 3.6 family（已下线）

`/api/ugb/family/*` 路由已停注册（404）。R040–R052 历史条目作废；会话列表过滤 `type=FAMILY`；生产已 purge Nest FAMILY 行与 TIM Public 群；schema 80 `DROP ugb_family*`。

### 3.7 fate（3条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R053 | `GET /api/ugb/fate/quota` | RequireAuth | 本人quota/匹配/记录，扣次及筛选服务端 | — | — | PARTIAL | `ugb-server/internal/fate/fate.go` |
| R054 | `POST /api/ugb/fate/match` | RequireAuth | 本人quota/匹配/记录，扣次及筛选服务端 | J:peerId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/fate/fate.go` |
| R055 | `GET /api/ugb/fate/records` | RequireAuth | 本人quota/匹配/记录，扣次及筛选服务端 | Q:limit | — | PARTIAL | `ugb-server/internal/fate/fate.go` |

### 3.8 fight（6条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R056 | `POST /api/ugb/fight/invite` | RequireAuth | 本人邀请ACTIVE peer；conversation>0须DIRECT双成员；0保旧入口 | J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/fight/handler.go` |
| R057 | `GET /api/ugb/fight/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | — | PARTIAL | `ugb-server/internal/fight/handler.go` |
| R058 | `POST /api/ugb/fight/:id/accept` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/fight/handler.go` |
| R059 | `POST /api/ugb/fight/:id/lock` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:move | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/fight/handler.go` |
| R060 | `POST /api/ugb/fight/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/fight/handler.go` |
| R061 | `POST /api/ugb/fight/:id/rematch` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/fight/handler.go` |

### 3.9 gift（5条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R062 | `GET /api/ugb/gift/list` | RequireAuth | 公共礼物目录 | — | — | PARTIAL | `ugb-server/internal/gift/handler.go` |
| R063 | `GET /api/ugb/gift/recent` | RequireAuth | 公开最近送礼摘要 | Q:limit | — | PARTIAL | `ugb-server/internal/gift/handler.go` |
| R064 | `GET /api/ugb/wallet/me` | RequireAuth | 仅本人钱包余额 | — | — | PARTIAL | `ugb-server/internal/gift/handler.go` |
| R065 | `POST /api/ugb/wallet/exchange-silver` | — | **REMOVED**（银币废除，统一 U币） | — | — | REMOVED | — |
| R066 | `POST /api/ugb/gift/send` | RequireAuth | 扣本人余额；房内receiver须ACTIVE成员且User ACTIVE；双ID一致；私聊receiver须ACTIVE；requestId绑定actor及全参数 | J:roomId,giftId,count,receiverMemberId,receiverUserId,requestId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/gift/handler.go` |

### 3.10 gomoku（6条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R067 | `POST /api/ugb/gomoku/invite` | RequireAuth | 本人邀请ACTIVE peer；conversation>0须DIRECT双成员；0保旧入口 | J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/gomoku/handler.go` |
| R068 | `GET /api/ugb/gomoku/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | — | PARTIAL | `ugb-server/internal/gomoku/handler.go` |
| R069 | `POST /api/ugb/gomoku/:id/accept` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/gomoku/handler.go` |
| R070 | `POST /api/ugb/gomoku/:id/move` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:row,col | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/gomoku/handler.go` |
| R071 | `POST /api/ugb/gomoku/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/gomoku/handler.go` |
| R072 | `POST /api/ugb/gomoku/:id/rematch` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/gomoku/handler.go` |

### 3.11 home（4条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R073 | `GET /api/ugb/home/banners` | RequireAuth | 公共运营banner摘要 | Q:slot | — | PARTIAL | `ugb-server/internal/home/home.go` |
| R074 | `GET /api/ugb/home/room-visit` | RequireAuth | 仅本人最近房间 | — | — | PARTIAL | `ugb-server/internal/home/home.go` |
| R075 | `GET /api/ugb/home/room-visits` | RequireAuth | 仅本人访问记录 | Q:limit | — | PARTIAL | `ugb-server/internal/home/home.go` |
| R076 | `POST /api/ugb/home/room-visit` | RequireAuth | 仅写本人访问；目标room可见性待验 | J:roomId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/home/home.go` |

### 3.12 im（12条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R077 | `POST /api/integrations/im/callback` | 第三方签名 | 验签/时间；信封及对象完整绑定由backend_read复核 | Q:SdkAppid,CallbackCommand,ClientIP,OptPlatform,RequestTime,Sign；J:厂商MsgBody/CloudCustomData等扩展 | 厂商扩展/签名 | PARTIAL | `ugb-server/internal/im/callback.go` |
| R078 | `GET /api/integrations/im/callback` | 公开探针 | GET仅探针，无消息写入 | — | 厂商扩展/签名 | DONE | `ugb-server/internal/im/callback.go` |
| R079 | `GET /api/integrations/im/usersig` | RequireAuth | 仅当前用户签发UserSig；no-store | — | — | DONE | `ugb-server/internal/im/handler.go` |
| R080 | `GET /api/integrations/im/user-sig` | RequireAuth | 仅当前用户签发UserSig；no-store | — | — | DONE | `ugb-server/internal/im/handler.go` |
| R081 | `POST /api/integrations/im/ensure-accounts` | RequireAuth | userIds<=50去重；全批ACTIVE用户及与actor共享ACTIVE会话校验，见F03 | J:userIds | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/im/handler.go` |
| R082 | `POST /api/conversations/:id/messages/outbound` | RequireAuth | ACTIVE成员；DIRECT实际peer由成员关系推导，媒体owner或合法普通转发，闪照仅owner | P:id；J:type,text,url,thumbUrl,durationMs,width,height,sizeBytes,clientMsgId,targetUserId,flash | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R083 | `POST /api/conversations/:id/messages/:messageId/delivered` | RequireAuth | ConfirmClientDelivery事务绑定actor/sender/conversation/clientMsgId；状态冲突409，见F02 | P:id,messageId；J:clientMsgId,externalMessageId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R084 | `POST /api/conversations/:id/messages/:messageId/flash/burn` | RequireAuth | 消息/会话绑定；仅闪照实际接收者，原媒体与烧毁内容同事务 | P:id,messageId | 未解析 | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R085 | `DELETE /api/conversations/:id/messages/:messageId` | RequireAuth | DIRECT保留双方可互删；GROUP/FAMILY限OWNER或本人消息；全批事务与对象绑定，见F04 | P:id,messageId | 未解析 | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R086 | `POST /api/conversations/:id/messages/delete` | RequireAuth | DIRECT保留双方可互删；GROUP/FAMILY限OWNER或本人消息；全批事务与对象绑定，见F04 | P:id；J:messageIds | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R087 | `POST /api/conversations/:id/messages/clear` | RequireAuth | 仅本人历史水位，不是全局删除；非成员404 | P:id | 未解析 | PARTIAL | `ugb-server/internal/im/outbound_http.go` |
| R088 | `POST /api/conversations/:id/read` | RequireAuth | 当前会话成员，仅推进本人已读水位 | P:id | 未解析 | PARTIAL | `ugb-server/internal/im/outbound_http.go` |

### 3.13 littlego（6条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R089 | `POST /api/ugb/littlego/invite` | RequireAuth | 本人邀请ACTIVE peer；conversation>0须DIRECT双成员；0保旧入口 | J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/littlego/handler.go` |
| R090 | `GET /api/ugb/littlego/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | — | PARTIAL | `ugb-server/internal/littlego/handler.go` |
| R091 | `POST /api/ugb/littlego/:id/accept` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/littlego/handler.go` |
| R092 | `POST /api/ugb/littlego/:id/move` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:row,col | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/littlego/handler.go` |
| R093 | `POST /api/ugb/littlego/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/littlego/handler.go` |
| R094 | `POST /api/ugb/littlego/:id/rematch` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/littlego/handler.go` |

### 3.14 mall（11条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R095 | `GET /api/ugb/mall/hub` | RequireAuth | 登录可读上架店铺摘要 | — | — | PARTIAL | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/hub.go` |
| R096 | `GET /api/ugb/mall/shops/:id` | RequireAuth | 登录可读店铺descriptor；非私有订单 | P:id | — | PARTIAL | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/hub.go` |
| R097 | `POST /api/ugb/mall/apply` | RequireAuth | 仅本人提交品牌申请 | J:brandName,contactName,contactPhone,category,city,collectPref,remark | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/apply.go` |
| R098 | `GET /api/ugb/mall/catalog` | RequireAuth | 登录可读上架商品目录 | — | — | PARTIAL | `ugb-server/internal/mall/mall.go` |
| R099 | `POST /api/ugb/mall/buy` | RequireAuth | 扣本人余额创建本人订单；server计价 | J:productId,payWith；requestId(可选) | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mall/mall.go` |
| R100 | `GET /api/ugb/mall/orders` | RequireAuth | 仅本人订单 | — | — | PARTIAL | `ugb-server/internal/mall/mall.go` |
| R101 | `GET /api/ugb/mall/address` | RequireAuth | 仅本人收货地址 | — | — | PARTIAL | `ugb-server/internal/mall/mall.go` |
| R102 | `PUT /api/ugb/mall/address` | RequireAuth | 仅本人收货地址 | J:name,phone,region,detail | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mall/mall.go` |
| R103 | `POST /api/ugb/mall/platform/orders` | RequireAuth | 固定503未开通，不落订单 | — | 未解析 | DONE | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/hub.go` |
| R104 | `POST /api/ugb/mall/admin/demos/clear` | 独立Admin头 | 32..512强token恒时摘要比对；独立60/IP/分钟；PATCH鉴权先于16KiB strict body；F01 | H:X-Ugb-Mall-Admin | 未解析 | PARTIAL | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/hub.go` |
| R105 | `PATCH /api/ugb/mall/admin/shops/:id` | 独立Admin头 | 32..512强token恒时摘要比对；独立60/IP/分钟；PATCH鉴权先于16KiB strict body；F01 | P:id；J:name,slogan,logoUrl,coverUrl,categoryTags,themeColor,status,collectMode,sortOrder；H:X-Ugb-Mall-Admin | 拒绝 | PARTIAL | `ugb-server/internal/mall/mall.go → ugb-server/internal/mall/admin.go` |

### 3.15 mine（12条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R106 | ~~`GET /api/ugb/mine/levels`~~ | — | 已移除（财/魅等级下线） | — | — | REMOVED | — |
| R107 | `GET /api/ugb/mine/gift-wall` | RequireAuth | 仅本人礼物墙 | Q:side | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R108 | `GET /api/ugb/users/:id/gift-wall` | RequireAuth | 目标用户公开礼物墙，不是他人钱包 | P:id；Q:side | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R109 | `GET /api/ugb/mine/recharge/packages` | RequireAuth | 登录可读ACTIVE充值套餐目录 | — | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R110 | `GET /api/ugb/mine/recharge/orders` | RequireAuth | 仅本人充值订单 | — | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R111 | `GET /api/ugb/mine/items` | RequireAuth | 仅本人背包 | — | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R112 | `GET /api/ugb/mine/dress/catalog` | RequireAuth | 公共装扮目录 | Q:type | — | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R113 | `POST /api/ugb/mine/dress/buy` | RequireAuth | 扣本人余额并发本人商品，服务端计价 | J:itemId,name；requestId(可选) | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R114 | `POST /api/ugb/mine/items/:id/wear` | RequireAuth | 物品必须归本人；仅切本人穿戴 | P:id | 未解析 | PARTIAL | `ugb-server/internal/mine/mine.go` |
| R117 | `GET /api/ugb/mine/diamond-ledger` | RequireAuth | 仅本人钻石账本 | — | — | PARTIAL | `ugb-server/internal/mine/mine.go` |

### 3.16 mines（6条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R118 | `POST /api/ugb/mines/invite` | RequireAuth | 本人邀请ACTIVE peer；conversation>0须DIRECT双成员；0保旧入口 | J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mines/handler.go` |
| R119 | `GET /api/ugb/mines/:id` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | — | PARTIAL | `ugb-server/internal/mines/handler.go` |
| R120 | `POST /api/ugb/mines/:id/accept` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/mines/handler.go` |
| R121 | `POST /api/ugb/mines/:id/reveal` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id；J:row,col | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/mines/handler.go` |
| R122 | `POST /api/ugb/mines/:id/resign` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/mines/handler.go` |
| R123 | `POST /api/ugb/mines/:id/rematch` | RequireAuth | 限本局参与者；不存在/非参与者404；已可见对象的回合/角色拒绝可403 | P:id | 未解析 | PARTIAL | `ugb-server/internal/mines/handler.go` |

### 3.17 notice（4条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R124 | `GET /api/ugb/notice/list` | RequireAuth | 广播公共notice；个人feed/未读/已读按当前收件人 | Q:noticeType | — | DONE | `ugb-server/internal/notice/handler.go` |
| R125 | `GET /api/ugb/notice/system-feed` | RequireAuth | 广播公共notice；个人feed/未读/已读按当前收件人 | — | — | DONE | `ugb-server/internal/notice/handler.go` |
| R126 | `GET /api/ugb/user-notices/unread-count` | RequireAuth | 广播公共notice；个人feed/未读/已读按当前收件人 | — | — | DONE | `ugb-server/internal/notice/handler.go` |
| R127 | `POST /api/ugb/user-notices/read-all` | RequireAuth | 广播公共notice；个人feed/未读/已读按当前收件人 | — | 未解析 | DONE | `ugb-server/internal/notice/handler.go` |

### 3.18 party（27条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R128 | `GET /api/party/media/room-cover-catalog` | 公开 | 平台预制目录/文件；文件名及目录约束 | — | — | DONE | `ugb-server/internal/party/handler.go` |
| R129 | `GET /api/party/media/room-covers/:filename` | 公开 | 平台预制目录/文件；文件名及目录约束 | P:filename | — | DONE | `ugb-server/internal/party/handler.go` |
| R130 | `GET /api/party/categories` | RequireAuth | 公共分类 | — | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R131 | `GET /api/party/rooms` | RequireAuth | PRIVATE仅owner或ACTIVE成员；列表/详情/座位/举手/事件按viewer授权，PUBLIC预览保留，F07 | — | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R132 | `POST /api/party/rooms` | RequireAuth | 本人OWNER，目录/参数服务端验证 | J:title,category,coverUrl,announcement,visibility,password,capacity,seatCount | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R133 | `POST /api/party/rooms/:roomId/join` | RequireAuth | PUBLIC/PRIVATE密码、容量/封禁/状态 | P:roomId；J:password | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R134 | `POST /api/party/rooms/:roomId/leave` | RequireAuth | 仅本人离房，房主普通退出受限 | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R135 | `POST /api/party/rooms/:roomId/close` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R136 | `POST /api/party/rooms/:roomId/seats/:seatNo/apply` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId,seatNo | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R137 | `POST /api/party/rooms/:roomId/seats/:seatNo/off` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId,seatNo | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R138 | `POST /api/party/rooms/:roomId/seats/:seatNo/mute` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId,seatNo；J:muted | 拒绝 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R139 | `POST /api/party/rooms/:roomId/seats/:seatNo/lock` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId,seatNo；J:locked | 拒绝 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R140 | `POST /api/party/rooms/:roomId/seats/:seatNo/host-mute` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId,seatNo；J:muted | 拒绝 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R141 | `POST /api/party/rooms/:roomId/seats/:seatNo/kick` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId,seatNo | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R142 | `POST /api/party/rooms/:roomId/hands` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R143 | `DELETE /api/party/rooms/:roomId/hands` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R144 | `POST /api/party/rooms/:roomId/hands/:memberId/approve` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId,memberId；J:seatNo | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R145 | `POST /api/party/rooms/:roomId/hands/:memberId/deny` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId,memberId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R146 | `GET /api/party/rooms/:roomId/seats` | RequireAuth | PRIVATE仅owner或ACTIVE成员；列表/详情/座位/举手/事件按viewer授权，PUBLIC预览保留，F07 | P:roomId | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R147 | `GET /api/party/rooms/:roomId/hands` | RequireAuth | PRIVATE仅owner或ACTIVE成员；列表/详情/座位/举手/事件按viewer授权，PUBLIC预览保留，F07 | P:roomId | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R148 | `GET /api/party/rooms/:roomId/events` | RequireAuth | PRIVATE仅owner或ACTIVE成员；列表/详情/座位/举手/事件按viewer授权，PUBLIC预览保留，F07 | P:roomId；Q:afterId,limit | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R149 | `POST /api/party/rooms/:roomId/barrage` | RequireAuth | room ACTIVE成员；本人麦位/举手或公屏 | P:roomId；J:text | 拒绝 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R150 | `GET /api/party/rooms/:roomId` | RequireAuth | PRIVATE仅owner或ACTIVE成员；列表/详情/座位/举手/事件按viewer授权，PUBLIC预览保留，F07 | P:roomId | — | PARTIAL | `ugb-server/internal/party/handler.go` |
| R151 | `PATCH /api/party/rooms/:roomId/settings` | RequireAuth | 房主+目标同room成员/seat；状态/revision | P:roomId；J:baseRevision,title,category,announcement,visibility,password,coverUrl,capacity,seatCount | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R152 | `POST /api/party/rooms/:roomId/favorite` | RequireAuth | 本人收藏；新增房间事务内可见性/OPEN校验，取消收藏仍可清本人失效书签 | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R153 | `DELETE /api/party/rooms/:roomId/favorite` | RequireAuth | 只删本人收藏 | P:roomId | 未解析 | PARTIAL | `ugb-server/internal/party/handler.go` |
| R154 | `GET /api/party/rooms/:roomId/favorite` | RequireAuth | 只读本人收藏 | P:roomId | — | PARTIAL | `ugb-server/internal/party/handler.go` |

### 3.19 pay（2条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R155 | `POST /api/ugb/pay/recharge/wechat/app` | RequireAuth | 为本人创建packageId套餐订单，不能自报金额 | J:packageId；requestId(可选) | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/pay/handler.go` |
| R156 | `POST /api/ugb/pay/wechat/notify` | 第三方签名 | 微信SDK验签；订单/商户/金额及真实回调另验 | J:厂商resource/event_type等SDK解析；H:Wechatpay-Signature,Wechatpay-Timestamp,Wechatpay-Nonce,Wechatpay-Serial | 厂商扩展/签名 | PARTIAL | `ugb-server/internal/pay/handler.go` |

### 3.20 relation（6条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R157 | `GET /api/ugb/relations` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | — | — | PARTIAL | `ugb-server/internal/relation/relation.go` |
| R158 | `GET /api/ugb/relations/pending` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | — | — | PARTIAL | `ugb-server/internal/relation/relation.go` |
| R159 | `POST /api/ugb/relations/apply` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | J:peerUserId,relationType,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/relation/relation.go` |
| R160 | `POST /api/ugb/relations/:id/accept` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | P:id | 未解析 | PARTIAL | `ugb-server/internal/relation/relation.go` |
| R161 | `POST /api/ugb/relations/:id/reject` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | P:id | 未解析 | PARTIAL | `ugb-server/internal/relation/relation.go` |
| R162 | `POST /api/ugb/relations/:id/dissolve` | RequireAuth | 本人关系；accept/reject限被邀请方，dissolve双方 | P:id | 未解析 | PARTIAL | `ugb-server/internal/relation/relation.go` |

### 3.21 server（1条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R163 | `GET /ready` | 公开 | 健康状态，无用户对象 | — | — | DONE | `ugb-server/internal/server/server.go` |

### 3.22 social（7条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R164 | `GET /api/ugb/social/remarks` | RequireAuth | 本人备注/好友；target user只作关系端点 | — | — | PARTIAL | `ugb-server/internal/social/social.go` |
| R165 | `PUT /api/ugb/social/remarks/:peerId` | RequireAuth | 本人备注/好友；target user只作关系端点 | P:peerId；J:remark | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/social/social.go` |
| R169 | `GET /api/ugb/social/friends` | RequireAuth | 本人备注/好友；target user只作关系端点 | — | — | PARTIAL | `ugb-server/internal/social/social.go` |
| R170 | `GET /api/ugb/social/relation/:userId` | RequireAuth | 本人备注/好友；target user只作关系端点 | P:userId | — | PARTIAL | `ugb-server/internal/social/social.go` |

### 3.23 sticker（3条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R171 | `GET /api/ugb/stickers` | RequireAuth | 本人收藏；delete须(userId,id)约束 | — | — | PARTIAL | `ugb-server/internal/sticker/handler.go` |
| R172 | `POST /api/ugb/stickers` | RequireAuth | 本人收藏；delete须(userId,id)约束 | J:url | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/sticker/handler.go` |
| R173 | `DELETE /api/ugb/stickers/:id` | RequireAuth | 本人收藏；delete须(userId,id)约束 | P:id | 未解析 | PARTIAL | `ugb-server/internal/sticker/handler.go` |

### 3.24 trend（12条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R174 | `GET /api/ugb/trends` | RequireAuth | 公开动态流 | Q:limit,beforeId | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R175 | `GET /api/ugb/trends/topics` | RequireAuth | 公开话题目录 | — | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R176 | `GET /api/ugb/trends/topic` | RequireAuth | 公开话题动态 | Q:name,beforeId,sort | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R177 | `GET /api/ugb/trends/topic-info` | RequireAuth | 公开话题摘要 | Q:name | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R178 | `POST /api/ugb/trends` | RequireAuth | 当前用户作为作者；媒体引用G统一 | J:content,mediaJson,city | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R179 | `GET /api/ugb/trends/:id` | RequireAuth | 公开动态详情/删除状态过滤 | P:id | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R180 | `DELETE /api/ugb/trends/:id` | RequireAuth | 仅作者删除目标动态 | P:id | 未解析 | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R181 | `POST /api/ugb/trends/:id/like` | RequireAuth | 当前用户点赞目标公开动态 | P:id | 未解析 | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R182 | `DELETE /api/ugb/trends/:id/like` | RequireAuth | 只删本人点赞边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R183 | `GET /api/ugb/trends/:id/likers` | RequireAuth | 公开动态点赞用户 | P:id | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R184 | `GET /api/ugb/trends/:id/comments` | RequireAuth | 可见动态评论列表 | P:id | — | PARTIAL | `ugb-server/internal/trend/handler.go` |
| R185 | `POST /api/ugb/trends/:id/comments` | RequireAuth | 当前用户评论目标公开动态；目标状态校验 | P:id；J:content,parentId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/trend/handler.go` |

### 3.25 upload（3条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R186 | `POST /api/ugb/media` | RequireAuth | 上传归当前actor；用途/MIME/大小；下载见F05 | J:multipart:file,purpose | 未解析 | PARTIAL | `ugb-server/internal/upload/upload.go` |
| R187 | `GET /api/ugb/media/file/*filepath` | 公开 | 只检路径/扩展名/NORMAL行；私有引用与转发见F05/G | P:filepath | — | PARTIAL | `ugb-server/internal/upload/upload.go` |
| R188 | `HEAD /api/ugb/media/file/*filepath` | 公开 | 只检路径/扩展名/NORMAL行；私有引用与转发见F05/G | P:filepath | — | PARTIAL | `ugb-server/internal/upload/upload.go` |

### 3.26 user（24条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R189 | `GET /api/users/media/platform-avatars/:filename` | 公开 | 平台预制目录/文件；文件名及目录约束 | P:filename | — | DONE | `ugb-server/internal/user/handler.go` |
| R190 | `GET /api/users/me` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R191 | `PATCH /api/users/me` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | J:nickname,avatarId,avatarMediaId,backgroundMediaId,bio,city,region,gender,birthYear,birthday,voiceType,personaTags,interests,purposes,nearbyVisible,strangerGreetingEnabled,onboardingCompleted | 拒绝 | DONE | `ugb-server/internal/user/handler.go` |
| R192 | `POST /api/users/me/location` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | J:latitude,longitude,cityHint | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/user/handler.go` |
| R193 | `GET /api/users/me/avatar-presets` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R194 | `GET /api/ugb/geo/cities` | 公开 | 平台预制目录/文件；文件名及目录约束 | — | — | DONE | `ugb-server/internal/user/handler.go` |
| R195 | `GET /api/users/me/photos` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R196 | `POST /api/users/me/photos` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | J:mediaId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/user/handler.go` |
| R197 | `DELETE /api/users/me/photos/:id` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R198 | `GET /api/users/:id` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R199 | `GET /api/ugb/users` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | Q:page,pageSize,minAge,maxAge,voiceType,keyword,gender,city,interest,zodiac,sort | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R200 | `GET /api/ugb/social/summary` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R201 | `POST /api/ugb/social/visitors/read` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R202 | `POST /api/ugb/social/fans/read` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R203 | `GET /api/users/me/following` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R204 | `GET /api/users/me/followers` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R205 | `GET /api/users/me/blocks` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R206 | `POST /api/users/:id/follow` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R207 | `DELETE /api/users/:id/follow` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R208 | `POST /api/users/:id/block` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R209 | `DELETE /api/users/:id/block` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |
| R210 | `GET /api/blocks` | RequireAuth | 仅本人；media/photo所有权需service证据；PATCH me显式字段白名单 | — | — | PARTIAL | `ugb-server/internal/user/handler.go` |
| R211 | `POST /api/blocks` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | J:blockedUserId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/user/handler.go` |
| R212 | `DELETE /api/blocks/:id` | RequireAuth | 公开用户资料/发现；follow/block只写本人关系边 | P:id | 未解析 | PARTIAL | `ugb-server/internal/user/handler.go` |

### 3.27 vip（4条）

| ID | Method / Path | 身份 | 角色 / 对象 | 输入字段 | 未知JSON | 状态 | 注册 → handler证据 |
|---|---|---|---|---|---|---|---|
| R213 | `GET /api/ugb/vip/status` | RequireAuth | 本人会员/访客；plans公开目录；purchase服务端计价 | — | — | PARTIAL | `ugb-server/internal/vip/vip.go` |
| R214 | `GET /api/ugb/vip/plans` | RequireAuth | 本人会员/访客；plans公开目录；purchase服务端计价 | — | — | PARTIAL | `ugb-server/internal/vip/vip.go` |
| R215 | `POST /api/ugb/vip/purchase` | RequireAuth | 本人会员/访客；plans公开目录；purchase服务端计价 | J:planId；requestId(可选) | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/vip/vip.go` |
| R216 | `GET /api/ugb/vip/visitors` | RequireAuth | 本人会员/访客；plans公开目录；purchase服务端计价 | — | — | PARTIAL | `ugb-server/internal/vip/vip.go` |

### 3.28 本轮新增安全与双币读取（2条）

| ID | 方法/路径 | 鉴权 | 角色/对象约束 | 可写输入 | 未知JSON | 状态 | 实现 |
|---|---|---|---|---|---|---|---|
| R217 | `POST /api/ugb/security/risk` | RequireAuth | actor来自认证会话；只收version=1及三个布尔，不收设备标识 | J:version,debuggable,debuggerAttached,testKeys | 拒绝未知/重复键，1024B | PARTIAL | `ugb-server/internal/risk/handler.go`；真实Redis及指定优化包202/nondebug通过，默认report不阻断 |
| R218 | `GET /api/ugb/mine/silver-ledger` | — | **REMOVED**；改用 `GET /api/ugb/mine/u-ledger`（或 diamond-ledger） | — | — | REMOVED | — |

### 3.29 guandan + matchmaking（19条 · 2026-11-03）

| ID | 方法/路径 | 鉴权 | 角色/对象约束 | 可写输入 | 未知JSON | 状态 | 实现 |
|---|---|---|---|---|---|---|---|
| R222 | `GET /api/ugb/guandan/:id` | RequireAuth | 仅本局四名玩家；非玩家/不存在同404；手牌按视角裁剪 | P:id | — | PARTIAL | `ugb-server/internal/guandan/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R223 | `POST /api/ugb/guandan/:id/ready` | RequireAuth | 同上；READY 阶段确认，幂等 | P:id | — | PARTIAL | `ugb-server/internal/guandan/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R224 | `POST /api/ugb/guandan/:id/play` | RequireAuth | 同上；行锁内校验回合与手牌归属；可选X-Game-Revision | P:id；J:cardIds(1–10) | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/guandan/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R225 | `POST /api/ugb/guandan/:id/pass` | RequireAuth | 同上；领出者不可过 | P:id | — | PARTIAL | `ugb-server/internal/guandan/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R226 | `POST /api/ugb/guandan/:id/resign` | RequireAuth | 同上；整队判负 | P:id | — | PARTIAL | `ugb-server/internal/guandan/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R227 | `POST /api/ugb/matchmaking/queue` | RequireAuth | actor=会话用户；PARTY仅队长且两人JOINED+ready；在局/在房/已排队409 | J:gameType,mode,partyId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R228 | `DELETE /api/ugb/matchmaking/queue` | RequireAuth | 仅取消本人票；组队票整队取消 | — | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R229 | `GET /api/ugb/matchmaking/ticket` | RequireAuth | 仅本人状态；兼心跳 | — | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R230 | `POST /api/ugb/matchmaking/party` | RequireAuth | actor为队长 | J:gameType | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R231 | `GET /api/ugb/matchmaking/party/:id` | RequireAuth | 仅INVITED/JOINED成员；外人同404 | P:id | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R232 | `POST /api/ugb/matchmaking/party/:id/invite` | RequireAuth | 仅队长；peer须ACTIVE；conversation>0须DIRECT双成员 | P:id；J:peerUserId,conversationId | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R233 | `POST /api/ugb/matchmaking/party/:id/ready` | RequireAuth | 仅被邀请人/成员；OPEN才可改 | P:id；J:ready | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R234 | `POST /api/ugb/matchmaking/party/:id/leave` | RequireAuth | 仅成员；队长=解散 | P:id | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R235 | `POST /api/ugb/matchmaking/rooms` | RequireAuth | actor为房主；自动离开旧OPEN房 | J:gameType | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R236 | `GET /api/ugb/matchmaking/rooms/:ref` | RequireAuth | ref=房间id；仅在座者或该房对局玩家；外人同404 | P:ref | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R237 | `POST /api/ugb/matchmaking/rooms/:ref/join` | RequireAuth | ref=6位房号；持房号即可入座；满座409 | P:ref | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R238 | `POST /api/ugb/matchmaking/rooms/:ref/ready` | RequireAuth | 仅在座者；四人全ready自动开局 | P:ref；J:ready | 拒绝未知/重复键，64KiB | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R239 | `POST /api/ugb/matchmaking/rooms/:ref/start` | RequireAuth | 仅房主；仍要求四人ready | P:ref | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |
| R240 | `POST /api/ugb/matchmaking/rooms/:ref/leave` | RequireAuth | 仅在座者；房主离开=关房 | P:ref | — | PARTIAL | `ugb-server/internal/matchmaking/handler.go`；隔离MySQL集成测通过，生产待部署 |

## 4. 已确认缺口与分工

| 编号 | 源码事实及影响 | 处置 / 负责人 | 状态 |
|---|---|---|---|
| F01 | 原管理鉴权已修：`ugb-server/internal/mall/admin.go`先鉴权，32..512配置长度，SHA256后constant-time比较；PATCH16KiB且拒未知/重复字段（包括同DTO字段的Unicode大小写等价键）；mall/admin独立60/IP/分钟 | root报告admin单测通过（含Unicode casefold键）；源码已复核；公网生产验收待root执行 | PARTIAL |
| F02 | backend_read已将delivered改为ConfirmClientDelivery事务，绑定actor/sender/路径conversation/clientMsgId及NORMAL/APPROVED和投递状态；外部ID不覆盖既有值 | 源码已复核；root报告chat/IM隔离实库两轮通过；主真机及辅助双向security-smoke消息均送达已读；真实云callback仍待外部验证，客户端回执不等于厂商实际送达证明 | PARTIAL |
| F03 | ensure-accounts已拒坏body/坏ID、最多50、去重；先整批AccountValidator验证ACTIVE用户及与actor共享ACTIVE会话；无validator不导入外人，错误通用化 | 源码已复核；root报告chat/IM隔离实库两轮及IM ACTIVE真库测试通过；公网合法受控对端导入及非法/超量整批拒绝已通过；平台长期配额仍待外部验收 | PARTIAL |
| F04 | SoftDeleteMessages已整批事务、锁消息、绑定conversation、最多200去重；GROUP/FAMILY仅OWNER或sender；DIRECT明确保留原双方可互删原语 | 保留既有DIRECT双方互删合同；root报告chat/IM隔离实库两轮通过；生产群跨角色与撤回待验，TIM recall仍best-effort | PARTIAL |
| F05 | private GET/HEAD已新增：owner或合法消息引用的ACTIVE会话成员，烧毁/撤销/越权404；新客户端8d93e50缩略图/全屏/语音private GET200与临时清理已实测 | 原公开chat URL按UGB_MEDIA_LEGACY_CHAT_READS保留旧客户端兼容；全量关闭须迁移旧客户端，不能把已新增私有读取当全站已强制认证 | PARTIAL |
| F06 | `ugb-server/internal/family/family.go`及Family模型没有PRIVATE可见性字段；Detail/Members为现有圈子公开发现，保留成员公开展示；入群、申请处理、踢人与改资料仍分别有成员/群主权限 | authz_audit已复核模型和产品语义，公开资源不因缺少membership改404；申请列表/处理及踢人由群主控制，真实UI回归待root | PARTIAL |
| F07 | party已增加requireRoomRead，详情/SeatList/HandList/EventList传viewer；列表SQL仅PRIVATE owner或ACTIVE成员可见；PUBLIC预览不变 | 源码及authorization_test.go已复核：非成员/LEFT拒绝，owner/ACTIVE放行，PUBLIC正向保留；实库/race已通过；私密房55主/辅助密码、ACTIVE恢复、LEFT再次验密真实通过，测试房已关闭 | PARTIAL |
| F08 | chat历史/read/clear/发送非成员已统一chatMissing404；四类游戏loadParticipant及事务内参与者检查已统一GAME_NOT_FOUND404 | root报告chat/IM及game真库测试通过；已可见对象的群删除角色/画手/闪照发送方拒绝仍可403；公网缺失私有对象拒绝及正常消息已验证；各角色全功能继续按波回归 | PARTIAL |
| F09 | 第一方JSON现统一有界解码、未知/重复/尾随拒绝，保留Gin字段验证；party/helper与profile动态白名单同样补齐；无body动作不采用用户可写字段 | A2/G：明确可写字段及尾随JSON策略；不全局strict破坏第三方合法扩展；先核对Android真实body | PARTIAL |
| F10 | `ugb-server/internal/pay/handler.go` notify直接向SDK提供有界原始body；有效签名、错签名/商户/应用/订单/金额/币种、重复与乱序及流水失败回滚已隔离MySQL验证；真实商户仍待外部验收 | 服务端独立验证已通过；新增本人订单状态查询，客户端不能凭SDK成功宣称入账；新候选待发布回归 | PARTIAL |
| F11 | minigame.ValidateInviteParticipants已绑定ACTIVE peer；conversation>0必须ACTIVE DIRECT、恰好双成员且为本局两人；conversation=0保旧入口 | 源码已复核；root报告game+IM ACTIVE隔离真库测试通过；公网六种合法受控邀请/坏会话负向均通过 | PARTIAL |

| F12 | gift ResolveReceiver已在结算事务内归一化room/member/user，房内成员和User须ACTIVE，双ID不一致拒绝；sameGiftRequest绑定actor/room/gift/count/归一化receiver；双方钱包按ID排序初始化/锁行，重复记录先回滚再最多重试一次 | root报告收礼绑定/幂等及并发隔离实库测试通过；受控真实赠礼1玫瑰扣1钻、对端礼物卡+1银已验；汇率/完整资产账务及下架/离房回放仍属G | PARTIAL |

### 4.1 已见正向约束

| 域 | 源码约束及限定 |
|---|---|
| 会话设置 | chat.UpdateSettings/Hide/MarkUnread先ConversationMembership，非成员404；只写本人member行 |
| 圈子审批 | family.DecideApplication先群主，再req.FamilyID==目标family；不能换路径审批别群申请 |
| 游戏邀请 | minigame.ValidateInviteParticipants验证ACTIVE peer；conversation>0验证DIRECT双方成员；0保旧入口 |
| users PATCH | decodeUpdate拒绝白名单外字段并ensureEOF；role/status/balance/userId不在可写集合；媒体归属另由service证明 |
| 麦位写 | lockOpenRoomAndActiveMember绑定OPEN房及ACTIVE member，房主动作另check owner；不能套用到无actor读方法 |
| 支付/商品 | body传planId/productId/packageId/payWith，价格来自server目录，非客户端报价；事务/幂等/真实回调G仍独立 |

### 4.2 冻结候选关键实现定位

| 实现 | 源码证据 |
|---|---|
| 管理密钥/输入解码 | `ugb-server/internal/mall/admin.go`、`ugb-server/internal/mall/admin.go`、`ugb-server/internal/server/request/json.go`、`ugb-server/internal/server/request/json.go` |
| 消息回执/批删/清空 | `ugb-server/internal/chat/delivered.go`、`ugb-server/internal/chat/service.go`、`ugb-server/internal/chat/service.go` |
| 礼物收礼与幂等 | `ugb-server/internal/gift/service.go`、`ugb-server/internal/gift/service.go`、`ugb-server/internal/gift/service.go`；隔离实库测试 `ugb-server/internal/gift/permissions_mysql_test.go` |
| 私房读权限 | `ugb-server/internal/party/visibility.go`、`ugb-server/internal/party/service.go`；四读面及PUBLIC正向测试 `ugb-server/internal/party/authorization_test.go` |
| 游戏参与者/会话 | `ugb-server/internal/minigame/peer.go`、`ugb-server/internal/cards/service.go`、`ugb-server/internal/drawguess/service.go`、`ugb-server/internal/fight/service.go`；隔离实库测试 `ugb-server/internal/minigame/peer_mysql_test.go` |

## 5. 批量删除与字段契约

### 5.1 消息删除及清空

| 接口 | 当前合同/行为 | 加固目标及兼容边界 |
|---|---|---|
| DELETE conversation/:id/messages/:messageId | 无body；转统一批量事务；DIRECT双方互删，群仅OWNER或本人消息；全局DELETED+best-effort recall | 保持既有DIRECT互删合同；跨会话404；群角色403仅限已可见会话，不能冒充本人隐藏 |
| POST conversation/:id/messages/delete | messageIds字符串数组1..200，坏ID400，service去重并整批锁行/授权后事务删除，返回deleted；64KiB且拒尾随JSON | 验证混入别会话/群他人/坏ID无部分副作用；未知字段仍忽略，不误标strict字段白名单 |
| POST conversation/:id/messages/clear | body不解；仅本人清历史水位与unread；不物理删或整群撤回 | 保持本人作用域，先核对旧客户端body；禁止输入userId扩权 |
| POST conversation/:id/messages/:messageId/delivered | clientMsgId/externalMessageId；64KiB，坏/尾随JSON400；service事务绑定sender/conv/message/client与状态 | 未授权404；状态冲突409；保留已有external ID，回执不可指定他人message |
| POST conversation/:id/read | 无body；当前读者标read/清未读 | 会话成员；reader不能从body替换 |
| DELETE conversation/:id | 仅本人成员行hiddenAt | 与全局撤回/clear分开，保留现有隐藏入口 |

### 5.2 字段权威

| 操作 | 可写解析面 | 服务端权威 / 禁止覆盖 |
|---|---|---|
| users PATCH me | 矩阵所列资料/隐私字段 | actor/role/status/余额/实名/票据不写；完成引导必须满足server约束 |
| outbound | type/text/url/thumbUrl/durationMs/width/height/sizeBytes/clientMsgId/targetUserId/flash | sender、实际peer/group、message归属、签名及content hash服务器定；媒体引用/转发G统一 |
| gift/send | roomId/giftId/count/receiverMemberId/receiverUserId/requestId | sender/价格/余额服务器定；房内收礼人归一化到ACTIVE成员且User ACTIVE，双ID必须一致；私聊目标ACTIVE；requestId绑定actor/room/gift/count/receiver；钱包按ID排序锁，重复插入回滚，死锁/重复键仅重试一次 |
| mall buy/VIP/recharge | productId+payWith / planId / packageId | user/order/金额/奖励/stock服务端；回调验签+商户+金额+订单 |
| mall admin PATCH | name/slogan/logoUrl/coverUrl/categoryTags/themeColor/status/collectMode/sortOrder | 不接受connector type/params间接扩张客户端信任域；URL仍是高权限配置 |
| party settings | baseRevision及目录/房间可配置字段 | owner来自对象身份；revision并发检查，PRIVATE密码/状态有服务端规则 |
| family PATCH | name/avatarUrl/announcement | 不通过body改owner/conversation/member role |
| auth/password | oldPassword/code/newPassword | 本人userId/SID/首设状态来自已认证会话和数据库 |
| refresh | refreshToken/device/requestId | requestId仅同旧token短窗口重放结果，不授予SID/userId/降级能力 |
| 第三方回调 | 厂商可扩展字段 | 允许扩展不取消验签、时间、消息/商户/订单/金额绑定 |

## 6. 私有404与公共对象

| 面 | 规则 |
|---|---|
| 私有 | 会话/session/消息/私人媒体/闪照/圈子私有成员与申请/PRIVATE房详情与事件/双人局：未授权与不存在统一404，非法ID仍可400 |
| 公共摘要 | 登录可看用户公开资料、动态、PUBLIC房预览、圈子发现、商城目录、礼物目录，不因无membership就404 |
| 匿名公共文件 | 平台头像/封面/广场/商城图等保持公开；穿越/删除/非登记路径404；不能全改401破坏展示 |
| 角色拒绝 | actor已可见对象时，房主/群主专属动作可403；对象本身不可见先404 |
| 未认证 | 需要JWT的路由401；不以统一404替代鉴权 |
| 查询边界 | 以actor与目标联合约束/事务；只ParseInt或先按id取行并报403不能证明对象保密 |

## 7. 验证边界及媒体跨域接续

| 项 | 状态 / 下一步 |
|---|---|
| 216路由完整性 | DONE；逐注册method/path一一列出，不从Android调用推定不存在路由 |
| middleware及DTO定位 | DONE；公开/OptionalAuth/RequireAuth/Admin/第三方签名分开；仅PARTIAL行需要service/负向补证 |
| 所有service全量证明 | PARTIAL；关键对象已追入SQL，其余PARTIAL行不得宣称全部越权验证通过 |
| 已报告自动/隔离实库测试 | root报告：chat/IM两轮隔离实库通过；gift收礼绑定/幂等与并发通过；game+IM ACTIVE真库通过；mall admin单测通过（含Unicode casefold键）。本文作者未重复执行；详细命令/日志由root对应证据记录负责 |
| 生产验收 | 当前A2切片通过：release20261014-143032-9aef3ff2、公网37项+loopback admin3项、主真机S1–S7、双向消息/玫瑰1钻收礼1银、私房密码/恢复/离房后再验密；真实云callback/RTC音频与未覆盖角色场景仍须独立验收 |
| 分工 | root=admin/集成，backend_read=chat/IM/callback，authz_audit=其它对象；合并后更新本文缺口状态 |
| API兼容 | 保持method/path、字符串ID、裸/data-meta两种响应、群邀请/游戏/媒体消费能力；strict body先核对真实请求 |
| 媒体客户端现状 | 本轮源码统一mediaReadClient：Coil私聊图片改走私有接口、不落磁盘、账号代际缓存键；音频经认证刷新后下载有界临时文件播放。候选构建/部署/设备回归尚在进行，不能将源码当验收 |
| 媒体发送目标 | 精确HTTPS/scheme/host/port及规范UGB chat_image/chat_voice路径附当前Authorization；私有请求禁止重定向、账号变化丢弃响应；外站无Authorization；没有公开URL错误回退 |
| 媒体服务端闭环 | G同时校验上传owner、会话ACTIVE成员、消息引用来源、烧毁状态与合法转发能力；单加下载JWT不能阻止伪造他人媒体引用，也可能破坏合法转发 |
| 不越波 | B/C/D/E/F/G/H当前结果见docs13；此路由矩阵不替代平台负向、真支付/RTC、强制下载鉴权或双机验收 |

## 8. 本轮增量（2026-10-18）

| 方法/路由 | 身份/角色 | 归属/字段 | 限额/当前证据 |
|---|---|---|---|
| POST /api/ugb/security/risk | RequireAuth / 普通登录用户 | actor取认证会话；version=1与三个布尔值，未知字段拒绝；不收设备标识 | 1024B、每用户一分钟一份；真实Redis及指定优化包202/nondebug通过 |
| GET /api/ugb/mine/u-ledger | RequireAuth / 普通登录用户 | U币流水（同 diamond-ledger） | 银币流水已移除 |

资产请求增量可选requestId；新客户端游戏写带X-Game-Revision，格斗出手与画图动作带X-Game-Round，版本校验在行锁及归属后执行。auth/gift/vip/mall/mine/pay/动态发布/IM outbound敏感第一方JSON严格解码，第三方协议回调不套统一未知字段拒绝。chat outbound本轮校验已注册媒体owner或来源可读的普通转发，闪照必须owner；烧毁仅撤原发送者媒体且与内容更新同事务。公开媒体下载仍保留旧客户端能力URL兼容，不冒称全部聊天下载已强制认证。

退出兼容已以真实MySQL/Redis HTTP验证：无认证401、未知sessionId字段400且无变更、认证空体201仅撤本族、其它登录仍有效、旧refreshToken体仍201；对应e7f22eb。客户端字符串/对象error双契约4回归测试与指定设备错误原密码400提示通过（1105ec8）。

### 8.1 独立补齐候选（2026-10-18，发布与设备回归未完成）

| ID | Method / Path | 身份 | 归属与字段 | 证据 / 状态 |
|---|---|---|---|---|
| R219 | `GET /api/ugb/media/private/*filepath` | RequireAuth | 已注册NORMAL私聊媒体；owner草稿或ACTIVE会话成员且消息引用；烧毁/不可读统一404；private,no-store | `internal/upload/private.go`；隔离MySQL GET/HEAD/Range/撤销/前成员/烧毁/旧URL开关通过，生产待验 |
| R220 | `HEAD /api/ugb/media/private/*filepath` | RequireAuth | 同GET授权，零body；路径根复用安全下载 | 同上 |
| R221 | `GET /api/ugb/pay/recharge/orders/:orderNo` | RequireAuth | user_id固定当前actor，只返回orderNo/status，外人/不存在同404 | `internal/pay/status.go`；有效支付后本人200/他人404/不存在404/未登录401隔离MySQL HTTP通过 |

`tools/security-contracts`输出221条显式注册；`ugb-android/tools/verify-api-request-contracts.py`核对59个原生@Body契约，48个直接AST映射及11个显式helper/导入类型/动态白名单映射，未知字段0。仅证明静态字段兼容，不代替每个接口的业务或权限验收。会话撤销外人/不存在统一404；亲密关系非双方同404，已有申请人越角色操作仍403。房间收藏新增事务内目标可见性及OPEN校验；移除本人旧收藏保持可用。

回滚须先建立同时支持私有媒体与订单状态的client protocol=1基座，再启用`.client-protocol-floor=1`并安装新客户端；旧公开chat读取保留兼容开关，不能在旧客户端迁移前直接关闭或声称全站已强制鉴权。
