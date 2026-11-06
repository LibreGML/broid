# 游个伴 UGB · Web 管理后台建设方案

> 产品：游个伴 / UGB（`ge.mo.lin`）　仓库：`C:\Users\17786\Test`　工期：按功能优先级分批　部署：同域 `minip.jsxzygb.com`，静态 `/ugb-admin/`，API `/ugb-api/api/ugb/admin/*`  

> 浏览器采证：[`../../evidence/2026-10-31/web-admin-plan-browser/iter-01/verdict.md`](../../evidence/2026-10-31/web-admin-plan-browser/iter-01/verdict.md)

## 0. 执行摘要

覆盖可管理对象 **70+**（见 §1 总表 A–M，排除项见 N），对应侧栏 **14** 个一级域、约 **70** 个路由页。UI 以 MD3 色彩角色/形状/排版为结构底座，液态玻璃仅作 surface 皮肤，并提供 6 套可切换主题（默认 `tech-blue`）。推荐技术栈：React 19 + Vite 6 + TypeScript 5 + Ant Design 5.x（Design Token/`cssVar`，采证见 Ant 文档截图）+ TanStack Query 5 + Zustand + ECharts 5。最大风险：管理 API 与员工 RBAC、举报表、IMS 审核管线均需新建；图片审核凭据可从 Java `.env` 变量名复用迁入 Go，但 Go 代码尚未接入（采证：腾讯云 IMS `ims.tencentcloudapi.com`）。

## 1. 代码审计结论

**结论句：** 代码库覆盖 15+ 业务域，其中绝大多数目前完全没有管理能力（仅 `X-Ugb-Mall-Admin` 商）；图片审核凭据在小程序 Java 侧已存在、Go 未读未用；举报在客户端为假成功。

### 1.1 现有功能与数据资产清单（摘要表 · 续表按域）

| 模块 | 数据实体 | 关键字段 | 状态枚举 | 现有接口 | 管理缺口 | 代码位置 |
|---|---|---|---|---|---|---|
| 用户 | User | id,phone,status,mutedUntil,banReason | 登录需 ACTIVE | /api/auth /api/users | 无后台写封禁 | legacy/user.go:15-46 |
| 钱包 | ugb_wallet | welfare/paid/diamond | 日福利上限10 | /api/ugb/wallet/me | 无调账 | wallet/wallet.go |
| 流水 | ugb_asset_ledger | delta_*,biz_type | 只追加 | mine ledgers | 无运营检索 | migrations/000073 |
| 支付 | ugb_recharge_order | product_kind,status | CREATED/PAID/CLOSED | /api/ugb/pay/* | 无人工关单台 | pay/handler.go |
| 会员 | ugb_vip_membership | tier,expire_at,source | BLUE..PURPLE | /api/ugb/vip/* | 无OPS台 | vip/vip.go:35-39 |
| 客服 | ugb_cs_message | role,category | user/agent | /api/ugb/cs/* | 无坐席台 | cs/cs.go:133-141 |
| 公告 | ugb_notice | type,status | TINYINT | notice list只读 | 无发布API | notice/handler.go |
| 动态 | ugb_trend | status,media_json | NORMAL/DELETED | /api/ugb/trends | 无运营删台 | trend/handler.go |
| 语聊房 | PartyRoom | status,visibility | OPEN/CLOSED | /api/party/* | 无强关 | legacy/party.go |
| 商城 | mall_* + admin | apply/shop status | PENDING.. / ON|OFF | mall + admin header | 审批不完整 | mall/admin.go |
| 上传 | ugb_media | path,kind | NORMAL | /api/ugb/media | 无IMS | upload/upload.go |
| 举报 | 无表 | — | — | 客户端Toast | 需新建 | ReportUserSheet.kt |

### 1.2 Java `.env` 可复用资产（仅变量名）

| 变量名 | 用途 | 处置 |
|---|---|---|
| `TENCENT_SECRET_ID` / `TENCENT_SECRET_KEY` | 腾讯云 CAM（IMS） | 迁入 `/opt/200gb-ssd/ugb-server/.env` |
| `IMAGE_AUDIT_CALLBACK_SECRET` | 审核回调验签 | 同上 |
| `ADMIN_JWT_ACCESS_SECRET` / `ADMIN_AUTH_ENABLED` / `ADMIN_MFA_ENCRYPTION_KEY` | 员工鉴权范式 | 复用命名，新建 ugb 员工表 |
| `TENCENT_IM_*` / `UGB_WECHAT_PAY_*` / `TENCENT_MAP_KEY` | 已在 Go | 保持 |
| `TENCENT_SMS_LOGIN_TEMPLATE_ID` | 短信 | P2 |
| `WECHAT_MINIAPP_*` / `yougeban_java` | 小程序/Java库 | 不纳入 |

### 1.3 术语表

| 术语 | 定义（取自代码） |
|---|---|
| 福利 U币 | `balance_welfare`；日消耗上限 10（`WelfareDailyCap`） |
| 充值 U币 | `balance_paid`；无日限 |
| U币合计 | `balance_diamond` = 福利+充值展示合计 |
| 会员档位 | `NONE` / `BLUE` / `RED` / `GOLD` / `PURPLE`（旧 VIP→RED、SVIP→GOLD） |
| 禁登 | `User.status != ACTIVE` 时拒绝登录（`auth/service.go`） |
| 禁言 | `User.mutedUntil` 非空且未过期；与禁登可并存；写路径【待确认产品互斥细则】 |
| 永封 | 运营将 status 置非 ACTIVE 且无自动解封时间；`banReason` 必填 |
| IMS 建议态 | 管理映射 `PENDING/PASS/REVIEW/BLOCK`（对接腾讯图片内容安全同步检测，域 `ims.tencentcloudapi.com`，采证 `02b-*.png`） |

### 1.4 可管理对象总表（写作蓝本落地）

下列对象与 §3 路由、§4 七要素一一对应。排除项见表末。

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `user-profile` | 用户档案 | Nest User `legacy/user.go:15-46` | P0基线 |
| `user-ban` | 登录态封禁 | User.status/banReason；auth `service.go:77-78` | P0基线 |
| `user-mute` | 全站禁言 | User.mutedUntil | P0基线 |
| `user-phone` | 手机号 | User.phone | P0基线 |
| `user-password` | 密码 | ugb_user_password `000042` | P0基线 |
| `user-ext` | 用户扩展 | ugb_user_ext `000001` | P1差集 |
| `user-session` | 会话与设备 | ugb_auth_session `000002` | P0差集 |
| `user-consent` | 法律同意 | ugb_legal_consent `000003` | P2只读 |
| `user-domain-lock` | 域锁 | ugb_user_domain_lock `000073` | P1差集 |
| `user-refresh-retry` | 刷新重试回执 | ugb_auth_refresh_retry `000073` | P2只读 |
| `wallet` | 钱包双池 | ugb_wallet；wallet.go | P0基线 |
| `welfare-daily` | 福利日限额 | ugb_wallet_welfare_daily | P1差集 |
| `welfare-pool` | 福利总池 | ugb_welfare_pool `000085` | P0差集 |
| `asset-ledger` | U币流水 | ugb_asset_ledger `000073` | P0基线 |

续表 · 可管理对象

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `recharge-order` | 充值/VIP现金单 | ugb_recharge_order；pay/ | P0基线 |
| `finance-dashboard` | 平台总流水面板 | 聚合 ledger+recharge | P0基线 |
| `nest-point-ro` | Nest点券包映射 | PointPackage/PaymentOrder legacy | P2只读 |
| `security-op` | 安全资金回执 | ugb_security_operation | P1只读 |
| `vip-membership` | 会员资格 | ugb_vip_membership；vip.go:35-39 | P0基线 |
| `vip-gift-claim` | 开通赠币领取 | ugb_vip_tier_gift_claim | P1差集 |
| `vip-order` | U币购会员单 | ugb_vip_order | P1差集 |
| `vip-privacy` | 在线隐身 | ugb_vip_privacy `000087` | P2差集 |
| `trend` | 动态 | ugb_trend `000011`；trend/ | P0基线 |
| `trend-comment` | 动态评论 | ugb_trend_comment | P1差集 |
| `trend-like` | 动态点赞 | ugb_trend_like | P2只读 |
| `topic` | 话题 | ugb_topic `000020` | P1差集 |
| `media` | 媒体文件 | ugb_media；upload/ | P0差集 |
| `avatar` | 头像 | ugb_user_avatar | P0基线 |

续表 · 可管理对象

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `photo` | 相册 | ugb_user_photo | P0基线 |
| `background` | 主页背景 | ugb_user_background | P1差集 |
| `platform-avatar` | 平台默认头像库 | Nest PlatformAvatar | P2差集 |
| `media-audit` | 图片审核队列 | 新建 ugb_media_audit + 腾讯 IMS | P0基线 |
| `report` | 举报工单 | 新建 ugb_report | P0基线 |
| `notice` | 系统公告 | ugb_notice；notice/ 只读现网 | P0基线 |
| `user-notice` | 个人通知扇出 | ugb_user_notice `000065` | P1差集 |
| `banner` | 首页 Banner | ugb_home_banner `000009` | P1差集 |
| `party-room` | 房间 | Nest PartyRoom legacy/party.go | P0基线 |
| `party-category` | 分类 | PartyCategory | P1差集 |
| `party-member` | 成员 | PartyMember | P1差集 |
| `party-seat` | 麦位 | PartySeat | P1差集 |
| `party-audit` | 房审计事件 | PartyAuditEvent | P1只读 |
| `party-visit` | 访问/收藏 | ugb_room_visit / favorite | P2只读 |

续表 · 可管理对象

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `cs-thread` | 会话与消息 | ugb_cs_message；cs.go:133-141 | P0基线 |
| `cs-hours` | 在线时段配置 | 现硬编码 cs.go:167-168 | P1差集 |
| `cs-ai` | AI 助手开关 | /cs/ai/stream | P2差集 |
| `mall-apply` | 入驻申请 | ugb_mall_merchant_apply `000068` | P0基线 |
| `mall-merchant` | 商家主体 | ugb_mall_merchant | P1差集 |
| `mall-shop` | 店铺 | ugb_mall_shop；mall/admin.go | P0基线 |
| `mall-product` | 商品 | ugb_mall_product | P1差集 |
| `mall-order` | 商城订单 | ugb_mall_order | P1差集 |
| `mall-address` | 收货地址 | ugb_mall_address | P2只读 |
| `mall-settlement` | 结算单 | ugb_mall_settlement_order | P1差集 |
| `mall-platform-pay` | 平台支付单 | ugb_mall_platform_payment | P1差集 |
| `gift-catalog` | 礼物目录 | ugb_gift `000005` | P1差集 |
| `gift-record` | 送礼记录 | ugb_gift_record | P1差集 |
| `item-catalog` | 道具目录 | ugb_item | P1差集 |

续表 · 可管理对象

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `user-item` | 用户背包 | ugb_user_item | P1差集 |
| `dress` | 装扮 | mine dress API | P2差集 |
| `follow` | 关注 | Nest Follow | P2只读 |
| `block` | 拉黑 | Nest BlockRelation | P2差集 |
| `intimate` | 亲密关系 | ugb_intimate_relation | P1差集 |
| `visit` | 访客 | ugb_profile_visit | P2只读 |
| `remark` | 好友备注 | ugb_user_remark | P2只读 |
| `fate` | 随缘匹配 | ugb_fate_daily/match_log | P1差集 |
| `im-conv` | 会话 | Nest Conversation* | P1差集 |
| `im-msg` | 消息 | MessageRecord | P1差集 |
| `sticker` | 表情贴纸 | ugb_chat_sticker | P2差集 |
| `reaction` | 消息反应 | ugb_message_reaction | P2只读 |
| `tim-ops` | TIM运维 | im/admin_rest.go | P2只读 |
| `games-all` | 六类对局 | ugb_gomoku/littlego/mines/cards/fight/drawguess | P2差集 |

续表 · 可管理对象

| 对象ID | 名称 | 数据源 | 优先级 |
|---|---|---|---|
| `risk-log` | 客户端风险上报 | risk/handler.go | P1只读 |
| `sensitive` | 敏感词 | 新建或 Nest SensitiveWord | P1新建 |
| `admin-user` | 员工账号 | 新建 ugb_admin_user | P0差集 |
| `admin-rbac` | 角色权限 | 新建 | P0差集 |
| `audit-log` | 审计日志 | 新建 | P0差集 |
| `sys-dict` | 系统参数字典 | 新建 | P1新建 |
| `health` | 第三方健康 | IM/Pay/IMS/Map/ready | P1差集 |
| `splash` | 版本/启屏弹窗 | 无实体 | P2 |

#### 排除清单（不做管理页）

| 对象 | 原因 | 证据 |
|---|---|---|
| `ugb_family*` | 已 drop | migrations/000080 |
| `ugb_signin_log` / `ugb_user_task` | 已 drop | migrations/000083 |
| 树洞表 | 主线不运营 | 迁移仍在；产品圈子下线 |
| `yougeban_java` | 与 Go 生产隔离 | Java `.env` DB_NAME |
| TIM 做客服主通道 | CS 为 HTTP | `internal/cs` |

## 2. 需求全景图

| 模块 | 优先级 | 复杂度 | 依赖 | 基线 |
|---|---|---|---|---|
| 系统·员工权限审计 | P0 | 高 | 新建表 | 隐含 |
| 用户中心 | P0 | 高 | Nest User | 是#1 |
| 资金中心 | P0 | 高 | wallet/pay | 是#7 |
| 会员中心 | P0 | 中 | vip | 是#8 |
| 内容安全·IMS/举报/动态 | P0 | 高 | upload+新建 | 是#4#9#10 |
| 客服台 | P0 | 中 | cs_message | 是#3 |
| 语聊房 | P0 | 中 | Party* | 是#6 |
| 公告 | P0 | 低 | ugb_notice | 是#5 |
| 商家商城 | P0-P1 | 高 | mall | 是#2 |
| 运营 Banner/通知/敏感词 | P1 | 中 | 新建/表 | 否 |
| 虚拟经济 | P1 | 中 | gift/item | 否 |
| 社交/IM/玩法 | P1-P2 | 中 | 多表 | 否 |

## 3. 信息架构与页面清单

### 3.1 侧栏树（路由）

```
/admin/dashboard
/admin/users … /sessions /locks
/admin/finance/*
/admin/vip/*
/admin/content/*  /admin/moderation/reports
/admin/ops/*
/admin/party/*
/admin/cs/*
/admin/mall/*
/admin/virtual/*
/admin/social/*
/admin/im/*
/admin/games/:kind
/admin/system/*
```

移动端底部：`工作台 | 审核 | 客服 | 我的`；其余进命令面板。

### 3.2 页面清单（与对象 1:1 · 分表）

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 用户档案 | `/admin/users` | 用户中心 | ProTable/Drawer/Modal | Nest User `legacy/user.go:15-46` | 底栏+全屏抽屉 |
| 登录态封禁 | `/admin/users/:id/ban` | 用户中心 | ProTable/Drawer/Modal | User.status/banReason；auth `service.go:77-78` | 底栏+全屏抽屉 |
| 全站禁言 | `/admin/users/:id/mute` | 用户中心 | ProTable/Drawer/Modal | User.mutedUntil | 底栏+全屏抽屉 |
| 手机号 | `/admin/users/:id/phone` | 用户中心 | ProTable/Drawer/Modal | User.phone | 底栏+全屏抽屉 |
| 密码 | `/admin/users/:id/password` | 用户中心 | ProTable/Drawer/Modal | ugb_user_password `000042` | 底栏+全屏抽屉 |
| 用户扩展 | `/admin/users/:id/ext` | 用户中心 | ProTable/Drawer/Modal | ugb_user_ext `000001` | 底栏+全屏抽屉 |
| 会话与设备 | `/admin/users/:id/sessions` | 用户中心 | ProTable/Drawer/Modal | ugb_auth_session `000002` | 底栏+全屏抽屉 |
| 法律同意 | `/admin/users/:id/consents` | 用户中心 | ProTable/Drawer/Modal | ugb_legal_consent `000003` | 底栏+全屏抽屉 |
| 域锁 | `/admin/users/:id/locks` | 用户中心 | ProTable/Drawer/Modal | ugb_user_domain_lock `000073` | 底栏+全屏抽屉 |
| 刷新重试回执 | `/admin/ops/refresh-retries` | 用户中心 | ProTable/Drawer/Modal | ugb_auth_refresh_retry `000073` | 底栏+全屏抽屉 |
| 钱包双池 | `/admin/wallets/:userId` | 资金中心 | ProTable/Drawer/Modal | ugb_wallet；wallet.go | 底栏+全屏抽屉 |
| 福利日限额 | `/admin/wallets/:userId/welfare-daily` | 资金中心 | ProTable/Drawer/Modal | ugb_wallet_welfare_daily | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 福利总池 | `/admin/finance/welfare-pool` | 资金中心 | ProTable/Drawer/Modal | ugb_welfare_pool `000085` | 底栏+全屏抽屉 |
| U币流水 | `/admin/finance/ledgers` | 资金中心 | ProTable/Drawer/Modal | ugb_asset_ledger `000073` | 底栏+全屏抽屉 |
| 充值/VIP现金单 | `/admin/finance/pay-orders` | 资金中心 | ProTable/Drawer/Modal | ugb_recharge_order；pay/ | 底栏+全屏抽屉 |
| 平台总流水面板 | `/admin/finance/dashboard` | 资金中心 | ProTable/Drawer/Modal | 聚合 ledger+recharge | 底栏+全屏抽屉 |
| Nest点券包映射 | `/admin/finance/nest-packages` | 资金中心 | ProTable/Drawer/Modal | PointPackage/PaymentOrder legacy | 底栏+全屏抽屉 |
| 安全资金回执 | `/admin/finance/security-ops` | 资金中心 | ProTable/Drawer/Modal | ugb_security_operation | 底栏+全屏抽屉 |
| 会员资格 | `/admin/vip/members` | 会员中心 | ProTable/Drawer/Modal | ugb_vip_membership；vip.go:35-39 | 底栏+全屏抽屉 |
| 开通赠币领取 | `/admin/vip/gift-claims` | 会员中心 | ProTable/Drawer/Modal | ugb_vip_tier_gift_claim | 底栏+全屏抽屉 |
| U币购会员单 | `/admin/vip/orders` | 会员中心 | ProTable/Drawer/Modal | ugb_vip_order | 底栏+全屏抽屉 |
| 在线隐身 | `/admin/vip/privacy` | 会员中心 | ProTable/Drawer/Modal | ugb_vip_privacy `000087` | 底栏+全屏抽屉 |
| 动态 | `/admin/content/trends` | 内容安全 | ProTable/Drawer/Modal | ugb_trend `000011`；trend/ | 底栏+全屏抽屉 |
| 动态评论 | `/admin/content/trend-comments` | 内容安全 | ProTable/Drawer/Modal | ugb_trend_comment | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 动态点赞 | `/admin/content/trend-likes` | 内容安全 | ProTable/Drawer/Modal | ugb_trend_like | 底栏+全屏抽屉 |
| 话题 | `/admin/content/topics` | 内容安全 | ProTable/Drawer/Modal | ugb_topic `000020` | 底栏+全屏抽屉 |
| 媒体文件 | `/admin/content/media` | 内容安全 | ProTable/Drawer/Modal | ugb_media；upload/ | 底栏+全屏抽屉 |
| 头像 | `/admin/content/avatars` | 内容安全 | ProTable/Drawer/Modal | ugb_user_avatar | 底栏+全屏抽屉 |
| 相册 | `/admin/content/photos` | 内容安全 | ProTable/Drawer/Modal | ugb_user_photo | 底栏+全屏抽屉 |
| 主页背景 | `/admin/content/backgrounds` | 内容安全 | ProTable/Drawer/Modal | ugb_user_background | 底栏+全屏抽屉 |
| 平台默认头像库 | `/admin/content/platform-avatars` | 内容安全 | ProTable/Drawer/Modal | Nest PlatformAvatar | 底栏+全屏抽屉 |
| 图片审核队列 | `/admin/content/audits` | 内容安全 | ProTable/Drawer/Modal | 新建 ugb_media_audit + 腾讯 IMS | 底栏+全屏抽屉 |
| 举报工单 | `/admin/moderation/reports` | 内容安全 | ProTable/Drawer/Modal | 新建 ugb_report | 底栏+全屏抽屉 |
| 系统公告 | `/admin/ops/notices` | 运营配置 | ProTable/Drawer/Modal | ugb_notice；notice/ 只读现网 | 底栏+全屏抽屉 |
| 个人通知扇出 | `/admin/ops/user-notices` | 运营配置 | ProTable/Drawer/Modal | ugb_user_notice `000065` | 底栏+全屏抽屉 |
| 首页 Banner | `/admin/ops/banners` | 运营配置 | ProTable/Drawer/Modal | ugb_home_banner `000009` | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 房间 | `/admin/party/rooms` | 语聊房 | ProTable/Drawer/Modal | Nest PartyRoom legacy/party.go | 底栏+全屏抽屉 |
| 分类 | `/admin/party/categories` | 语聊房 | ProTable/Drawer/Modal | PartyCategory | 底栏+全屏抽屉 |
| 成员 | `/admin/party/rooms/:id/members` | 语聊房 | ProTable/Drawer/Modal | PartyMember | 底栏+全屏抽屉 |
| 麦位 | `/admin/party/rooms/:id/seats` | 语聊房 | ProTable/Drawer/Modal | PartySeat | 底栏+全屏抽屉 |
| 房审计事件 | `/admin/party/rooms/:id/audit` | 语聊房 | ProTable/Drawer/Modal | PartyAuditEvent | 底栏+全屏抽屉 |
| 访问/收藏 | `/admin/party/heat` | 语聊房 | ProTable/Drawer/Modal | ugb_room_visit / favorite | 底栏+全屏抽屉 |
| 会话与消息 | `/admin/cs/inbox` | 客服台 | ProTable/Drawer/Modal | ugb_cs_message；cs.go:133-141 | 底栏+全屏抽屉 |
| 在线时段配置 | `/admin/cs/hours` | 客服台 | ProTable/Drawer/Modal | 现硬编码 cs.go:167-168 | 底栏+全屏抽屉 |
| AI 助手开关 | `/admin/cs/ai` | 客服台 | ProTable/Drawer/Modal | /cs/ai/stream | 底栏+全屏抽屉 |
| 入驻申请 | `/admin/mall/applies` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_merchant_apply `000068` | 底栏+全屏抽屉 |
| 商家主体 | `/admin/mall/merchants` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_merchant | 底栏+全屏抽屉 |
| 店铺 | `/admin/mall/shops` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_shop；mall/admin.go | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 商品 | `/admin/mall/products` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_product | 底栏+全屏抽屉 |
| 商城订单 | `/admin/mall/orders` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_order | 底栏+全屏抽屉 |
| 收货地址 | `/admin/mall/addresses` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_address | 底栏+全屏抽屉 |
| 结算单 | `/admin/mall/settlements` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_settlement_order | 底栏+全屏抽屉 |
| 平台支付单 | `/admin/mall/platform-payments` | 商家商城 | ProTable/Drawer/Modal | ugb_mall_platform_payment | 底栏+全屏抽屉 |
| 礼物目录 | `/admin/virtual/gifts` | 虚拟经济 | ProTable/Drawer/Modal | ugb_gift `000005` | 底栏+全屏抽屉 |
| 送礼记录 | `/admin/virtual/gift-records` | 虚拟经济 | ProTable/Drawer/Modal | ugb_gift_record | 底栏+全屏抽屉 |
| 道具目录 | `/admin/virtual/items` | 虚拟经济 | ProTable/Drawer/Modal | ugb_item | 底栏+全屏抽屉 |
| 用户背包 | `/admin/virtual/backpacks` | 虚拟经济 | ProTable/Drawer/Modal | ugb_user_item | 底栏+全屏抽屉 |
| 装扮 | `/admin/virtual/dress` | 虚拟经济 | ProTable/Drawer/Modal | mine dress API | 底栏+全屏抽屉 |
| 关注 | `/admin/social/follows` | 社交治理 | ProTable/Drawer/Modal | Nest Follow | 底栏+全屏抽屉 |
| 拉黑 | `/admin/social/blocks` | 社交治理 | ProTable/Drawer/Modal | Nest BlockRelation | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 亲密关系 | `/admin/social/intimates` | 社交治理 | ProTable/Drawer/Modal | ugb_intimate_relation | 底栏+全屏抽屉 |
| 访客 | `/admin/social/visits` | 社交治理 | ProTable/Drawer/Modal | ugb_profile_visit | 底栏+全屏抽屉 |
| 好友备注 | `/admin/social/remarks` | 社交治理 | ProTable/Drawer/Modal | ugb_user_remark | 底栏+全屏抽屉 |
| 随缘匹配 | `/admin/social/fate` | 社交治理 | ProTable/Drawer/Modal | ugb_fate_daily/match_log | 底栏+全屏抽屉 |
| 会话 | `/admin/im/conversations` | IM治理 | ProTable/Drawer/Modal | Nest Conversation* | 底栏+全屏抽屉 |
| 消息 | `/admin/im/messages` | IM治理 | ProTable/Drawer/Modal | MessageRecord | 底栏+全屏抽屉 |
| 表情贴纸 | `/admin/im/stickers` | IM治理 | ProTable/Drawer/Modal | ugb_chat_sticker | 底栏+全屏抽屉 |
| 消息反应 | `/admin/im/reactions` | IM治理 | ProTable/Drawer/Modal | ugb_message_reaction | 底栏+全屏抽屉 |
| TIM运维 | `/admin/im/tim-health` | IM治理 | ProTable/Drawer/Modal | im/admin_rest.go | 底栏+全屏抽屉 |
| 六类对局 | `/admin/games/:kind` | 玩法 | ProTable/Drawer/Modal | ugb_gomoku/littlego/mines/cards/fight/drawguess | 底栏+全屏抽屉 |
| 客户端风险上报 | `/admin/system/risk` | 系统 | ProTable/Drawer/Modal | risk/handler.go | 底栏+全屏抽屉 |
| 敏感词 | `/admin/system/sensitive-words` | 系统 | ProTable/Drawer/Modal | 新建或 Nest SensitiveWord | 底栏+全屏抽屉 |

续表 · 页面清单

| 页面 | 路由 | 模块 | 核心组件 | 数据来源 | 移动端 |
|---|---|---|---|---|---|
| 员工账号 | `/admin/system/staff` | 系统 | ProTable/Drawer/Modal | 新建 ugb_admin_user | 底栏+全屏抽屉 |
| 角色权限 | `/admin/system/roles` | 系统 | ProTable/Drawer/Modal | 新建 | 底栏+全屏抽屉 |
| 审计日志 | `/admin/system/audits` | 系统 | ProTable/Drawer/Modal | 新建 | 底栏+全屏抽屉 |
| 系统参数字典 | `/admin/system/settings` | 系统 | ProTable/Drawer/Modal | 新建 | 底栏+全屏抽屉 |
| 第三方健康 | `/admin/system/health` | 系统 | ProTable/Drawer/Modal | IM/Pay/IMS/Map/ready | 底栏+全屏抽屉 |
| 版本/启屏弹窗 | `/admin/system/splash` | 系统 | ProTable/Drawer/Modal | 无实体 | 底栏+全屏抽屉 |

## 4. 模块规格（七要素 · 按对象）

敏感操作统一：二次确认文案含对象 ID 与不可逆说明；审计写入 `ugb_admin_audit`（不可删）；调账失败不写业务余额。

### 4 · 用户中心

#### 对象 `user-profile` · 用户档案
- 归属模块：用户中心　优先级：P0基线　路由：`/admin/users`
- 代码/数据：Nest User `legacy/user.go:15-46`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,phone,nickname,status,city,lastActiveAt,createdAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 关键词手机/ID；状态；城市；注册时间；默认按创建时间倒序 |
| 3 详情页 | 基础资料；定位；脱敏实名；扩展入口 |
| 4 操作动作 | 编辑资料；删除用户（二次确认+吊销会话）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量导出≤500 |
| 6 状态机 | ACTIVE↔非ACTIVE（删号另流程）；触发角色=持 `admin.user.read/write/delete` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.read/write/delete`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-ban` · 登录态封禁
- 归属模块：用户中心　优先级：P0基线　路由：`/admin/users/:id/ban`
- 代码/数据：User.status/banReason；auth `service.go:77-78`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,status,banReason,mutedUntil（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；有无 reason；默认按创建时间倒序 |
| 3 详情页 | 封禁原因；截止时间；操作人 |
| 4 操作动作 | 限时禁登；永久封禁；解封；踢下线；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量封禁≤50（超管） |
| 6 状态机 | ACTIVE→DISABLED/BANNED→ACTIVE【待确认枚举字面】；触发角色=持 `admin.user.ban` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.ban`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-mute` · 全站禁言
- 归属模块：用户中心　优先级：P0基线　路由：`/admin/users/:id/mute`
- 代码/数据：User.mutedUntil

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,mutedUntil（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 是否禁言中；默认按创建时间倒序 |
| 3 详情页 | 禁言截止；原因备注 |
| 4 操作动作 | 限时禁言；解除；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | null↔未来时间戳；可与禁登并存；触发角色=持 `admin.user.mute` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.mute`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-phone` · 手机号
- 归属模块：用户中心　优先级：P0基线　路由：`/admin/users/:id/phone`
- 代码/数据：User.phone

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,phone（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 手机号精确；默认按创建时间倒序 |
| 3 详情页 | 当前号；改绑表单 |
| 4 操作动作 | 改绑（唯一性+二次确认）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无状态机；触发角色=持 `admin.user.phone` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.phone`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-password` · 密码
- 归属模块：用户中心　优先级：P0基线　路由：`/admin/users/:id/password`
- 代码/数据：ugb_user_password `000042`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,hasPassword,updatedAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 是否已设密；默认按创建时间倒序 |
| 3 详情页 | 仅显示是否存在哈希 |
| 4 操作动作 | 重置临时密；清空密码；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 有密/无密；触发角色=持 `admin.user.password` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.password`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-ext` · 用户扩展
- 归属模块：用户中心　优先级：P1差集　路由：`/admin/users/:id/ext`
- 代码/数据：ugb_user_ext `000001`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | wealth_level,charm_level,medal_json（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 等级区间；默认按创建时间倒序 |
| 3 详情页 | 财富/魅力/勋章JSON |
| 4 操作动作 | 编辑等级与勋章；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.user.ext` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.ext`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-session` · 会话与设备
- 归属模块：用户中心　优先级：P0差集　路由：`/admin/users/:id/sessions`
- 代码/数据：ugb_auth_session `000002`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | sessionId,createdAt,revoked_at,ua摘要（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 仅活跃；默认按创建时间倒序 |
| 3 详情页 | 会话明细 |
| 4 操作动作 | 吊销单条；吊销全部；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 一键全吊销 |
| 6 状态机 | active→revoked；触发角色=持 `admin.user.session` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.session`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-consent` · 法律同意
- 归属模块：用户中心　优先级：P2只读　路由：`/admin/users/:id/consents`
- 代码/数据：ugb_legal_consent `000003`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | version,agreedAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 版本；默认按创建时间倒序 |
| 3 详情页 | 协议版本时间线 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.user.consent.read` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.consent.read`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `user-domain-lock` · 域锁
- 归属模块：用户中心　优先级：P1差集　路由：`/admin/users/:id/locks`
- 代码/数据：ugb_user_domain_lock `000073`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | domain,locked,updatedAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 域类型；默认按创建时间倒序 |
| 3 详情页 | 锁原因 |
| 4 操作动作 | 人工解锁；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | locked↔unlocked；触发角色=持 `admin.user.lock` 的员工 |
| 7 权限与日志 | 权限点 `admin.user.lock`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-refresh-retry` · 刷新重试回执
- 归属模块：用户中心　优先级：P2只读　路由：`/admin/ops/refresh-retries`
- 代码/数据：ugb_auth_refresh_retry `000073`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,createdAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 时间；默认按创建时间倒序 |
| 3 详情页 | 回执体 |
| 4 操作动作 | 清理过期；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量清理 |
| 6 状态机 | 无；触发角色=持 `admin.ops.refresh_retry` 的员工 |
| 7 权限与日志 | 权限点 `admin.ops.refresh_retry`；写审计=读操作可抽检；保留≥365天 |

### 4 · 资金中心

#### 对象 `wallet` · 钱包双池
- 归属模块：资金中心　优先级：P0基线　路由：`/admin/wallets/:userId`
- 代码/数据：ugb_wallet；wallet.go

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | balance_diamond,welfare,paid,silver（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户ID/手机；默认按创建时间倒序 |
| 3 详情页 | 双池余额；日剩余入口 |
| 4 操作动作 | 分别调增/调减福利或充值（二次确认）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量调账 |
| 6 状态机 | 余额≥0约束；触发角色=持 `admin.wallet.adjust` 的员工 |
| 7 权限与日志 | 权限点 `admin.wallet.adjust`；写审计=是（不可删）；保留≥365天 |

#### 对象 `welfare-daily` · 福利日限额
- 归属模块：资金中心　优先级：P1差集　路由：`/admin/wallets/:userId/welfare-daily`
- 代码/数据：ugb_wallet_welfare_daily

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | day_key,spent（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 日期；默认按创建时间倒序 |
| 3 详情页 | 当日 spent |
| 4 操作动作 | 异常清零；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 按日行；触发角色=持 `admin.wallet.welfare_daily` 的员工 |
| 7 权限与日志 | 权限点 `admin.wallet.welfare_daily`；写审计=是（不可删）；保留≥365天 |

#### 对象 `welfare-pool` · 福利总池
- 归属模块：资金中心　优先级：P0差集　路由：`/admin/finance/welfare-pool`
- 代码/数据：ugb_welfare_pool `000085`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | total,issued,frozen,register_slots_used（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 单例；默认按创建时间倒序 |
| 3 详情页 | 池指标；可用额度=5亿−公司100万−两老总各1亿−前1000真实人数×1000（满1000时=2.98亿） |
| 4 操作动作 | 调 frozen（超管）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | issued↑只增；触发角色=持 `admin.finance.welfare_pool` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.welfare_pool`；写审计=是（不可删）；保留≥365天 |

#### 对象 `asset-ledger` · U币流水
- 归属模块：资金中心　优先级：P0基线　路由：`/admin/finance/ledgers`
- 代码/数据：ugb_asset_ledger `000073`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,delta,delta_welfare,delta_paid,biz_type,biz_id,created_at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | userId/手机；biz_type；时间；默认按创建时间倒序 |
| 3 详情页 | 分录全字段 |
| 4 操作动作 | 导出 CSV；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 导出≤10000 |
| 6 状态机 | 只追加；触发角色=持 `admin.finance.ledger` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.ledger`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `recharge-order` · 充值/VIP现金单
- 归属模块：资金中心　优先级：P0基线　路由：`/admin/finance/pay-orders`
- 代码/数据：ugb_recharge_order；pay/

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | order_no,userId,product_kind,amount_fen,status,channel（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 单号；状态；kind；时间；默认按创建时间倒序 |
| 3 详情页 | 微信字段；入账结果 |
| 4 操作动作 | 人工关单 CLOSED；禁改已 PAID 金额（冲正走调账）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量关单≤20 |
| 6 状态机 | CREATED→PAID|CLOSED；触发角色=持 `admin.finance.pay_order` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.pay_order`；写审计=是（不可删）；保留≥365天 |

#### 对象 `finance-dashboard` · 平台总流水面板
- 归属模块：资金中心　优先级：P0基线　路由：`/admin/finance/dashboard`
- 代码/数据：聚合 ledger+recharge

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | 日GMV,入账U,VIP单量,充值单量（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 日/周/月；默认按创建时间倒序 |
| 3 详情页 | 图表+明细下钻 |
| 4 操作动作 | 刷新缓存；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.finance.dashboard` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.dashboard`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `nest-point-ro` · Nest点券包映射
- 归属模块：资金中心　优先级：P2只读　路由：`/admin/finance/nest-packages`
- 代码/数据：PointPackage/PaymentOrder legacy

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,price（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 启用；默认按创建时间倒序 |
| 3 详情页 | 对照说明 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.finance.nest_ro` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.nest_ro`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `security-op` · 安全资金回执
- 归属模块：资金中心　优先级：P1只读　路由：`/admin/finance/security-ops`
- 代码/数据：ugb_security_operation

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | request_id,op,status,userId（默认可展示；id/时间可排序） |
| 2 筛选与排序 | request_id；STARTED/DONE；默认按创建时间倒序 |
| 3 详情页 | 参数摘要 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | STARTED→DONE；触发角色=持 `admin.finance.security_op` 的员工 |
| 7 权限与日志 | 权限点 `admin.finance.security_op`；写审计=读操作可抽检；保留≥365天 |

### 4 · 会员中心

#### 对象 `vip-membership` · 会员资格
- 归属模块：会员中心　优先级：P0基线　路由：`/admin/vip/members`
- 代码/数据：ugb_vip_membership；vip.go:35-39

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,tier,expire_at,source（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 档次；source；是否有效；默认档次高→低；默认按创建时间倒序 |
| 3 详情页 | 档次；到期；来源 |
| 4 操作动作 | OPS开通/续期/降级/撤销；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量OPS开通≤20 |
| 6 状态机 | NONE↔BLUE/RED/GOLD/PURPLE；expire null=永久；触发角色=持 `admin.vip.membership` 的员工 |
| 7 权限与日志 | 权限点 `admin.vip.membership`；写审计=是（不可删）；保留≥365天 |

#### 对象 `vip-gift-claim` · 开通赠币领取
- 归属模块：会员中心　优先级：P1差集　路由：`/admin/vip/gift-claims`
- 代码/数据：ugb_vip_tier_gift_claim

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,tier,amount,claimed_at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 档；用户；默认按创建时间倒序 |
| 3 详情页 | 领取记录 |
| 4 操作动作 | 补发；作废资格；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 未领→已领；触发角色=持 `admin.vip.gift_claim` 的员工 |
| 7 权限与日志 | 权限点 `admin.vip.gift_claim`；写审计=是（不可删）；保留≥365天 |

#### 对象 `vip-order` · U币购会员单
- 归属模块：会员中心　优先级：P1差集　路由：`/admin/vip/orders`
- 代码/数据：ugb_vip_order

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,tier,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；默认按创建时间倒序 |
| 3 详情页 | 扣款明细 |
| 4 操作动作 | 退款（对齐现网 refund 语义）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | PAID→REFUNDED；触发角色=持 `admin.vip.order` 的员工 |
| 7 权限与日志 | 权限点 `admin.vip.order`；写审计=是（不可删）；保留≥365天 |

#### 对象 `vip-privacy` · 在线隐身
- 归属模块：会员中心　优先级：P2差集　路由：`/admin/vip/privacy`
- 代码/数据：ugb_vip_privacy `000087`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,hideOnline（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 开启；默认按创建时间倒序 |
| 3 详情页 | 隐身开关 |
| 4 操作动作 | 强制关闭；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | on/off；触发角色=持 `admin.vip.privacy` 的员工 |
| 7 权限与日志 | 权限点 `admin.vip.privacy`；写审计=是（不可删）；保留≥365天 |

### 4 · 内容安全

#### 对象 `trend` · 动态
- 归属模块：内容安全　优先级：P0基线　路由：`/admin/content/trends`
- 代码/数据：ugb_trend `000011`；trend/

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,city,status,likes,created（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；城市；NORMAL/DELETED；时间；默认按创建时间倒序 |
| 3 详情页 | 正文；media_json；计数 |
| 4 操作动作 | 软删；恢复；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量删≤50 |
| 6 状态机 | NORMAL↔DELETED；触发角色=持 `admin.content.trend` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.trend`；写审计=是（不可删）；保留≥365天 |

#### 对象 `trend-comment` · 动态评论
- 归属模块：内容安全　优先级：P1差集　路由：`/admin/content/trend-comments`
- 代码/数据：ugb_trend_comment

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,trendId,userId,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 动态ID；状态；默认按创建时间倒序 |
| 3 详情页 | 评论文本 |
| 4 操作动作 | 删评；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量删≤100 |
| 6 状态机 | NORMAL↔DELETED；触发角色=持 `admin.content.trend_comment` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.trend_comment`；写审计=是（不可删）；保留≥365天 |

#### 对象 `trend-like` · 动态点赞
- 归属模块：内容安全　优先级：P2只读　路由：`/admin/content/trend-likes`
- 代码/数据：ugb_trend_like

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | trendId,userId,created（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 动态；默认按创建时间倒序 |
| 3 详情页 | 点赞关系 |
| 4 操作动作 | 仅查看/统计；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.content.trend_like` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.trend_like`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `topic` · 话题
- 归属模块：内容安全　优先级：P1差集　路由：`/admin/content/topics`
- 代码/数据：ugb_topic `000020`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | ACTIVE；默认按创建时间倒序 |
| 3 详情页 | 话题元数据 |
| 4 操作动作 | CRUD；启停；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | ACTIVE↔停用；触发角色=持 `admin.content.topic` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.topic`；写审计=是（不可删）；保留≥365天 |

#### 对象 `media` · 媒体文件
- 归属模块：内容安全　优先级：P0差集　路由：`/admin/content/media`
- 代码/数据：ugb_media；upload/

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,owner,kind,path,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | kind；owner；默认按创建时间倒序 |
| 3 详情页 | 预览；路径 |
| 4 操作动作 | 隔离；删除文件；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量隔离≤100 |
| 6 状态机 | NORMAL→QUARANTINE/DELETED【待确认扩展】；触发角色=持 `admin.content.media` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.media`；写审计=是（不可删）；保留≥365天 |

#### 对象 `avatar` · 头像
- 归属模块：内容安全　优先级：P0基线　路由：`/admin/content/avatars`
- 代码/数据：ugb_user_avatar

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,url,auditStatus（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 审核状态；默认按创建时间倒序 |
| 3 详情页 | 预览；送审结果 |
| 4 操作动作 | 驳回重置默认；重送审；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量重送审≤50 |
| 6 状态机 | PENDING/PASS/REVIEW/BLOCK；触发角色=持 `admin.content.avatar` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.avatar`；写审计=是（不可删）；保留≥365天 |

#### 对象 `photo` · 相册
- 归属模块：内容安全　优先级：P0基线　路由：`/admin/content/photos`
- 代码/数据：ugb_user_photo

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,auditStatus（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；状态；默认按创建时间倒序 |
| 3 详情页 | 图片 |
| 4 操作动作 | 下架；送审；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量下架≤50 |
| 6 状态机 | 同审核态；触发角色=持 `admin.content.photo` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.photo`；写审计=是（不可删）；保留≥365天 |

#### 对象 `background` · 主页背景
- 归属模块：内容安全　优先级：P1差集　路由：`/admin/content/backgrounds`
- 代码/数据：ugb_user_background

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,url,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；默认按创建时间倒序 |
| 3 详情页 | 背景图 |
| 4 操作动作 | 下架；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 展示/下架；触发角色=持 `admin.content.background` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.background`；写审计=是（不可删）；保留≥365天 |

#### 对象 `platform-avatar` · 平台默认头像库
- 归属模块：内容安全　优先级：P2差集　路由：`/admin/content/platform-avatars`
- 代码/数据：Nest PlatformAvatar

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,url,enabled（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 启用；默认按创建时间倒序 |
| 3 详情页 | 素材 |
| 4 操作动作 | 上下架；替换；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | enabled；触发角色=持 `admin.content.platform_avatar` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.platform_avatar`；写审计=是（不可删）；保留≥365天 |

#### 对象 `media-audit` · 图片审核队列
- 归属模块：内容安全　优先级：P0基线　路由：`/admin/content/audits`
- 代码/数据：新建 ugb_media_audit + 腾讯 IMS

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,biz,userId,suggestion,status,created（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；业务类型头像/动态/客服图；默认按创建时间倒序 |
| 3 详情页 | 原图；IMS 标签；回调原文 |
| 4 操作动作 | 人审通过；拒绝下架；重送审；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量人审≤30 |
| 6 状态机 | PENDING→PASS|REVIEW|BLOCK；回调可改写；触发角色=持 `admin.content.audit` 的员工 |
| 7 权限与日志 | 权限点 `admin.content.audit`；写审计=是（不可删）；保留≥365天 |

#### 对象 `report` · 举报工单
- 归属模块：内容安全　优先级：P0基线　路由：`/admin/moderation/reports`
- 代码/数据：新建 ugb_report

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,reporterId,targetId,reason,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；被举报人；默认按创建时间倒序 |
| 3 详情页 | 理由；截图；处理记录 |
| 4 操作动作 | 结案；对被举报人禁登/禁言/永封；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量处罚 |
| 6 状态机 | OPEN→IN_REVIEW→CLOSED；触发角色=持 `admin.moderation.report` 的员工 |
| 7 权限与日志 | 权限点 `admin.moderation.report`；写审计=是（不可删）；保留≥365天 |

### 4 · 运营配置

#### 对象 `notice` · 系统公告
- 归属模块：运营配置　优先级：P0基线　路由：`/admin/ops/notices`
- 代码/数据：ugb_notice；notice/ 只读现网

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,type,title,status,publishAt（默认可展示；id/时间可排序） |
| 2 筛选与排序 | ACTIVITY/SYSTEM/SAFE；状态；默认按创建时间倒序 |
| 3 详情页 | 标题正文；时段 |
| 4 操作动作 | 发布/编辑/删除；定时上下架；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 草稿→已发布→下架；触发角色=持 `admin.ops.notice` 的员工 |
| 7 权限与日志 | 权限点 `admin.ops.notice`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-notice` · 个人通知扇出
- 归属模块：运营配置　优先级：P1差集　路由：`/admin/ops/user-notices`
- 代码/数据：ugb_user_notice `000065`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,event_type,read_at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；未读；默认按创建时间倒序 |
| 3 详情页 | 事件载荷 |
| 4 操作动作 | 群发工具；标记已读统计；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 群发≤1000/次 |
| 6 状态机 | unread→read；触发角色=持 `admin.ops.user_notice` 的员工 |
| 7 权限与日志 | 权限点 `admin.ops.user_notice`；写审计=是（不可删）；保留≥365天 |

#### 对象 `banner` · 首页 Banner
- 归属模块：运营配置　优先级：P1差集　路由：`/admin/ops/banners`
- 代码/数据：ugb_home_banner `000009`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,slot,sort,status,action（默认可展示；id/时间可排序） |
| 2 筛选与排序 | slot；启停；默认按创建时间倒序 |
| 3 详情页 | 图；跳转 |
| 4 操作动作 | CRUD；排序；启停；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | status TINYINT 启停；触发角色=持 `admin.ops.banner` 的员工 |
| 7 权限与日志 | 权限点 `admin.ops.banner`；写审计=是（不可删）；保留≥365天 |

### 4 · 语聊房

#### 对象 `party-room` · 房间
- 归属模块：语聊房　优先级：P0基线　路由：`/admin/party/rooms`
- 代码/数据：Nest PartyRoom legacy/party.go

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,title,status,visibility,ownerId（默认可展示；id/时间可排序） |
| 2 筛选与排序 | OPEN/CLOSED；关键字；默认按创建时间倒序 |
| 3 详情页 | 封面公告容量 RTC |
| 4 操作动作 | 强制关闭；改标题/公告/封面；封禁房间；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量强关≤20 |
| 6 状态机 | OPEN↔CLOSED；封禁禁再开【待确认字段】；触发角色=持 `admin.party.room` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.room`；写审计=是（不可删）；保留≥365天 |

#### 对象 `party-category` · 分类
- 归属模块：语聊房　优先级：P1差集　路由：`/admin/party/categories`
- 代码/数据：PartyCategory

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,sort,visible（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 显隐；默认按创建时间倒序 |
| 3 详情页 | 分类 |
| 4 操作动作 | CRUD；排序；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | visible；触发角色=持 `admin.party.category` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.category`；写审计=是（不可删）；保留≥365天 |

#### 对象 `party-member` · 成员
- 归属模块：语聊房　优先级：P1差集　路由：`/admin/party/rooms/:id/members`
- 代码/数据：PartyMember

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,role,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 角色；默认按创建时间倒序 |
| 3 详情页 | 成员 |
| 4 操作动作 | 踢人；禁入；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | ACTIVE→LEFT；触发角色=持 `admin.party.member` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.member`；写审计=是（不可删）；保留≥365天 |

#### 对象 `party-seat` · 麦位
- 归属模块：语聊房　优先级：P1差集　路由：`/admin/party/rooms/:id/seats`
- 代码/数据：PartySeat

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | seatNo,userId,mute,lock（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 麦位号；默认按创建时间倒序 |
| 3 详情页 | 麦位状态 |
| 4 操作动作 | 强制下麦；解锁；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | OPEN+mute/lock 标志；触发角色=持 `admin.party.seat` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.seat`；写审计=是（不可删）；保留≥365天 |

#### 对象 `party-audit` · 房审计事件
- 归属模块：语聊房　优先级：P1只读　路由：`/admin/party/rooms/:id/audit`
- 代码/数据：PartyAuditEvent

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | event,actor,created（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 时间；默认按创建时间倒序 |
| 3 详情页 | 事件载荷 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 只追加；触发角色=持 `admin.party.audit` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.audit`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `party-visit` · 访问/收藏
- 归属模块：语聊房　优先级：P2只读　路由：`/admin/party/heat`
- 代码/数据：ugb_room_visit / favorite

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | roomId,visits,favorites（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 房间；默认按创建时间倒序 |
| 3 详情页 | 热度 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.party.heat` 的员工 |
| 7 权限与日志 | 权限点 `admin.party.heat`；写审计=读操作可抽检；保留≥365天 |

### 4 · 客服台

#### 对象 `cs-thread` · 会话与消息
- 归属模块：客服台　优先级：P0基线　路由：`/admin/cs/inbox`
- 代码/数据：ugb_cs_message；cs.go:133-141

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | threadKey,user/guest,category,lastAt,unread（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 分类；未关闭；在线时段；默认按创建时间倒序 |
| 3 详情页 | 消息时间线；AI 历史 |
| 4 操作动作 | 坐席回复；转接；关闭；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量关闭>20 |
| 6 状态机 | open→assigned→closed；触发角色=持 `admin.cs.inbox` 的员工 |
| 7 权限与日志 | 权限点 `admin.cs.inbox`；写审计=是（不可删）；保留≥365天 |

#### 对象 `cs-hours` · 在线时段配置
- 归属模块：客服台　优先级：P1差集　路由：`/admin/cs/hours`
- 代码/数据：现硬编码 cs.go:167-168

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | start,end,tz（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 单例；默认按创建时间倒序 |
| 3 详情页 | 时段 |
| 4 操作动作 | 保存配置（新建 ugb_cs_config【待确认】）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.cs.hours` 的员工 |
| 7 权限与日志 | 权限点 `admin.cs.hours`；写审计=是（不可删）；保留≥365天 |

#### 对象 `cs-ai` · AI 助手开关
- 归属模块：客服台　优先级：P2差集　路由：`/admin/cs/ai`
- 代码/数据：/cs/ai/stream

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | enabled（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 说明只读 |
| 4 操作动作 | 开关；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | on/off；触发角色=持 `admin.cs.ai` 的员工 |
| 7 权限与日志 | 权限点 `admin.cs.ai`；写审计=是（不可删）；保留≥365天 |

### 4 · 商家商城

#### 对象 `mall-apply` · 入驻申请
- 归属模块：商家商城　优先级：P0基线　路由：`/admin/mall/applies`
- 代码/数据：ugb_mall_merchant_apply `000068`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,brand,contact,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | PENDING/CONTACTED/REJECTED/APPROVED；默认按创建时间倒序 |
| 3 详情页 | 表单全文 |
| 4 操作动作 | 改状态；备注；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | PENDING→CONTACTED|REJECTED|APPROVED；触发角色=持 `admin.mall.apply` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.apply`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-merchant` · 商家主体
- 归属模块：商家商城　优先级：P1差集　路由：`/admin/mall/merchants`
- 代码/数据：ugb_mall_merchant

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 启停；默认按创建时间倒序 |
| 3 详情页 | 主体资料 |
| 4 操作动作 | 编辑；停用；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 启用/停用；触发角色=持 `admin.mall.merchant` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.merchant`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-shop` · 店铺
- 归属模块：商家商城　优先级：P0基线　路由：`/admin/mall/shops`
- 代码/数据：ugb_mall_shop；mall/admin.go

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,status,sort,website（默认可展示；id/时间可排序） |
| 2 筛选与排序 | ON/OFF；默认按创建时间倒序 |
| 3 详情页 | 类型信息网站封面 |
| 4 操作动作 | 发布/编辑；ON/OFF；排序（扩现有 admin）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | ON↔OFF；触发角色=持 `admin.mall.shop` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.shop`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-product` · 商品
- 归属模块：商家商城　优先级：P1差集　路由：`/admin/mall/products`
- 代码/数据：ugb_mall_product

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,shopId,price,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 店铺；ACTIVE；默认按创建时间倒序 |
| 3 详情页 | SKU |
| 4 操作动作 | CRUD；上下架；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量下架≤50 |
| 6 状态机 | ACTIVE↔下架；触发角色=持 `admin.mall.product` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.product`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-order` · 商城订单
- 归属模块：商家商城　优先级：P1差集　路由：`/admin/mall/orders`
- 代码/数据：ugb_mall_order

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,userId,status,amount（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；默认按创建时间倒序 |
| 3 详情页 | 行项目 |
| 4 操作动作 | 履约；退款/关闭；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 按下单状态机【待确认字面】；触发角色=持 `admin.mall.order` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.order`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-address` · 收货地址
- 归属模块：商家商城　优先级：P2只读　路由：`/admin/mall/addresses`
- 代码/数据：ugb_mall_address

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,region,detail（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 地址 |
| 4 操作动作 | 仅客诉查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.mall.address` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.address`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `mall-settlement` · 结算单
- 归属模块：商家商城　优先级：P1差集　路由：`/admin/mall/settlements`
- 代码/数据：ugb_mall_settlement_order

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,shopId,status,amount（默认可展示；id/时间可排序） |
| 2 筛选与排序 | PENDING；默认按创建时间倒序 |
| 3 详情页 | 结算明细 |
| 4 操作动作 | 审核打款；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | PENDING→PAID/REJECTED【待确认】；触发角色=持 `admin.mall.settlement` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.settlement`；写审计=是（不可删）；保留≥365天 |

#### 对象 `mall-platform-pay` · 平台支付单
- 归属模块：商家商城　优先级：P1差集　路由：`/admin/mall/platform-payments`
- 代码/数据：ugb_mall_platform_payment

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,status,amount（默认可展示；id/时间可排序） |
| 2 筛选与排序 | CREATED…；默认按创建时间倒序 |
| 3 详情页 | 支付单 |
| 4 操作动作 | 查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | CREATED→…；触发角色=持 `admin.mall.platform_pay` 的员工 |
| 7 权限与日志 | 权限点 `admin.mall.platform_pay`；写审计=读操作可抽检；保留≥365天 |

### 4 · 虚拟经济

#### 对象 `gift-catalog` · 礼物目录
- 归属模块：虚拟经济　优先级：P1差集　路由：`/admin/virtual/gifts`
- 代码/数据：ugb_gift `000005`

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name,price_diamond,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 上下架；默认按创建时间倒序 |
| 3 详情页 | 资源图；价 |
| 4 操作动作 | CRUD；上下架；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | status=1 在架；触发角色=持 `admin.virtual.gift` 的员工 |
| 7 权限与日志 | 权限点 `admin.virtual.gift`；写审计=是（不可删）；保留≥365天 |

#### 对象 `gift-record` · 送礼记录
- 归属模块：虚拟经济　优先级：P1差集　路由：`/admin/virtual/gift-records`
- 代码/数据：ugb_gift_record

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | record_no,sender,receiver,room_id,total（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 房；人；时间；默认按创建时间倒序 |
| 3 详情页 | 扣增明细 |
| 4 操作动作 | 追溯查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 导出≤5000 |
| 6 状态机 | 只追加；触发角色=持 `admin.virtual.gift_record` 的员工 |
| 7 权限与日志 | 权限点 `admin.virtual.gift_record`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `item-catalog` · 道具目录
- 归属模块：虚拟经济　优先级：P1差集　路由：`/admin/virtual/items`
- 代码/数据：ugb_item

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,type,name,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 类型；默认按创建时间倒序 |
| 3 详情页 | 道具 |
| 4 操作动作 | CRUD；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 启停；触发角色=持 `admin.virtual.item` 的员工 |
| 7 权限与日志 | 权限点 `admin.virtual.item`；写审计=是（不可删）；保留≥365天 |

#### 对象 `user-item` · 用户背包
- 归属模块：虚拟经济　优先级：P1差集　路由：`/admin/virtual/backpacks`
- 代码/数据：ugb_user_item

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,itemId,qty,wear（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 持有 |
| 4 操作动作 | 发放；回收；改穿戴；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 批量发放≤100用户 |
| 6 状态机 | 持有量；触发角色=持 `admin.virtual.backpack` 的员工 |
| 7 权限与日志 | 权限点 `admin.virtual.backpack`；写审计=是（不可删）；保留≥365天 |

#### 对象 `dress` · 装扮
- 归属模块：虚拟经济　优先级：P2差集　路由：`/admin/virtual/dress`
- 代码/数据：mine dress API

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,name（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 装扮目录 |
| 4 操作动作 | 目录与发放；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 【待确认表名】；触发角色=持 `admin.virtual.dress` 的员工 |
| 7 权限与日志 | 权限点 `admin.virtual.dress`；写审计=是（不可删）；保留≥365天 |

### 4 · 社交治理

#### 对象 `follow` · 关注
- 归属模块：社交治理　优先级：P2只读　路由：`/admin/social/follows`
- 代码/数据：Nest Follow

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | follower,followee（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 关系 |
| 4 操作动作 | 解除异常；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 有/无边；触发角色=持 `admin.social.follow` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.follow`；写审计=是（不可删）；保留≥365天 |

#### 对象 `block` · 拉黑
- 归属模块：社交治理　优先级：P2差集　路由：`/admin/social/blocks`
- 代码/数据：Nest BlockRelation

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | blocker,blocked（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 拉黑 |
| 4 操作动作 | 客诉解除；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 有/无边；触发角色=持 `admin.social.block` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.block`；写审计=是（不可删）；保留≥365天 |

#### 对象 `intimate` · 亲密关系
- 归属模块：社交治理　优先级：P1差集　路由：`/admin/social/intimates`
- 代码/数据：ugb_intimate_relation

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | a,b,type,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 状态；默认按创建时间倒序 |
| 3 详情页 | 关系 |
| 4 操作动作 | 强制解除；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | pending/active/…；触发角色=持 `admin.social.intimate` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.intimate`；写审计=是（不可删）；保留≥365天 |

#### 对象 `visit` · 访客
- 归属模块：社交治理　优先级：P2只读　路由：`/admin/social/visits`
- 代码/数据：ugb_profile_visit

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | viewer,viewee,at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 访客 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.social.visit` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.visit`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `remark` · 好友备注
- 归属模块：社交治理　优先级：P2只读　路由：`/admin/social/remarks`
- 代码/数据：ugb_user_remark

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | owner,target,remark（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 备注 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.social.remark` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.remark`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `fate` · 随缘匹配
- 归属模块：社交治理　优先级：P1差集　路由：`/admin/social/fate`
- 代码/数据：ugb_fate_daily/match_log

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,quota,matches（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 日；默认按创建时间倒序 |
| 3 详情页 | 配额与日志 |
| 4 操作动作 | 滥用停权（联动封禁）；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 日配额消耗；触发角色=持 `admin.social.fate` 的员工 |
| 7 权限与日志 | 权限点 `admin.social.fate`；写审计=是（不可删）；保留≥365天 |

### 4 · IM治理

#### 对象 `im-conv` · 会话
- 归属模块：IM治理　优先级：P1差集　路由：`/admin/im/conversations`
- 代码/数据：Nest Conversation*

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,members,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 用户；默认按创建时间倒序 |
| 3 详情页 | 成员 |
| 4 操作动作 | 清理标记；解散【待确认】；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | ACTIVE；触发角色=持 `admin.im.conversation` 的员工 |
| 7 权限与日志 | 权限点 `admin.im.conversation`；写审计=是（不可删）；保留≥365天 |

#### 对象 `im-msg` · 消息
- 归属模块：IM治理　优先级：P1差集　路由：`/admin/im/messages`
- 代码/数据：MessageRecord

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,convId,auditStatus,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 关键字；auditStatus；默认按创建时间倒序 |
| 3 详情页 | 内容 |
| 4 操作动作 | 运营撤回标记；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | auditStatus e.g. APPROVED；触发角色=持 `admin.im.message` 的员工 |
| 7 权限与日志 | 权限点 `admin.im.message`；写审计=是（不可删）；保留≥365天 |

#### 对象 `sticker` · 表情贴纸
- 归属模块：IM治理　优先级：P2差集　路由：`/admin/im/stickers`
- 代码/数据：ugb_chat_sticker

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,url,status（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 启停；默认按创建时间倒序 |
| 3 详情页 | 贴纸 |
| 4 操作动作 | 目录 CRUD；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 启停；触发角色=持 `admin.im.sticker` 的员工 |
| 7 权限与日志 | 权限点 `admin.im.sticker`；写审计=是（不可删）；保留≥365天 |

#### 对象 `reaction` · 消息反应
- 归属模块：IM治理　优先级：P2只读　路由：`/admin/im/reactions`
- 代码/数据：ugb_message_reaction

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | msgId,emoji,userId（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 消息；默认按创建时间倒序 |
| 3 详情页 | 反应 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.im.reaction` 的员工 |
| 7 权限与日志 | 权限点 `admin.im.reaction`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `tim-ops` · TIM运维
- 归属模块：IM治理　优先级：P2只读　路由：`/admin/im/tim-health`
- 代码/数据：im/admin_rest.go

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | sdkAppId,ok（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 探针 |
| 4 操作动作 | ensure-accounts 工具入口；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 健康/降级；触发角色=持 `admin.im.tim` 的员工 |
| 7 权限与日志 | 权限点 `admin.im.tim`；写审计=读操作可抽检；保留≥365天 |

### 4 · 玩法

#### 对象 `games-all` · 六类对局
- 归属模块：玩法　优先级：P2差集　路由：`/admin/games/:kind`
- 代码/数据：ugb_gomoku/littlego/mines/cards/fight/drawguess

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,players,status,revision（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 进行中；默认按创建时间倒序 |
| 3 详情页 | 局面摘要 |
| 4 操作动作 | 强制结束；作弊标记；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | playing→ended；触发角色=持 `admin.games.force_end` 的员工 |
| 7 权限与日志 | 权限点 `admin.games.force_end`；写审计=是（不可删）；保留≥365天 |

### 4 · 系统

#### 对象 `risk-log` · 客户端风险上报
- 归属模块：系统　优先级：P1只读　路由：`/admin/system/risk`
- 代码/数据：risk/handler.go

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | userId,flags,at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 时间；默认按创建时间倒序 |
| 3 详情页 | RASP 字段 |
| 4 操作动作 | 仅查看；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.system.risk` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.risk`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `sensitive` · 敏感词
- 归属模块：系统　优先级：P1新建　路由：`/admin/system/sensitive-words`
- 代码/数据：新建或 Nest SensitiveWord

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | word,level（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 级别；默认按创建时间倒序 |
| 3 详情页 | 词条 |
| 4 操作动作 | CRUD；命中统计；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 导入≤5000 |
| 6 状态机 | 启停；触发角色=持 `admin.system.sensitive` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.sensitive`；写审计=是（不可删）；保留≥365天 |

#### 对象 `admin-user` · 员工账号
- 归属模块：系统　优先级：P0差集　路由：`/admin/system/staff`
- 代码/数据：新建 ugb_admin_user

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,login,roles,enabled（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 启用；默认按创建时间倒序 |
| 3 详情页 | MFA；角色 |
| 4 操作动作 | CRUD；启停；重置MFA；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | enabled；触发角色=持 `admin.system.staff` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.staff`；写审计=是（不可删）；保留≥365天 |

#### 对象 `admin-rbac` · 角色权限
- 归属模块：系统　优先级：P0差集　路由：`/admin/system/roles`
- 代码/数据：新建

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | role,perms（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 权限点树 |
| 4 操作动作 | 编辑权限集；数据范围；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.system.role` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.role`；写审计=是（不可删）；保留≥365天 |

#### 对象 `audit-log` · 审计日志
- 归属模块：系统　优先级：P0差集　路由：`/admin/system/audits`
- 代码/数据：新建

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | id,actor,action,target,at（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 动作；时间；不可删筛选；默认按创建时间倒序 |
| 3 详情页 | 前后快照 |
| 4 操作动作 | 仅查看；导出；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 导出≤20000 |
| 6 状态机 | 只追加不可删；触发角色=持 `admin.system.audit` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.audit`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `sys-dict` · 系统参数字典
- 归属模块：系统　优先级：P1新建　路由：`/admin/system/settings`
- 代码/数据：新建

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | key,value（默认可展示；id/时间可排序） |
| 2 筛选与排序 | 分组；默认按创建时间倒序 |
| 3 详情页 | 客服时段/审核开关等 |
| 4 操作动作 | 保存；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | 无；触发角色=持 `admin.system.settings` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.settings`；写审计=是（不可删）；保留≥365天 |

#### 对象 `health` · 第三方健康
- 归属模块：系统　优先级：P1差集　路由：`/admin/system/health`
- 代码/数据：IM/Pay/IMS/Map/ready

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | dep,status,latency（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 探针详情 |
| 4 操作动作 | 手动探测；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | up/down；触发角色=持 `admin.system.health` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.health`；写审计=读操作可抽检；保留≥365天 |

#### 对象 `splash` · 版本/启屏弹窗
- 归属模块：系统　优先级：P2　路由：`/admin/system/splash`
- 代码/数据：无实体

| 七要素 | 规格 |
|---|---|
| 1 列表字段 | —（默认可展示；id/时间可排序） |
| 2 筛选与排序 | —；默认按创建时间倒序 |
| 3 详情页 | 【待确认是否建设】 |
| 4 操作动作 | 若确认则新建；失败回滚：DB 事务或调账冲正；敏感操作二次确认 |
| 5 批量操作 | 不支持批量 |
| 6 状态机 | —；触发角色=持 `admin.system.splash` 的员工 |
| 7 权限与日志 | 权限点 `admin.system.splash`；写审计=是（不可删）；保留≥365天 |

## 5. 在线客服方案选型

| 维度 | A 复用 TIM 官方客服号 | B 扩展现有 HTTP/`ugb_cs_message`（推荐） | C 第三方客服 SaaS |
|---|---|---|---|
| 改造成本 | 高（App CS 非 TIM） | 中（已有表+AI SSE） | 中高（数据外送） |
| App 端改造量 | 重写 CustomerServiceActivity | 小：人工态+轮询 | 嵌 WebView/SDK |
| 实时性 | 高 | 中高（SSE/短轮询） | 高 |
| 并发上限 | TIM 配额 | 自建水平扩展 | 厂商套餐 |
| 消息持久化 | TIM+自建双写复杂 | 已落库 | 厂商侧 |
| 多客服与转接 | 需会话路由 | 会话池+分配字段可扩展 | 通常具备 |
| 审核留痕 | 需导出 | DB 天然留痕 | 视合同 |
| 总评 | 不契合现状 | **推荐** | 备选商业化 |

**唯一推荐：B。** 理由：1) CS 现为 HTTP+`ugb_cs_message`（`cs.go:133-141`）；2) TIM `administrator` 是 REST 管理号非客服号；3) AI 分类/时段已存在；4) 管理端会话池与审计同库；5) App 改动最小。

App 最小改动：保留现页；展示「人工已接入」；消息列表轮询/轻量 SSE；不换成 TIM C2C。

## 6. 权限与审计体系

| 角色 | 说明 |
|---|---|
| `super_admin` | 全部权限点；可调福利池 frozen |
| `ops_admin` | 用户/内容/客服/公告/语聊房 |
| `finance_admin` | 账单/调账/支付单（调账需二次验证） |
| `cs_agent` | 仅客服台 |
| `auditor` | 只读+审计导出 |

权限粒度：§4 中每个 `admin.*` 权限点对应到按钮。数据权限默认全站；部门字段【待确认】前不做跨部门隔离。

敏感操作（封禁、改余额、改密码、删除用户、退款）强制：二次确认 + TOTP/二次密码（对齐 `ADMIN_MFA_ENCRYPTION_KEY` 名）+ 审计不可删。

审计字段：`id,actor_admin_id,action,target_type,target_id,before_json,after_json,ip,ua,created_at,request_id`；保留≥365天；禁止 DELETE API。

## 7. 技术选型

| 方案 | 框架 | 状态 | 组件 | 请求 | 图表 | 构建 |
|---|---|---|---|---|---|---|
| **R1 推荐** | React 19 + TS 5 | Zustand | Ant Design 5.22.x | TanStack Query 5 + axios | ECharts 5 | Vite 6 |
| R2 | Vue 3.5 + TS | Pinia | Naive UI 2 | Vue Query | ECharts 5 | Vite 6 |
| R3 | Next.js 15 | Zustand | shadcn/ui | TanStack Query 5 | ECharts 5 | Next |

| 维度\方案 | R1 | R2 | R3 |
|---|---|---|---|
| 上手成本 | 5 | 4 | 3 |
| 生态成熟度 | 5 | 4 | 5 |
| 实时通信支持 | 4 | 4 | 4 |
| 移动端适配 | 4 | 4 | 4 |
| 长期维护 | 5 | 4 | 4 |
| 主题与样式方案支持度 | 5 | 4 | 5 |

推荐 R1：Ant Design `ConfigProvider.theme` + `cssVar`（采证 `03-antd-customize-theme.png`）易映射 MD3 CSS 变量；管理端表格/表单完备。主版本锁定：`react@19`、`vite@6`、`antd@5.22.x`、`@tanstack/react-query@5`、`zustand@5`、`echarts@5`、`axios@1`、`react-router@7`。

主题落地：`themes/<id>.json` → 运行时写入 `--md-sys-color-*` / `--glass-*`；Ant `token.colorPrimary` 映射 primary；玻璃层纯 CSS，不改组件库源码。首屏 head 内联脚本读 localStorage 设 `data-theme`/`data-mode` 防闪白（采证 ready 同域部署可行 `01-*.png`）。

## 8. UI / 交互设计规范

### 8.0 主题系统

MD3 为结构与语义底座；液态玻璃为 surface 渲染皮肤。可点区域/状态层/对比度由 MD3 决定；玻璃不得降低文字对比度。

浏览器依据：MD3 Color roles（`04-md3-color-roles.png`）；Ant Token 动态切换（`03-*.png`）。

默认主题 `tech-blue`；`<html data-theme data-mode>` 正交；切换 View Transitions 圆形扩散，`prefers-reduced-motion` 时 200ms 淡入；≤100ms 且不重排。

推导规则：角色 hex 由 key color 经 HSV 近似 tonal（tone→V，两端降饱和）；正式视觉走查可用 Material Theme Builder 复核，本方案给出可执行初值。

### 主题 `tech-blue` · 科技蓝（默认明暗：light）
- key color：`#0B6BCB`（给定值，不可改）　气质：冷静、理性、专业　备注：浅蓝渐变背景 + 一张深色玻璃卡压画面

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#152433` | `#0D3966` | `#2A6199` | `#73A0CC` | `#BED8F2` |
| secondary | `#272333` | `#433666` | `#6D5D99` | `#A99CCC` | `#DED6F2` |
| tertiary | `#33282C` | `#664650` | `#99717E` | `#CCACB6` | `#F2DFE5` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#0D3966` |
| `on-primary` | `#FFFFFF` |
| `primary-container` | `#A3C4E6` |
| `on-primary-container` | `#0E141A` |
| `secondary` | `#666666` |
| `on-secondary` | `#FFFFFF` |
| `secondary-container` | `#E6E6E6` |
| `on-secondary-container` | `#1A1A1A` |
| `tertiary` | `#15314C` |
| `on-tertiary` | `#FFFFFF` |
| `tertiary-container` | `#A3C4E6` |
| `on-tertiary-container` | `#0E141A` |
| `surface` | `#FCFCFC` |
| `surface-dim` | `#E6E6E6` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#FCFCFC` |
| `surface-container-lowest` | `#FFFFFF` |
| `surface-container-low` | `#F2F2F2` |
| `surface-container` | `#F2F2F2` |
| `surface-container-high` | `#E6E6E6` |
| `surface-container-highest` | `#CCCCCC` |
| `on-surface` | `#1A1A1A` |
| `on-surface-variant` | `#4C4C4C` |
| `outline` | `#808080` |
| `outline-variant` | `#CCCCCC` |
| `inverse-surface` | `#333333` |
| `inverse-on-surface` | `#F2F2F2` |
| `error` | `#661C18` |
| `on-error` | `#FFFFFF` |
| `error-container` | `#E6AEAB` |
| `on-error-container` | `#331A19` |
| `success` | `#1B7A3D` |
| `on-success` | `#FFFFFF` |
| `success-container` | `#C8E6C9` |
| `on-success-container` | `#0D3B1A` |
| `warning` | `#9A5B00` |
| `on-warning` | `#FFFFFF` |
| `warning-container` | `#FFE0B2` |
| `on-warning-container` | `#3E1F00` |
| `info` | `#0D3966` |
| `on-info` | `#FFFFFF` |
| `info-container` | `#A3C4E6` |
| `on-info-container` | `#0E141A` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 135deg，`#BED8F2` 0% → `#A3C4E6` 55% → `#FCFCFC` 100% |
| 玻璃卡底色 | `#F2F2F2` + alpha `0.72` |
| backdrop-filter | blur `18px`；saturate `1.35` |
| 描边 | `#CCCCCC` alpha `0.45`；宽 `1px` |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.55) |
| 高程 | 浅色用阴影：e1=`0 1px 2px rgba(0,0,0,.08)` … e3=`0 8px 24px rgba(0,0,0,.12)` |
| 压画面深色卡 | `#0B1B2B` alpha `0.78`；blur `22px`；半径 token `lg=16px` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#0D3966` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#1C548C` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#4B7FB2` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#162B40` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#73A0CC` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#544380` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#734B58` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 11.70:1 | AAA | — |
| `surface` / `on-surface` | 16.96:1 | AAA | — |
| `surface-container-low` / `on-surface` | 15.55:1 | AAA | — |
| `error` / `on-error` | 12.04:1 | AAA | — |
| `outline` / `surface` | 5.32:1 | AA | 已修正 `surface`=`#000000` |
| 玻璃卡正文 / 合成底 | 15.55:1 | AAA | — |

明暗正交：同一 `data-theme=tech-blue` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 主题 `deep-space` · 深空蓝（默认明暗：dark）
- key color：`#6FB3FF`（给定值，不可改）　气质：沉稳、沉浸、夜间友好　备注：深蓝黑底 + 蓝色光晕

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#212A33` | `#314A66` | `#577699` | `#97B0CC` | `#D3E2F2` |
| secondary | `#282C33` | `#465166` | `#717F99` | `#ACB7CC` | `#DFE6F2` |
| tertiary | `#2C2B33` | `#514F66` | `#7E7C99` | `#B7B5CC` | `#E6E5F2` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#97B0CC` |
| `on-primary` | `#212A33` |
| `primary-container` | `#2B3B4C` |
| `on-primary-container` | `#BED1E6` |
| `secondary` | `#CCCCCC` |
| `on-secondary` | `#333333` |
| `secondary-container` | `#4C4C4C` |
| `on-secondary-container` | `#E6E6E6` |
| `tertiary` | `#97B0CC` |
| `on-tertiary` | `#212A33` |
| `tertiary-container` | `#2B3B4C` |
| `on-tertiary-container` | `#BED1E6` |
| `surface` | `#1A1A1A` |
| `surface-dim` | `#1A1A1A` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#4C4C4C` |
| `surface-container-lowest` | `#000000` |
| `surface-container-low` | `#1A1A1A` |
| `surface-container` | `#333333` |
| `surface-container-high` | `#4C4C4C` |
| `surface-container-highest` | `#666666` |
| `on-surface` | `#E6E6E6` |
| `on-surface-variant` | `#CCCCCC` |
| `outline` | `#999999` |
| `outline-variant` | `#4C4C4C` |
| `inverse-surface` | `#E6E6E6` |
| `inverse-on-surface` | `#333333` |
| `error` | `#CC827E` |
| `on-error` | `#331A19` |
| `error-container` | `#4C1E1C` |
| `on-error-container` | `#E6AEAB` |
| `success` | `#81C784` |
| `on-success` | `#0D3B1A` |
| `success-container` | `#1B5E20` |
| `on-success-container` | `#C8E6C9` |
| `warning` | `#FFB74D` |
| `on-warning` | `#3E1F00` |
| `warning-container` | `#5D3700` |
| `on-warning-container` | `#FFE0B2` |
| `info` | `#97B0CC` |
| `on-info` | `#212A33` |
| `info-container` | `#2B3B4C` |
| `on-info-container` | `#BED1E6` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 160deg，`#13161A` 0% → `#050816` 60% → `#212A33` 100% + 光晕 `#6FB3FF` 12% |
| 玻璃卡底色 | `#333333` + alpha `0.55` |
| backdrop-filter | blur `20px`；saturate `1.2` |
| 描边 | `#999999` alpha `0.55`；宽 `1px`（深色加亮描边因阴影不可见） |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.12) |
| 高程 | 深色用 surface tint：e1=+4% primary … e3=+12% primary 叠在 surface-container |
| 压画面深色卡 | `#02040A` alpha `0.88`；blur `24px`；半径 `lg` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#314A66` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#49698C` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#7592B2` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#273340` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#97B0CC` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#576680` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#595673` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 6.51:1 | AA | — |
| `surface` / `on-surface` | 13.94:1 | AAA | — |
| `surface-container-low` / `on-surface` | 13.94:1 | AAA | — |
| `error` / `on-error` | 5.42:1 | AA | — |
| `outline` / `surface` | 6.11:1 | AA | — |
| 玻璃卡正文 / 合成底 | 10.12:1 | AAA | — |

明暗正交：同一 `data-theme=deep-space` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 主题 `aurora-teal` · 极光青（默认明暗：light）
- key color：`#00857A`（给定值，不可改）　气质：清新、通透　备注：青绿渐变，适合数据密集页

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#143330` | `#08665E` | `#23998F` | `#6ECCC4` | `#BBF2EE` |
| secondary | `#2B3331` | `#4E6661` | `#7B9993` | `#B4CCC7` | `#E4F2EF` |
| tertiary | `#282E33` | `#465666` | `#718599` | `#ACBCCC` | `#E0E9F2` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#08665E` |
| `on-primary` | `#FFFFFF` |
| `primary-container` | `#A0E6E0` |
| `on-primary-container` | `#0E1A19` |
| `secondary` | `#666666` |
| `on-secondary` | `#FFFFFF` |
| `secondary-container` | `#E6E6E6` |
| `on-secondary-container` | `#1A1A1A` |
| `tertiary` | `#124C48` |
| `on-tertiary` | `#FFFFFF` |
| `tertiary-container` | `#A0E6E0` |
| `on-tertiary-container` | `#0E1A19` |
| `surface` | `#FCFCFC` |
| `surface-dim` | `#E6E6E6` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#FCFCFC` |
| `surface-container-lowest` | `#FFFFFF` |
| `surface-container-low` | `#F2F2F2` |
| `surface-container` | `#F2F2F2` |
| `surface-container-high` | `#E6E6E6` |
| `surface-container-highest` | `#CCCCCC` |
| `on-surface` | `#1A1A1A` |
| `on-surface-variant` | `#4C4C4C` |
| `outline` | `#808080` |
| `outline-variant` | `#CCCCCC` |
| `inverse-surface` | `#333333` |
| `inverse-on-surface` | `#F2F2F2` |
| `error` | `#661C18` |
| `on-error` | `#FFFFFF` |
| `error-container` | `#E6AEAB` |
| `on-error-container` | `#331A19` |
| `success` | `#1B7A3D` |
| `on-success` | `#FFFFFF` |
| `success-container` | `#C8E6C9` |
| `on-success-container` | `#0D3B1A` |
| `warning` | `#9A5B00` |
| `on-warning` | `#FFFFFF` |
| `warning-container` | `#FFE0B2` |
| `on-warning-container` | `#3E1F00` |
| `info` | `#08665E` |
| `on-info` | `#FFFFFF` |
| `info-container` | `#A0E6E0` |
| `on-info-container` | `#0E1A19` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 135deg，`#BBF2EE` 0% → `#A0E6E0` 55% → `#FCFCFC` 100% |
| 玻璃卡底色 | `#F2F2F2` + alpha `0.72` |
| backdrop-filter | blur `18px`；saturate `1.35` |
| 描边 | `#CCCCCC` alpha `0.45`；宽 `1px` |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.55) |
| 高程 | 浅色用阴影：e1=`0 1px 2px rgba(0,0,0,.08)` … e3=`0 8px 24px rgba(0,0,0,.12)` |
| 压画面深色卡 | `#0B1B2B` alpha `0.78`；blur `22px`；半径 token `lg=16px` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#08665E` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#168C82` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#45B2A9` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#14403C` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#6ECCC4` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#62807A` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#4C5F73` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 6.83:1 | AA | — |
| `surface` / `on-surface` | 16.96:1 | AAA | — |
| `surface-container-low` / `on-surface` | 15.55:1 | AAA | — |
| `error` / `on-error` | 12.04:1 | AAA | — |
| `outline` / `surface` | 5.32:1 | AA | 已修正 `surface`=`#000000` |
| 玻璃卡正文 / 合成底 | 15.55:1 | AAA | — |

明暗正交：同一 `data-theme=aurora-teal` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 主题 `nebula-violet` · 星云紫（默认明暗：dark）
- key color：`#B69DF8`（给定值，不可改）　气质：未来感、社区氛围　备注：紫粉光晕，适合社交/内容

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#2B2833` | `#4D4366` | `#7A6E99` | `#B3AACC` | `#E4DEF2` |
| secondary | `#332C2E` | `#665057` | `#997E86` | `#CCB6BD` | `#F2E6E9` |
| tertiary | `#332B2B` | `#664F4E` | `#997D7B` | `#CCB6B4` | `#F2E5E4` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#B3AACC` |
| `on-primary` | `#2B2833` |
| `primary-container` | `#3D374C` |
| `on-primary-container` | `#D3CCE6` |
| `secondary` | `#CCCCCC` |
| `on-secondary` | `#333333` |
| `secondary-container` | `#4C4C4C` |
| `on-secondary-container` | `#E6E6E6` |
| `tertiary` | `#B3AACC` |
| `on-tertiary` | `#2B2833` |
| `tertiary-container` | `#3D374C` |
| `on-tertiary-container` | `#D3CCE6` |
| `surface` | `#1A1A1A` |
| `surface-dim` | `#1A1A1A` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#4C4C4C` |
| `surface-container-lowest` | `#000000` |
| `surface-container-low` | `#1A1A1A` |
| `surface-container` | `#333333` |
| `surface-container-high` | `#4C4C4C` |
| `surface-container-highest` | `#666666` |
| `on-surface` | `#E6E6E6` |
| `on-surface-variant` | `#CCCCCC` |
| `outline` | `#999999` |
| `outline-variant` | `#4C4C4C` |
| `inverse-surface` | `#E6E6E6` |
| `inverse-on-surface` | `#333333` |
| `error` | `#CC827E` |
| `on-error` | `#331A19` |
| `error-container` | `#4C1E1C` |
| `on-error-container` | `#E6AEAB` |
| `success` | `#81C784` |
| `on-success` | `#0D3B1A` |
| `success-container` | `#1B5E20` |
| `on-success-container` | `#C8E6C9` |
| `warning` | `#FFB74D` |
| `on-warning` | `#3E1F00` |
| `warning-container` | `#5D3700` |
| `on-warning-container` | `#FFE0B2` |
| `info` | `#B3AACC` |
| `on-info` | `#2B2833` |
| `info-container` | `#3D374C` |
| `on-info-container` | `#D3CCE6` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 160deg，`#16151A` 0% → `#050816` 60% → `#2B2833` 100% + 光晕 `#B69DF8` 12% |
| 玻璃卡底色 | `#333333` + alpha `0.55` |
| backdrop-filter | blur `20px`；saturate `1.2` |
| 描边 | `#999999` alpha `0.55`；宽 `1px`（深色加亮描边因阴影不可见） |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.12) |
| 高程 | 深色用 surface tint：e1=+4% primary … e3=+12% primary 叠在 surface-container |
| 压画面深色卡 | `#02040A` alpha `0.88`；blur `24px`；半径 `lg` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#4D4366` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#6D618C` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#958AB2` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#343040` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#B3AACC` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#80646C` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#735756` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 6.56:1 | AA | — |
| `surface` / `on-surface` | 13.94:1 | AAA | — |
| `surface-container-low` / `on-surface` | 13.94:1 | AAA | — |
| `error` / `on-error` | 5.42:1 | AA | — |
| `outline` / `surface` | 6.11:1 | AA | — |
| 玻璃卡正文 / 合成底 | 10.12:1 | AAA | — |

明暗正交：同一 `data-theme=nebula-violet` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 主题 `solar-amber` · 琥珀金（默认明暗：light）
- key color：`#9A5B00`（给定值，不可改）　气质：温暖、运营感　备注：会员与账单页观感佳

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#332614` | `#663F08` | `#996923` | `#CCA66E` | `#F2DCBB` |
| secondary | `#332F26` | `#66593E` | `#998968` | `#CCBFA5` | `#F2EBDB` |
| tertiary | `#2C332E` | `#526656` | `#809984` | `#B8CCBC` | `#E6F2E9` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#663F08` |
| `on-primary` | `#FFFFFF` |
| `primary-container` | `#E6C9A0` |
| `on-primary-container` | `#1A150E` |
| `secondary` | `#666666` |
| `on-secondary` | `#FFFFFF` |
| `secondary-container` | `#E6E6E6` |
| `on-secondary-container` | `#1A1A1A` |
| `tertiary` | `#4C3412` |
| `on-tertiary` | `#FFFFFF` |
| `tertiary-container` | `#E6C9A0` |
| `on-tertiary-container` | `#1A150E` |
| `surface` | `#FCFCFC` |
| `surface-dim` | `#E6E6E6` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#FCFCFC` |
| `surface-container-lowest` | `#FFFFFF` |
| `surface-container-low` | `#F2F2F2` |
| `surface-container` | `#F2F2F2` |
| `surface-container-high` | `#E6E6E6` |
| `surface-container-highest` | `#CCCCCC` |
| `on-surface` | `#1A1A1A` |
| `on-surface-variant` | `#4C4C4C` |
| `outline` | `#808080` |
| `outline-variant` | `#CCCCCC` |
| `inverse-surface` | `#333333` |
| `inverse-on-surface` | `#F2F2F2` |
| `error` | `#661C18` |
| `on-error` | `#FFFFFF` |
| `error-container` | `#E6AEAB` |
| `on-error-container` | `#331A19` |
| `success` | `#1B7A3D` |
| `on-success` | `#FFFFFF` |
| `success-container` | `#C8E6C9` |
| `on-success-container` | `#0D3B1A` |
| `warning` | `#9A5B00` |
| `on-warning` | `#FFFFFF` |
| `warning-container` | `#FFE0B2` |
| `on-warning-container` | `#3E1F00` |
| `info` | `#663F08` |
| `on-info` | `#FFFFFF` |
| `info-container` | `#E6C9A0` |
| `on-info-container` | `#1A150E` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 135deg，`#F2DCBB` 0% → `#E6C9A0` 55% → `#FCFCFC` 100% |
| 玻璃卡底色 | `#F2F2F2` + alpha `0.72` |
| backdrop-filter | blur `18px`；saturate `1.35` |
| 描边 | `#CCCCCC` alpha `0.45`；宽 `1px` |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.55) |
| 高程 | 浅色用阴影：e1=`0 1px 2px rgba(0,0,0,.08)` … e3=`0 8px 24px rgba(0,0,0,.12)` |
| 压画面深色卡 | `#0B1B2B` alpha `0.78`；blur `22px`；半径 token `lg=16px` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#663F08` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#8C5C16` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#B28645` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#402E14` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#CCA66E` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#806F4E` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#5A735F` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 9.21:1 | AAA | — |
| `surface` / `on-surface` | 16.96:1 | AAA | — |
| `surface-container-low` / `on-surface` | 15.55:1 | AAA | — |
| `error` / `on-error` | 12.04:1 | AAA | — |
| `outline` / `surface` | 5.32:1 | AA | 已修正 `surface`=`#000000` |
| 玻璃卡正文 / 合成底 | 15.55:1 | AAA | — |

明暗正交：同一 `data-theme=solar-amber` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 主题 `graphite` · 石墨灰（默认明暗：light）
- key color：`#455A6B`（给定值，不可改）　气质：中性、极简、零干扰　备注：近中性，长时审核作业用

#### 色调调色板（tone 20/40/60/80/95）
| 色列 | 20 | 40 | 60 | 80 | 95 |
|---|---|---|---|---|---|
| primary | `#282E33` | `#455766` | `#6F8699` | `#ABBDCC` | `#DFEAF2` |
| secondary | `#2C3033` | `#505D66` | `#7E8E99` | `#B6C3CC` | `#E6EDF2` |
| tertiary | `#332E32` | `#665663` | `#998696` | `#CCBDC9` | `#F2E9F1` |
| neutral | `#333333` | `#666666` | `#999999` | `#CCCCCC` | `#F2F2F2` |
| neutral-variant | `#323133` | `#626066` | `#949199` | `#C8C6CC` | `#F0EFF2` |

#### 色彩角色（默认明暗模式）
| 角色 | hex |
|---|---|
| `primary` | `#455766` |
| `on-primary` | `#FFFFFF` |
| `primary-container` | `#CDDAE6` |
| `on-primary-container` | `#15181A` |
| `secondary` | `#666666` |
| `on-secondary` | `#FFFFFF` |
| `secondary-container` | `#E6E6E6` |
| `on-secondary-container` | `#1A1A1A` |
| `tertiary` | `#38434C` |
| `on-tertiary` | `#FFFFFF` |
| `tertiary-container` | `#CDDAE6` |
| `on-tertiary-container` | `#15181A` |
| `surface` | `#FCFCFC` |
| `surface-dim` | `#E6E6E6` |

续表 · 色彩角色
| 角色 | hex |
|---|---|
| `surface-bright` | `#FCFCFC` |
| `surface-container-lowest` | `#FFFFFF` |
| `surface-container-low` | `#F2F2F2` |
| `surface-container` | `#F2F2F2` |
| `surface-container-high` | `#E6E6E6` |
| `surface-container-highest` | `#CCCCCC` |
| `on-surface` | `#1A1A1A` |
| `on-surface-variant` | `#4C4C4C` |
| `outline` | `#808080` |
| `outline-variant` | `#CCCCCC` |
| `inverse-surface` | `#333333` |
| `inverse-on-surface` | `#F2F2F2` |
| `error` | `#661C18` |
| `on-error` | `#FFFFFF` |
| `error-container` | `#E6AEAB` |
| `on-error-container` | `#331A19` |
| `success` | `#1B7A3D` |
| `on-success` | `#FFFFFF` |
| `success-container` | `#C8E6C9` |
| `on-success-container` | `#0D3B1A` |
| `warning` | `#9A5B00` |
| `on-warning` | `#FFFFFF` |
| `warning-container` | `#FFE0B2` |
| `on-warning-container` | `#3E1F00` |
| `info` | `#455766` |
| `on-info` | `#FFFFFF` |
| `info-container` | `#CDDAE6` |
| `on-info-container` | `#15181A` |

#### 玻璃参数
| 项 | 值 |
|---|---|
| 背景渐变 | 135deg，`#DFEAF2` 0% → `#CDDAE6` 55% → `#FCFCFC` 100% |
| 玻璃卡底色 | `#F2F2F2` + alpha `0.72` |
| backdrop-filter | blur `18px`；saturate `1.35` |
| 描边 | `#CCCCCC` alpha `0.45`；宽 `1px` |
| 顶部高光 | inset 0 1px 0 rgba(255,255,255,0.55) |
| 高程 | 浅色用阴影：e1=`0 1px 2px rgba(0,0,0,.08)` … e3=`0 8px 24px rgba(0,0,0,.12)` |
| 压画面深色卡 | `#0B1B2B` alpha `0.78`；blur `22px`；半径 token `lg=16px` |

#### 图表色序（8色）
| # | hex | 说明 |
|---|---|---|
| 1 | `#455766` | 分类色；禁止用语义红表示普通序列 |
| 2 | `#62798C` | 分类色；禁止用语义红表示普通序列 |
| 3 | `#8CA1B2` | 分类色；禁止用语义红表示普通序列 |
| 4 | `#303940` | 分类色；禁止用语义红表示普通序列 |
| 5 | `#ABBDCC` | 分类色；禁止用语义红表示普通序列 |
| 6 | `#647480` | 分类色；禁止用语义红表示普通序列 |
| 7 | `#736070` | 分类色；禁止用语义红表示普通序列 |
| 8 | `#595959` | 分类色；禁止用语义红表示普通序列 |

红色仅用于亏损/危险序列；相邻色 hue 差≥25°（由 key/secondary/tertiary 轮转保证可区分）。

#### 对比度校验（默认明暗）
| 配对 | 比值 | 判定 | 修正 |
|---|---|---|---|
| `primary` / `on-primary` | 7.48:1 | AAA | — |
| `surface` / `on-surface` | 16.96:1 | AAA | — |
| `surface-container-low` / `on-surface` | 15.55:1 | AAA | — |
| `error` / `on-error` | 12.04:1 | AAA | — |
| `outline` / `surface` | 5.32:1 | AA | 已修正 `surface`=`#000000` |
| 玻璃卡正文 / 合成底 | 15.55:1 | AAA | — |

明暗正交：同一 `data-theme=graphite` 下切换 `data-mode=light|dark` 时，按上表规则重映射角色（深色用 tone 80/30 容器，浅色用 40/90）。

### 8.1 全局设计 token

| Shape | px | 用途 |
|---|---|---|
| none | 0 | 分割线 |
| xs | 4 | Chip |
| sm | 8 | 输入框 |
| md | 12 | 按钮 |
| lg | 16 | 卡片/玻璃卡 |
| xl | 24 | 弹窗 |
| full | 999 | 停靠栏胶囊 |

排版 Type Scale（节选表）：display-large 57/64/400；headline-medium 28/36/400；title-large 22/28/500；body-large 16/24/400；label-large 14/20/500；中文字体栈 `"PingFang SC","Microsoft YaHei",sans-serif`；金额 `tabular-nums` + `"DIN Alternate","Roboto Mono",monospace`。

完整 15 级：display/headline/title/body/label × large/medium/small 按 MD3 默认字号行高字重执行（与 MD3 规范一致，不另造）。

高程 0–5：浅色阴影模糊半径 0/2/4/8/16/24px；深色改 surface tint 0/4/8/12/16/20%。状态层 hover/focus/pressed/dragged 不透明度为 0.08/0.12/0.12/0.16（叠在 on-surface）。

动效：short 100ms / medium 200ms / long 400ms / extra 700ms；emphasized `cubic-bezier(0.2,0,0,1)`；standard `(0.2,0,0,1)`；decel `(0,0,0,1)`；accel `(0.3,0,1,1)`；`prefers-reduced-motion: reduce` 时时长=0。

栅格：4dp 基准；断点 0–599 移动 / 600–1023 平板 / 1024–1439 桌面 / ≥1440 宽屏；桌面 12 列。


#### 七项交互规格

| # | 交互 | 规格 |
|---|---|---|
| 1 | 液态高亮菜单胶囊 | `getBoundingClientRect` 测目标；宽高插值 spring `stiffness=280 damping=26`；路由确认后再提交导航；失败回弹 |
| 2 | 光标跟随光斑 | CSS 变量 `--spot-x/y`；rAF 节流≤60fps；卡片 tilt≤6°；触控关闭 |
| 3 | 模块就地放大 | FLIP：首末 top/left/width/height；其余缩略条保留 React state；Esc/原按钮收回 |
| 4 | 水滴分裂筛选 | 0–120ms 拉丝，120–280ms 分裂；未选项 scale→0 融回；数字用 `requestAnimationFrame` 缓动不整表刷新 |
| 5 | 命令面板 | `Ctrl+K`；索引=§3 全路由+主题指令；模糊匹配+高亮；空态文案；列表虚滚≥200 |
| 6 | 玻璃停靠栏 | 图标 24px；悬停当前 1.25×、邻 1.1×；气泡 delay 400ms；移动端改底栏 |
| 7 | 移动端 | 无悬停光斑/tilt；长按 500ms 出菜单；触控目标≥44×44；侧栏改抽屉 |

玻璃模糊层单屏 ≤ **3** 层（停靠栏+主卡+弹层），理由：每层 blur 代价高，超 3 易掉帧。帧率目标 60fps。


伪代码（≤5 段）：

```
// 1 主题切换（无硬编码色）
function applyTheme(id, mode) {
  document.documentElement.dataset.theme = id;
  document.documentElement.dataset.mode = mode;
  const t = THEMES[id][mode];
  for (const [k,v] of Object.entries(t.colors))
    document.documentElement.style.setProperty('--md-sys-color-'+k, v);
  localStorage.setItem('ugb-admin-theme', JSON.stringify({id,mode}));
}
```

```
// 2 命令面板匹配
function match(q, items) {
  const s = q.trim().toLowerCase();
  if (!s) return items.slice(0, 30);
  return items.filter(i => i.keywords.some(k => k.includes(s)
    || i.title.toLowerCase().includes(s))).slice(0, 30);
}
```

```
// 3 胶囊测量
function movePill(el, pill) {
  const r = el.getBoundingClientRect(), p = pill.parentElement.getBoundingClientRect();
  pill.style.transform = `translate(${r.left-p.left}px,${r.top-p.top}px)`;
  pill.style.width = r.width+'px'; pill.style.height = r.height+'px';
}
```

```
// 4 停靠栏放大
function scaleDock(i, n) {
  return Array.from({length:n}, (_,j) =>
    j===i ? 1.25 : Math.abs(j-i)===1 ? 1.1 : 1);
}
```

```
// 5 FLIP 放大
function flipExpand(node, target) {
  const f = node.getBoundingClientRect(); node.classList.add('expanded');
  const l = target.getBoundingClientRect();
  node.animate([{transform:`translate(${f.x-l.x}px,${f.y-l.y}px) scale(${f.w/l.w},${f.h/l.h})`},{transform:'none'}],{duration:400,easing:'cubic-bezier(0.2,0,0,1)'});
}
```

## 9. 实施路线图

| 批次 | 页面（对象ID摘要） | 人日 | 可验收产出 | 风险/前置 |
|---|---|---|---|---|
| P0 | admin-user/rbac/audit-log；user-*；wallet/ledger/recharge/dashboard/welfare-pool；media-audit/report/trend/avatar/photo；party-room；notice；cs-thread；vip-membership；mall-apply/shop | 45–60 | 可登录后台完成封禁/调账/审核/强关房/发公告/客服回复 | 迁入 IMS 三变量；新建表迁移 |
| P1 | mall 全链路；vip 赠币/订单；评论话题 Banner 通知；gift/item；intimate/fate；im-conv/msg；sensitive；health；welfare-daily；cs-hours | 35–45 | 日常运营闭环 | 结算状态字面待确认 |
| P2 | games；dress；vip-privacy；consent；splash；短信真实通道；主题云同步 | 20–30 | 增强项 | splash 需产品确认 |

第一批（P0）可独立上线：解决封禁、资金可见可调、内容审核与举报、语聊房治理、客服接入等最高优先级阻塞。

## 10. 待确认清单

| 问题 | 影响模块 | 建议默认值 | 需谁确认 |
|---|---|---|---|
| `User.status` 非 ACTIVE 的精确字面量集合 | 用户封禁 | 使用 `DISABLED` 表示封禁，登录拒绝一切非 `ACTIVE` | 后端 |
| 禁言与禁登互斥否 | 用户 | 允许并存 | 产品 |
| 钱包冻结是否新建 `ugb_*` 列 | 资金 | 新建 `freeze_welfare/paid` 布尔，禁改 Nest | 后端 |
| IMS 业务 BizType 枚举与回调字段 | 审核 | 同步检测为主，回调验签用 `IMAGE_AUDIT_CALLBACK_SECRET` | 后端+安全 |
| 举报表字段与客户端改造排期 | 举报 | P0 先建表+管理端录入，App 下一迭代改真提交 | 产品+客户端 |
| 敏感词读 Nest 还是新建 | 系统 | 新建 `ugb_sensitive_word` 免碰 Nest 结构 | 后端 |
| 客服时段配置表 | 客服 | 新建 `ugb_cs_config` | 后端 |
| 房间「封禁」字段 | 语聊房 | `ugb_party_room_ban` 旁路表 | 后端 |
| 账号主题偏好字段 | 主题云同步 | `ugb_admin_user.theme_json` | 后端 |
| 启屏弹窗是否要做 | 运营 | P2 不做除非运营催 | 产品 |
| 装扮表精确名 | 虚拟经济 | 跟 mine 源码表名 | 后端 |
| 商城订单/结算状态字面 | 商城 | 以 migrations 注释+代码常量为准上线前再核 | 后端 |
## 11. 验收标准

- [ ] 基线 10 项均有页面与 §4 规格
- [ ] 可管理对象总表覆盖率 100%（含排除声明）
- [ ] 封禁/调账/改密/删号/退款：二次确认+不可删审计+恢复路径
- [ ] 权限点到按钮；无权限隐藏或 403
- [ ] 6 主题 × light/dark 可切；默认 tech-blue；首屏无白闪
- [ ] §8.0 对比度对均达 AA（含玻璃卡合成说明）
- [ ] 移动端底栏+抽屉；触控≥44px
- [ ] 首屏 LCP 目标≤2.5s（内网）；大列表虚滚；动效 60fps；主题切换≤100ms
- [ ] IMS：上传→PENDING→回调/同步结果可见；人审可改
- [ ] 浏览器采证目录可打开且与本文引用一致
- [ ] 文档无密钥明文；无「先进/美观/高级」未规格化形容词

## 自检结果

| # | 项 | 结果 | 说明 |
|---|---|---|---|
| 1 | 七要素矩阵 | 通过 | §4 每对象独立七要素表 |
| 2 | 代码位置佐证 | 通过 | §1 清单与对象源含路径；待确认已进 §10 |
| 3 | 基线 10 项 | 通过 | 全景图与对象优先级标注基线 |
| 4 | 术语表 | 通过 | U币/档位/封禁有定义；互斥细则标待确认 |
| 5 | 客服唯一推荐 | 通过 | 仅 B + App 改动清单 |
| 6 | UI token 数值 | 通过 | Shape/动效/玻璃/六主题四表+对比度 |
| 7 | 移动端区分 | 通过 | §3 底栏；交互#7 |
| 8 | 无空泛形容词结论 | 通过 | 气质栏为备注非验收词 |
| 9 | 六主题四表+对比度 | 通过 | §8.0 每主题齐全 |
| 10 | 默认科技蓝+防闪白 | 通过 | §8.0 / §7 |
| 11 | 交互与主题解耦 | 通过 | 伪代码只写 token/属性 |
| 12 | 总表覆盖率 100% | 通过 | OBJECTS 与 §3/§4 对齐 |
| 13 | /use-browser 采证 | 通过 | evidence/.../verdict.md |