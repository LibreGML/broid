# 05 · 实时通信（IM / 通话 / 语聊房）

> **用途**: TIM + CallKit + LiveKit 集成事实与边界  
> **适用对象**: 改消息、通话、进房 RTC、UserSig  
> **最后更新**: 2026-10-20  
> **状态**: 最新  
> **可信度**: 高

开篇三句：讲 IM/RTC 落点与 wire ID。改聊天/进房前读。读完应知道模块路径与 6014 边界。

---

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 模块落点 |
| §2 | 登录与 wire ID |
| §3 | 场景映射 |
| §4 | 已知坑 |
| §5 | 配额与清理 |
| §6 | 配置键（无值） |
| §7 | 原消息文本编辑 |

---

## 1. 模块落点

| 层 | 路径 |
|---|---|
| App 封装 | `ugb-android/.../common/realtime/`（`TimChatClient` 等） |
| 通话 UI | `ugb-android/tuicallkit/`（vendored） |
| 语聊/直播 UI | `ugb-android/tuilivekit/` |
| 基座 | `ugb-android/atomic_x/` |
| Maven SDK | `gradle/libs.versions.toml`（imsdk-plus / atomicx-core / room-engine） |
| UserSig | `ugb-server/internal/im` |

工作区已移除独立 `TUIKit_Android` 目录；升级 SDK 时改 Maven 版本或更新 vendored 三模块。

---

## 2. 登录与 wire ID

1. 业务 JWT 登录成功  
2. 请求 UserSig（需登录）  
3. TIM/`LoginStore` 登录，**确认 SDK LOGGED_IN** 后再发 C2C  
4. wire：`{DATA_GENERATION}_u_{businessId}`；未配置 generation 时为 `legacy_u_{id}`  
5. 管理员账号 `TENCENT_IM_ADMIN_USER`（默认 `administrator`）不可经用户接口签发  

**边界**：业务已登录 ≠ TIM 已登录；并发进房/发消息必须串行等待登录完成。

---

## 3. 场景映射

| 产品功能 | 实现要点 |
|---|---|
| 私聊 | 自研 `ChatActivity` + TIM 发信 + 服务端会话落库 |
| ~~圈子群~~ | 已下线（FAMILY 会话与 TIM Public 群已 purge） |
| 语聊房 | `party/*` 业务房 + 房内 RTC/UI（以现码为准） |
| 1v1 通话 | CallKit；入口 PARTIAL |
| 双人游戏邀约 | C2C 文本 marker（`MiniGameInvite`）+ HTTP 对局 API |

---

## 4. 已知坑

| 码/现象 | 处理 |
|---|---|
| 6014 not login | 发消息前 `ensureLoggedIn`；失败重试；勿只信业务 LoginStore |
| 70398 账号超限 | 体验版≈100；跑 `cmd/imcleanup`；或升专业版 |
| UserID 混用 | 禁止裸数字与 `legacy_u_*` 混当同一用户（清理后以 wire 为准） |

---

## 5. 配额与清理

- 工具：`ugb-server/cmd/imcleanup`  
- 保留：`administrator` + ACTIVE 用户的当前 wire  
- 扫描：generation 前缀、历史裸数字、手机号候选等  
- **安全**：勿删 keep 集合；先 diagnose 再删  

---

## 6. 配置键（无值）

`TENCENT_IM_SDK_APP_ID` `TENCENT_IM_SECRET_KEY` `TENCENT_IM_ADMIN_USER` `TENCENT_IM_USER_SIG_TTL_SECONDS` `TENCENT_IM_CALLBACK_TOKEN` `TENCENT_IM_MESSAGE_ENVELOPE_SECRET` `TENCENT_IM_PRODUCTION_VERIFIED` `DATA_GENERATION`（可选）


## 7. 原消息文本编辑

| 项 | 契约 |
|---|---|
| 接口 | PATCH `/api/conversations/{id}/messages/{messageId}/text`，沿用RequireAuth及data响应；请求`text`、必填`revision`（非负整数，初始0），返回完整ChatMessage，ID为字符串 |
| 授权 | 当前会话成员且原senderId等于当前用户；仅NORMAL/APPROVED/SENT的TEXT，小游戏邀请不允许编辑。无权与不存在均404；非文本/未送达/版本冲突409 |
| 内容 | trim后非空，最多4000 Unicode字符/12000 UTF8字节；严格JSON，拒绝重复/未知字段。与发送共享120次/分钟频控 |
| 原位提交 | 行锁内校验revision并更新原contentJson.text、editedAt、editedRevision；保留其余字段及原ID/客户端ID/SDK ID/发送时间/已读信息。不新增MessageRecord、不发送另一条TIM消息、不增未读数 |
| 并发重试 | 内容相同则返回当前版本，响应丢失可原请求重试；不同内容使用旧revision返回409，不静默覆盖另一端修改。数据库写失败回滚 |
| 双方显示 | 原生聊天用同一消息ID替换内容，双方显示“已编辑”；自己保存后立即更新，接收方使用既有5秒聊天历史同步或重开页面获取最新原记录。会话预览按当前JSON读取。本次不调用腾讯SDK modifyMessage，不声称腾讯云历史正文同步修改或离线推送文案更新 |
| 输入交互 | 仅自己已送达普通文本显示编辑；全部消息删除详情入口/页面。编辑沿用输入框，按钮“保存”；提交中避免重复和误插入媒体，失败保留修改，取消/成功恢复编辑前普通草稿及引用。保存状态与登录代次绑定 |
| 验证 | DONE（本轮服务端与单实体机范围）：隔离MySQL/Redis的chat/im/abuse race、HTTP边界6例、生产部署、7项原生设备回归及真实原位编辑/重进读取通过；消息248保持原ID与30条记录列表。证据docs/14-ui-motion.md§30及PROGRESS；双机同时在线和腾讯云正文修改不在本轮实测范围 |
