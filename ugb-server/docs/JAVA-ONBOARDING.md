# Java 后端读 Go 上手指南（ugb-server）

> **给谁看**：没系统学过 Go、但熟悉 Spring/Java 后端的同学  
> **目的**：30 分钟能定位模块；出问题知道先打开哪个文件、搜哪个关键词  
> **配合**：源码里每个 `package` 上方有同结构中文注释（`【Java对照】【路由】【入口】【表】【排查】`）

---

## 1. 先建立心智模型（5 分钟）

| Go（本仓库） | Java 类比 | 注意 |
|---|---|---|
| `package xxx` | `package xxx` | 目录名 ≈ 包名 |
| `type Foo struct` | `class Foo` | **值类型**；`*Foo` 才像对象引用 |
| `func (s *Service) Bar(...) (T, error)` | 实例方法 | **不抛业务异常**；`error != nil` 即失败 |
| `context.Context` | 请求级上下文 | 超时/取消要一路往下传，别吞 |
| `*gin.Context` | `HttpServletRequest` + `Response` | Handler 里读写请求响应 |
| `Handler` + `Register` | `@RestController` + 注册映射 | 路由写在 `Register` 里，不是注解 |
| `Service` | `@Service` | 常持有 `*gorm.DB` |
| `` `json:"x"` / `gorm:"column:x"` `` | Jackson / JPA `@Column` | 标签在字段后面 |
| `internal/...` | 模块私有包 | 仓外不要 import internal |

入口：`cmd/server/main.go`（≈ `SpringApplication.run`，但是**手写组装 Bean**，没有 Spring 容器）。

统一响应：`internal/server/response` → 成功 `{data, meta}`，失败 `{error:{code,message,...}}`。

---

## 2. 30 分钟阅读路径

1. `cmd/server/main.go` — 启动顺序、中间件、各域 `Register`  
2. `internal/server/response` + `request` — 响应信封、JSON 解码规则  
3. `internal/auth` — 登录会话（后面几乎所有接口都依赖）  
4. 按业务选一条竖切：例如充值 `pay` → `wallet`，或资料 `user` → `upload`  
5. 表实体：`internal/store/mysql/ugb`（Go 自有 `ugb_*`），旧表只读看 `legacy`

更细的文件地图：仓根 `docs/FILE-LOCATOR.md`、`docs/ops/code-map.md`。

---

## 3. 模块速查（出问题先打开这里）

| 现象 / 需求 | 先看包 | 路由前缀（常见） | 搜这些词 |
|---|---|---|---|
| 登录、踢下线、刷新令牌 | `internal/auth` | `/api/auth` | `session` `Revoke` `JWT` |
| 资料、主页、拉黑 | `internal/user` | `/api/users` `/api/ugb/users` | `PublicProfile` `updateInput` |
| 聊天会话/发消息 | `internal/chat` | `/api/conversations` | `Message` `conversation` |
| 充值、支付回调没到账 | `internal/pay` | `/api/ugb/pay` | `MarkPaid` `notify` `requestId` |
| 钻石余额不对 | `internal/wallet` | （被 pay/gift 调用） | `Credit` `Debit` `ledger` |
| 会员权益 | `internal/vip` | `/api/ugb/vip` | `MemberActive` `ActiveTier` |
| 上传/审核/看图失败 | `internal/upload` `cos` | `/api/ugb/media` | `MediaAudit` `GatedImageKind` |
| 匹配/组队/私房 | `internal/matchmaking` | `/api/ugb/matchmaking` | `Enqueue` `MatchTicket` |
| 掼蛋 | `internal/guandan` | `/api/ugb/guandan` | `Practice` `BotAct` |
| 双人小游戏公共锁 | `internal/minigame` | （被各游戏引用） | `WithGameLock` `revision` |
| 语聊房 | `internal/party` | `/api/party` | `seat` `Room` |
| 动态 | `internal/trend` | `/api/ugb/trends` | `TrendComment` |
| 管理台 | `internal/admin` | `/api/ugb/admin` | `AppendAudit` `CurrentAdmin` |
| 启动报 schema | `internal/schema_guard` | （启动期） | `Run` `Migration` |

---

## 4. 排错套路（Java 同事常用）

1. **先定接口**：从 App/抓包拿路径 → 上表找到包 → 打开该包 `handler.go` 的 `Register`  
2. **再进 Service**：Handler 只做参数/鉴权；业务在 `service.go`（或同包 `*.go`）  
3. **看错误码**：响应 `error.code`（不是靠 HTTP 200 里抛栈）。小游戏域见 `minigame.Error`  
4. **钱/资产类**：查是否走 `securityops`（带审计的闸门）；支付回调必须看是否命中 `MarkPaid` 幂等分支  
5. **表归属**：库归 Go 全权（原 Nest 已下线）。新表优先 `ugb_*`；`legacy` 是历史表映射，改结构同样走迁移（见 docs/08）  
6. **日志**：`slog` JSON；用 `requestId`（响应 meta / error 里）串联一次请求  

本地验证习惯：`go build ./...`；改迁移看 `migrations/embed.go` 版本常量。

---

## 5. 交给 AI 时怎么问（定位更快）

请在问题里带上这些**可检索锚点**（源码注释也按此写了）：

- 路由：如 `/api/ugb/pay/wechat/notify`  
- 包路径：如 `internal/pay`  
- 函数名：如 `MarkPaid`、`WithGameLock`  
- 表名：如 `ugb_recharge_order`  
- 错误码 / 日志字段：如 `VALIDATION_FAILED`、`requestId`  

示例：

> 用户反馈微信已扣款但钻石未到。请从 `internal/pay` 的 `/api/ugb/pay/wechat/notify` 查到 `MarkPaid`，说明幂等与入账失败的分支，并列出相关表。

---

## 6. 注释阅读约定

包注释固定字段（便于扫读 / grep）：

- `【Java对照】` — 对应你熟悉的分层  
- `【路由】` — HTTP 前缀  
- `【入口】` — 建议打开的文件顺序  
- `【表】` — 相关 `ugb_*` / 历史业务表  
- `【排查】` — 出问题先查什么  

`Handler` ≈ Controller；`Service` ≈ Service；`store/mysql/ugb` 里的 struct ≈ Entity。

每个 `.go` 文件在首个类型/函数上方还有 **可搜索锚点**（轻量编辑器全局搜索即可）：

| 前缀 | 搜什么 | 例子 |
|---|---|---|
| `LOC:` | 精确文件路径 | `LOC: ugb-server/internal/pay/service.go` |
| `搜:` | 中文现象 + 英文符号 | `搜: 支付回调 MarkPaid` |
| `ERR:` | 接口返回的 error.code | `ERR: AUTH_UNAUTHORIZED` |
| `API:` | HTTP 路径 | `API: /api/ugb/pay/wechat/notify` |
| `表:` | 表名（若有） | `表: ugb_recharge_order` |

完整对照表（现象→搜索词→文件、全部 ERR/API）：**[`SEARCH-INDEX.md`](SEARCH-INDEX.md)**（含 slog 日志原文、环境变量、幂等/降级/IM/支付等真实生产故障）。
