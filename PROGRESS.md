# PROGRESS — 产品/代码状态账本

> **ROLE**: 跨会话唯一**产品/代码**状态（`AGENTS.md` §9）  
> **READ**: 每会话必读 **交接区** → §SNAPSHOT → §BLOCKED → §DELTA  
> **RULE**: 只记代码与功能；禁记文档/INDEX/规范（`docs/conventions/progress-ledger.md`）  
> **DELTA**: 最新在上 · **最多 5 条**  
> **FACT_CHECK**: 2026-11-03

---

## 交接区

| 字段 | 内容 |
|---|---|
| 待审 | #78 前台在线状态改为 WebSocket 首次快照与变更推送。服务端和 Android 等 PR 审查后发布。 |
| 阶段 | 资金操作二次校验界面已补齐：调账/改价都能在界面上填密码或动态码（schema **119**） |
| 本次 | 管理端交互/视觉更新已部署：导航浮岛支持点击外部关闭，Escape 按层级关闭导航或搜索面板；四档会员套餐表容器与外框圆角统一并优化表头/行态；手机调账 BottomSheet 移除拖拽柄，顶部只保留“调账 · 充值 U 币”和关闭按钮。发布 static `20261212-151042`。此前客服工作台与用户真实资料展示也已部署。 |
| 未完成 | 无（生产已分两阶段滚动上线；4 张工单 + 跟踪单验收项均有用例覆盖） |
| 下一步 | 改价需 `finance` 角色 + 二次校验（密码或动态码）；财务按 `refund_state=REFUND_REQUIRED` 队列处理被覆盖付款 |
| 坑 | 部署脚本「目标 schema > 回滚镜像 max」会拒发 → 必须先发一次 `LatestVersion=116 / MaxRuntimeVersion=117` 的兼容基线再滚 117（改 `MaxRuntimeVersion` 会让旧镜像启动被 schema guard 拒绝，因此基线必须带上新上限）；`gofmt -l` 对既有文件有历史噪声，只格式化本次改动文件；Gradle 需要可写 `GRADLE_USER_HOME`；`deploy-admin.sh` 的 `NEW_CONF` 必须与 scp 目标 `/tmp/ugb-admin.conf` 一致 |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261212-133915-30c8f77a`（Go · `/opt/200gb-ssd/ugb-server` · ready；含客服身份/头像列表接口） |
| schema | 生产 **117**（`ugb_vip_plan`：四档会员定价可配置） |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261212-151042`（导航/搜索关闭、会员套餐表、调账 sheet 顶栏） |
| 官网 | `https://minip.jsxzygb.com/` · `ugb-office` static `20261108-143931` |
| 正式包 | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（`1.0-20261113-1735` · ~89MB · SHA256 `BCAD041A…0F2600` · 非 GitHub） |
| 部署 | `scripts/deploy/deploy-server.ps1` · `deploy-office.ps1` · 主机见灾备（文档禁抄密钥） |

---

## 能力速查

| 面 | 状态 |
|---|---|
| 五 Tab | 交友/广场/消息/我的 **DONE**；首页语聊推荐 **PARTIAL**（RTC 待验） |
| 登录 | 密码 DONE；短信 **PARTIAL**（`UGB_SMS_PROVIDER=dev`）；UI 蓝紫主题本地已合入 |
| IM / 语聊 / 广场 / 关系 / 玩法 / 钱包VIP | 主体 **DONE**；CallKit PARTIAL |
| 图片安审 | **DONE**：COS + CI；**审后可见**（动态图/头像/相册/背景）+ 驳回站内信 |
| 商城 / APP 支付 | 占位 DONE；货架与支付资质 **PARTIAL / BLOCKED** |
| Feature 包 | `login friend trend main message mine voiceroom game mall gift web`（family 已下线） |

运行时（无密钥）：`UGB_ENV=production` · 微信支付开 · TIM 生产核实 `false` · wire 默认 `legacy_u_<id>` · COS `yougeban-1474147434` / `pic.jsxzygb.com`。

---

## BLOCKED

| ID | 项 |
|---|---|
| B1 | 正式短信通道 |
| B2 | TIM/TRTC 专业版生产核实 |
| B3 | 微信移动应用 + APP 支付资质 |
| B4 | 人脸核身厂商 |
| B5 | 当前开发机没有生产 SSH 密钥（`shanghai_cvm_ugb.pem` / `id_ed25519_1panel`）→ 后端改动无法自部署，只能经 Gitea CD 上线 |

安全余项：`docs/13` R01–R15。

---

## REMOVED（禁恢复）

圈子/Family · 签到/任务中心 · 公会 · 宠物家园 · 靓号/装扮中心入口等（完整名单见历史 ADR/产品决策；勿私自加回）。

---

## DELTA（近 5 条 · 仅代码/功能）

**2026-12-12 · 管理端导航、套餐表与调账 BottomSheet 收口**

- 导航浮岛在 pointerdown 点击组件外关闭；全局 Escape 优先关闭搜索面板，否则关闭导航；Ctrl/⌘K 打开搜索同时收起导航；搜索 Modal 明确启用遮罩关闭与 Escape。
- 会员套餐表加一致圆角内框、柔和表头/行分隔/hover 和档位强调色，移动端仍横向滚动且与外层 Surface 圆角协调。
- 调账 BottomSheet 移除泛用拖拽柄，顶栏改为“调账 · {福利/充值} U 币”及单一关闭按钮；所选池切换时标题同步更新。
- 部署：管理端 static `20261212-151042`，发布脚本 build 通过，入口 HTTP 200。

**2026-12-12 · 客服工作台移动端、真实资料显示与消息闭环修复**

- 修复管理端 GORM PascalCase (`ID/Role/Content/Category/CreatedAt`) 与前端 camelCase 的映射；列表/回复统一序列化，初始取最新100条、`beforeId` 分页取旧记录、支持图片/语音/系统消息，历史保持滚动锚点。
- 服务端客服会话列表为登录用户关联真实昵称与有效头像：优先本人审核通过头像、否则启用的平台头像；访客继续显示访客 ID。
- 手机端列表/会话分屏，移动会话时隐藏全局页头释放空间；会话头/关闭操作改为紧凑合理排列，头像/刷新工具避免挤压身份区；底部回复栏含 16px 输入避免缩放、控件对齐并适配键盘安全区；历史全文滚动、到达底部才自动跟随新消息。
- Android 客服页前台每3.5秒通过 `afterId` 拉取真实坐席回复，去重；不覆盖进行中的 AI 流；将延迟保存的 AI 消息按服务端 ID 重新排序。
- 验证：Web `npm run lint`（37 条全仓既有 warning、0 error）+ build；Go `verify-server` 全套通过（含路由分页、camelCase 序列化、昵称/头像 SQL 映射与共享访客线程 MySQL 闭环用例）；Android `verify-android` 全套通过，含组装、单测和 releaseValidation。遵照要求未对手机执行 adb；只用电脑 Firefox 桌面与 402×874 移动模拟视口检查，测试访客会话坐席回复成功入库并由同一用户消息 API 读回。
- 部署：Go release `20261212-133915-30c8f77a` ready 200；管理端 static `20261212-134211` HTTP 200。
**2026-12-12 · 移除首页 Banner 管理功能**

- 删除管理端「首页 Banner」菜单、资源列表页与前端 API；删除 Go 管理端 `/ops/banners` 列表/创建/更新路由和处理器。
- 保留 APP 使用的公共首页 Banner 读取接口、现有 Banner 数据及 Android 首页展示；本次只撤掉管理端运营入口与编辑能力。
- 验证/部署：管理端 `npm run lint`（32 条 warning、0 error）与 `npm run build` 通过；新增 Go 路由回归测试并通过，`bash scripts/build/verify-server.sh` 通过（LatestVersion=120）；生产 Go release `20261212-085008-1036d9b2` ready 200，管理端 static `20261212-085412` HTTP 200；管理端 `/ops/banners` 返回 404，APP 公共 `/home/banners` 路由仍存在（未登录验证返回 401）。

**2026-12-11 · 管理端明暗主题动画、占位页移除与冻结输入修复**

- 明暗切换采用 View Transitions 从触发控件位置向外圆形揭幕，主题面板、登录页和浮岛外观入口共用；遵循系统减少动态效果，浏览器不支持时回退到 token 色彩插值。
- 冻结额度输入修复 AntD `.ant-input-number-affix-wrapper` 默认 controlWidth 固定 90px 导致单位前缀和长数字挤压的问题；表单包装器服从弹性行宽。
- 彻底移除版本/启屏假功能：删除管理端导航与资源页、移除 Go `GET /ops/splash` 硬编码占位响应及路由，并从后台规格中删除未建设对象。
- 验证/部署：管理端 lint（32 条 warning、0 error）与 build 通过；Go `bash scripts/build/verify-server.sh` 通过（LatestVersion=120）；生产 Go release `20261211-234129-a0df53bc` ready 200，管理端 static `20261211-234532` HTTP 200；原 `/ugb-api/api/ugb/admin/ops/splash` 返回 404 `RESOURCE_NOT_FOUND`。

**2026-12-11 · 管理端移动端原生交互与表格可读性优化**

- 表格横向列宽在移动端保持可读下限，操作列与行内按钮给足触控区；单元格字号、行高与选择控件尺寸适配手指阅读/操作；横向可滚动时用边缘淡影提示，滚动边缘状态随滑动更新。
- 移动端统一 AntD 小尺寸按钮、勾选项、分段控件与下拉选项的触控目标；遵循系统「减少动态效果」，仍保留键盘、文本选择及系统缩放能力。
- 修复浮岛菜单展开时遮罩压暗/模糊顶部搜索框的问题：遮罩改为透明且无模糊、保留点击空白处关闭导航。
- 修复移动端筛选表单超大间距：纵向工具栏下覆盖桌面 `.dt__filters` 的 `flex: 1 1 480px`，改为按字段内容自然排布，避免过滤控件被拉开数百像素。
- 未改页面信息架构、导航与组件布局。
- 验证：`npm run lint`（32 条 warning、0 error）、`npm run build` 通过；生产发布 release `20261211-172521`，Nginx 配置检查通过，管理端首页和新 CSS 资源 HTTP 200。

**2026-12-11 · 管理端表单控件圆角与布局统一**

- 统一 Ant Design 输入框、数字框、日期/时间选择器、状态下拉菜单与搜索框为 12px 圆角、40px 桌面高度；移动端统一 48px 触控高度，搜索按钮与筛选按钮同步尺寸。
- DataTable 筛选栏改为统一间距、可换行布局；客服配置、福利池表单行复用公共 `.form-row`，小屏自动整行排列。
- 验证：`npm run lint`、`npm run build` 均通过；本地管理端用户页 DOM 已确认搜索框与工具按钮正常渲染。

**2026-12-10 · 实时在线状态（#78，待审）**

- Android 交友、私聊和随缘头像预览共享前台长连接。连接断开后清空状态，重连恢复快照。
- Go 按连接维护 Redis 租约，跨副本推送聚合状态，兼容旧版 HTTP 心跳。两层 Nginx 转发在线状态流。
- 按本次需求跳过真机验证。生产发布待审查。

1. **2026-12-10 · #76/#74/#73/#72 复核重开项的修复（schema **120** 已上线 `20261210-174906`）**
   - **#74 凭据闸门**（`credgate.go`）：TOTP 改为**时间步单调**（Lua 原子比较登记，键 `admin-auth:totp-step:{username}`，不含 scope/幂等键）——同一个码在登录、二次校验、任何资金操作之间只能成功一次；`Precheck` 把**账号锁 + IP 锁前置到 bcrypt 之前**（超限直接 429，不再比对密码）；Redis 故障一律 **fail closed → 503 `AUTH_UNAVAILABLE`**（读锁/计数/登记任一失败都拒绝，不退化为无限重试）。
   - **#73 资金写接口单一闸门**（`moneygate.go`）：调账、改价、关单、商城退款、商户结算、福利池共 **7 处**统一走 `moneyGate`（finance + 强制 MFA + 二次校验 + 审计）；赠币上限由「价格×100」改为 **`price_fen / FenPerU`（1 元=10 U）**，堵住「1 元买千万赠币」；`PlanCatalog` DB 故障返回错误、不回落写死价。
   - **#72 订单状态机**（`internal/pay`）：下单前收敛未付单（先关微信再关本地，旧单已支付则补单并拒绝新单 `VP_ORDER_SETTLING`）；查单任务修**饿死缺陷**（原固定 `ORDER BY id ASC LIMIT 50` 且非 SUCCESS 直接 continue、从不关单，积压 50 笔后新单永远轮不到）→ 终态全部推进 + `updated_at` 轮转 + CAS 认领；新增「待退款」出口（`refundState` 筛选 + `refund-mark` 标记已退款，必填退款流水号）。
   - **管理端**：财务订单独立页（待退款列 + 快捷筛选 + 标记已退款弹窗）、关单/商城退款/结算/福利池 4 处确认弹窗统一复用 `ReauthField`；**删除前端硬编码口令** `WALLET_EDIT_PASSWORD = 'yinglianwansui'` 与 sessionStorage 假解锁（口令原本就在 bundle 里）。
   - **Android**：删除 `VipActivity.fallbackPlans()` 写死价（红钻 ¥68 vs 库里 ¥98），改三态（空列表=「暂无可售套餐」/ 失败=错误态+重试 / 有数据=正常）。
   - 验证：`verify-server: OK`（LatestVersion=120）、`verify-admin: OK`、`verify-android: OK`；生产 schema=120 且 `refund_no` 列已就位；线上 bundle 已无 `yinglianwansui`。

2. **2026-12-10 · 资金操作二次校验界面（`20261210-145535` 后端 / `20261210-145953` 前端）**
   - 新增 `ReauthField`：按 `me.mfaEnabled` 二选一，绑了 MFA 给 6 位动态码输入，未绑给登录密码输入；一律交服务端判定，前端不做任何比对。
   - **删除前端硬编码口令**：`walletAdjustAuth.ts` 里曾有 `WALLET_EDIT_PASSWORD = 'yinglianwansui'` 与 sessionStorage 假解锁，密码就在 bundle 里、后端完全不知情；现全部移除。
   - 调账面板：`api.adjustWallet` 增加 `reauth` 参数（password/mfaCode）；失败后清空动态码（一次性，不能拿旧码重试）；移除「解锁并确认」假状态。
   - 改价页：只有价格/赠币变动才要求二次校验并显示输入区；提交带 `version`（乐观锁）与二次校验；权限判断由 `write` 改为 `finance`，与后端路由一致。
   - 后端：`vipPlanItem` 补 `version` 返回，前端才能把版本带回去做 409 冲突检测。
   - 验证：`verify-server` / `verify-admin` 均 OK；线上 bundle 已确认无硬编码口令。

3. **2026-12-10 · 动态验证器绑定界面（`20261210-143024` 后端 / `20261210-143439` 前端）**
   - 新增 `SecuritySheet`：浮岛「安全」按钮打开，展示二维码 + 可复制密钥 + 6 位码输入；未绑定的资金角色按钮用警示色并带呼吸点。
   - 新增依赖 `qrcode`（纯前端生成，不联网）；`/auth/me` 补 `mfaEnabled` / `moneyRole`，NavPod 据此判断显示「待绑定」还是「已绑定」。
   - 修半绑定锁死：`mfaSetup` 只写 `pending:` 前缀的待确认密钥，`mfaEnabled` / 登录 / `verifyReauth` / `requireMoneyMFA` 一律只认已确认密钥；`mfaEnable` 用动态码验过才去前缀转为已确认；`mfaDisable` 对未确认状态免动态码直接清除。
   - 验证：`verify-server` / `verify-admin` 均 OK；新增 `mfa_pending_mysql_test.go` 覆盖「只 setup 不 enable 不锁号」「enable 后才要码」「disable 清待确认」。

4. **2026-12-10 · 管理端 MD3 重构 + PWA（`d3655c2`）**
   - 去掉 NavDrawer/TopAppBar/DomainRail/MobileDock，改为右上角浮岛 `NavPod`：9 个业务域点击**展开/再点收起**（点大项目不跳页，子项才导航），底部账号区含安装/外观/主题/退出登录。
   - 命令面板收敛为纯搜索（620×364，最多 7 条结果），不再承担全量目录；`Ctrl/Cmd+K` 唤起，`Esc` 关闭。
   - 视觉：OKLCH 色调阶 + 零色度中性背景（不再有主题色大面积铺满）；形状阶 8/12/16/24/28/999；按压缩放 96ms、回弹 160ms；表格只圆外框、单元格保持直角（修掉表头「尖嘴椭圆」）；输入框单位内嵌为 `.field-unit` 后缀。
   - PWA：`manifest.webmanifest`（standalone、maskable 图标、3 个快捷方式）+ `sw.js`（只缓存壳与静态资源，`/ugb-api/` 永不缓存）+ `systemBars.ts`（`theme-color` 取页面底色而非 surface，iOS 用 `black-translucent`）；独立窗口下浮岛与搜索退到安全区、隐藏滚动条、禁用长按菜单。
   - 验证：`scripts/build/verify-admin.sh` OK（tsc + vite build）。

5. **2026-12-10 · 语音房最小化/退出分离（`13c05d3`）**
   - 新增 `VoiceRoomLeaveKind`（MINIMIZE / QUIT），`VoiceRoomLeavePolicy` 增加 `quitRequested`；ViewModel 记录退出请求，`quitRoom` 先清最小化态再 `exitAndWait`，Coordinator 新增 `exitAndWait` 确保退房事务完成。
   - `MainActivity` 只在存在 `minimizedRoom` 时渲染悬浮胶囊，移除 `lastRoomVisit` 兜底：退出后不再出现「回到房间」。
   - 语义：最小化保留会话与麦位；退出立即退房、断麦、销毁胶囊，只能从房间列表/历史重新进入。
   - 验证：`scripts/build/verify-android.sh` OK（assembleDebug + testDebugUnitTest + assembleReleaseValidation）。


6. **2026-12-10 · 资金与鉴权加固（#72 #73 #74 #75 #76）**
   - `#75`：`walletAdjust` 先校验目标用户存在且 `ACTIVE`（不再 `INSERT IGNORE` 造孤儿钱包）、`|delta| > 10 亿` 与 `MinInt64` 一律 400（不再溢出成 500）、成功响应回带 `targetUserId/targetNickname/targetPhone`（手机号脱敏）。
   - `#73`：`PUT /vip/plans/:id` 权限 `write → finance` + 二次校验（仅动价格/赠币时）；赠币按价格 `100 倍` 封顶；`version` 乐观锁（冲突 409，展开阶段退化为 `updated_at` CAS）；审计记全字段前后对比；`PlanCatalog` 全部下架返回空列表、读库失败返回错误，不再回落写死旧价。
   - `#74`：新增 `authguard.go`（Redis 共享计数，nil 时进程内）：同账号 5 次失败锁 15 分钟、同 IP 每分钟 10 次 429；`verifyReauth` 共用失败计数与锁定；TOTP 防重放（按幂等键粒度，成功后登记）；登录三种失败同码同文案；用户名不存在也跑 bcrypt；`finance_admin/super_admin` 未绑 MFA 时资金操作 403 `ADMIN_MFA_REQUIRED`。
   - `#72`：现金会员履约改为「下单快照」（下架/改天数/改赠币不影响已付单，`resolveCashPlan` 快照优先）；紫钻/高钻覆盖时落「已付 + `refund_state=REFUND_REQUIRED`」而不是拒单回滚；新增 `reconcile.go` 主动查单（每分钟扫「超 2 分钟仍 CREATED」的微信单，复用 `MarkPaid` 补单，与回调并发只履约一次）；现金单退款返回 `CASH_REFUND_MANUAL`（不再 500）；`createVipApp` 不再回传 `err.Error()`。
   - 迁移：`118`（`ugb_vip_plan.version/updated_by`）、`119`（`ugb_recharge_order.vip_tier_snapshot/vip_days_snapshot/refund_state`）；新增 `schemacaps.go` 运行时探测新列，缺列时自动降级，使加列可以按「先展开 max、再迁移」两阶段发布。
> 2026-12-06 批次说明：PR #33 / #64 / #65 / #66 / #67 / #68 共用下面这一段（六个分支字节一致），任意顺序合并都不会在本文件冲突；「待合并」以 Gitea 上 PR 状态为准。

### 1. 2026-12-09 · 随缘匹配组合筛选 + 头像真实资料 + 会员定价可配置（已部署 117）
- `fate`：`PlanetPreview`/`Match` 增加 `minAge/maxAge`；`normalizeFateAgeBand` 夹 18~65、反向交换、0/0 不限；传年龄带时预览只在该带取人（不再按自身年龄扩龄），匹配 SQL 按 `birthYear` 过滤，与性别条件同时生效
- `vip`：迁移 **117** `ugb_vip_plan`（种子 = 原写死四档）；`PlanCatalog`/`FindPlanForCheckout` 读库，`Plans` 与支付下单/回调履约共用同一行；`/api/ugb/vip/plans` 加 `Cache-Control: no-store`
- `admin`：`GET /vip/plans`、`PUT /vip/plans/:id`（`requirePerm("write")` + 审计 `VIP_PLAN_UPDATE`；`priceFen` 1~1000万、紫钻 `days=0`、非紫钻 `days>0`、`tier` 不可改）
- Android：筛选面板 `bottom_sheet_fate_filter` 改透明黑亚克力 `#F2181B23→#F20B0D13` + blur 96；性别与年龄两组独立选择；顶栏显示「筛选 · 女 · 23-27 岁」
- Android：头像弹层小字改真实资料（年龄/性别/城市/在线/钻级/签名，来自 `/api/users/{id}` + 列表字段），删除「预览中 · 开始匹配仍真随机」；连点只认最后一次，失败保留本地已知字段、不编造
- Web 管理端：新增 `/vip/plans`「会员定价」页（四档价格/赠币/排序/上下架，保存提示 APP 下次进入即新价）；修 `deploy-admin.sh` 配置文件名不一致导致的发布失败
- 验证：`go build ./...` + `go test ./internal/fate ./internal/vip ./internal/pay` 通过（新增 `TestNormalizeFateAgeBand`）；生产两次发布（兼容基线 → 117）后 `/ready` 200、双副本 healthy；真机 `192.168.0.168:40965` 截图确认组合筛选 20→8 人、头像小字「26 岁 · 女 · 上海 · 离线 · "地陪全国可接"」、改价后 APP 蓝钻 ¥58→¥61 并已恢复原价

### 2. 2026-12-05 · CI/运营收尾：#62 官网 / #44 压测隔离 / #43 压测凭据 / #41 每夜 staging / #47 演练与镜像 / #57 后台字段（PR #68，待合并；依赖 #33 #66）
- 官网：新增 `POST /api/ugb/office/contact`（迁移 **116** `ugb_office_contact`（114/115 已由 #66 占用） + 10 分钟指纹去重 + 10 次/分钟/IP 限流；成功/重复/失败三态反馈）；下载统计改共享轮询（仅页面可见、三入口一次）；联系表单/下载统计注释明确网关与匿名口径；HeroStage 加 WebGL 探测 + 画布错误边界降级
- 压测：`stress-policy.ps1` 统一清单表/资金表模式/清理条件/专用账号；备份只 dump 清单表 + CHECKSUM 基线，恢复只进隔离库、只重放清单表、遇资金表拒绝、按账号清理并按本轮 Redis 前缀（`STRESS_<stamp>`）；写压测要求隔离基址、备份失败即刻中止
- 压测凭据：mint 只读隔离环境短信配置、号码限 `stress-accounts.txt`、token 移出证据目录（`server-handoff/stress/tokens/` 已 gitignore），证据只记 sha256 前 12 位/长度
- Android：5 个 Live 类 + 视频 3 例 + 安全远程用例改读 `-e ugbApiBaseUrl`（拒绝生产域名、校验包基址）；新增每夜 `pipeline-android-nightly.yml`（只组装 staging + 测试 APK，用 am instrument 跑 25 个只读用例）；staging 变体加 `matchingFallbacks=debug`（AGP 9 下库模块无 staging 变体）
- 后台：分类 `visible/name/sort` 与服务端 `enabled/label/sortOrder` 双向对齐；登录 `from` 兼容 basename 有/无两种写法；客服 Ctrl+Enter 发送中早退；弹窗提交失败保持打开并保留输入（`ctx.run` 返回 bool）
- 运维：`prune_disk.sh` 保护 `.last-good-image`/最近 release/最近 3 个标签；新增 `drill-dual-replica.sh`（默认 dry-run，拒绝生产，四场景 A/B/C/D，C 未给命令则 SKIP）+ `docs/ops/dual-replica-drill.md`
- 验证：`verify-server.sh` 通过（真实 MySQL 3307，含新增 `TestMySQLOfficeContactDedupe`）；官网/后台未构建（本机无 node_modules、npm 离线被策略禁用 remote 包）；PowerShell 未执行（无 pwsh，仅内嵌 Python 编译 + `bash -n`）；未部署（B5，待 main CD）

### 3. 2026-12-05 · 支付日键/事务化 + 后台审计收口（PR #66，已部署）
- release `20261205-174529-15812fff`：滚动部署到生产，`/ugb-api/ready` 200（mysql/redis connected），冒烟 12/12 200
- `wallet.Spend/spendLegacy` 全链路事务化（持锁/扣减/日计数/池划转/流水同提交）；`fate` 改用 `wallet.DayKey` 与 `WELFARE_DAILY_LIMITED`
- `cs` 上游 TLS 默认校验；限流 `ExpireNX` 只在窗口首计数；评论取最新 50 条
- `admin` 审计 IP 走可信代理链、CSV 公式转义；`imcleanup` 归属校验；compose 加 `mem_limit`/`GOMEMLIMIT` 与 tmpfs 256m
- `pay` 已关单收到成功回调改 `ReconcileRequiredError`（回 SUCCESS 停止重发、留对账痕迹）

### 3. 2026-12-05 · 自动回复改走有界执行器（#38）（PR #65，待合并）
- 新增 `internal/async`：4 worker + 512 队列 + 单任务 5s 超时 + worker 内 panic 恢复；队满丢弃并计数，`Close` 宽限超时返回
- `im/callback.go`、`im/outbound_http.go`：两处裸 `go h.autoReply.MaybeAutoReply` 改为 `async.SubmitAutoReply`，任务继承可取消根 context
- `server/metrics.go`：注册 `ugb_async_*`（队列深度/在途/提交/丢弃/panic/耗时）
- 验证：`verify-server.sh` 通过（迁移一致性 113）；`internal/async` 4 条单测通过；压测与生产部署待 CD（B5 无本机 SSH）

### 4. 2026-12-05 · 扫雷网络失败不崩溃 + Android 媒体上传管线（PR #64 / #67，待合并）
- 扫雷（PR #64，#45）：揭格/联动揭格/插旗请求包进 `runCatchingCancellable`，网络失败回到提示而不是逃出页面协程；`finally` 复位 `poller.acting`，取消后棋盘不再锁死
- `common/util/CancellationSafe.runCatchingCancellable`：取消继续抛出，其余失败交给调用方；#64 与 #67 的这份文件字节一致；`CancellationSafeTest`（JVM 3 条）+ `CancellationSafeDeviceTest`（真机 2/2）
- 真机（23113RKC6C · Android 16）：断网 8s 后棋盘与「认输」可用、点击格子不崩溃、恢复网络正常；单台设备进不了 PLAYING 局面，揭格失败路径由单测覆盖
- 媒体管线（PR #67，#34 #35 #36 #42 #53 #54 #56）：`MediaUploader` 统一上传（IO 线程、大小预检、HEIC→JPEG）；内置表情缓存、客服图片/收藏表情先等审核；30 处 `launch` 内 `runCatching` 改可取消版本；私聊视频元数据/封面改为尽力而为（读不到或封面上传失败照样发视频）
- 服务端（PR #67）：`sticker.Add` 只收本站已审核媒体；`cs` 图片/语音走 `upload.Reference`；HEIC 返回 `MEDIA_HEIC_UNSUPPORTED`；Discover 头像只取 `NORMAL`
- 未做：#67 真机回归（HEIC 上传、客服违禁图、内置表情、语聊房建房）；生产部署待合入 main 后 CD

### 5. 2026-12-04 · 动态评论图片审核提示 + 视频封面卡死修复（PR #33，待合并 · 工单 #30 #31 #32）
- Go `trend/comment_media.go`：评论附件审核中、驳回、无效分别返回 `MEDIA_AUDIT_PENDING` / `MEDIA_AUDIT_BLOCKED` / `MEDIA_INVALID`，不再回落成「200 字」；发布动态的媒体错误改为 `MEDIA_INVALID`（原来报「2000 字」）；`upload.Reference` 在审核行已有结论时以它为准，与 `/media/:id/audit` 一致
- Android：评论图等审核通过后才能发送；新增 `common/media/VideoPoster`（多数据源、多取帧策略、系统缩略图兜底、12 秒超时）；视频封面改为可选，删除 `#poster` 假 key 和 `retryPoster`；Activity 重建后继续轮询审核；长按可清除被驳回的媒体；私聊视频抽帧失败或审核超时不再中断发送
- 验证：`go test ./...` 全部通过；MySQL 集成测试新增审核用例（旧代码上能复现「200 字」报错）；`compileDebugKotlin` 通过；trend 单测 28/28 通过
- 未做：真机截图（本机没有 adb 设备）；生产部署（本机没有生产密钥，合入 main 后由 CD 部署）
