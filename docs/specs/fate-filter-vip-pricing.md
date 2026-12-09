# 随缘匹配筛选 / 头像预览资料 / 会员定价可配置

> **用途**: 需求契约与联调口径  
> **最后更新**: 2026-12-09  
> **状态**: 已实现（服务端 117 · 客户端 debug · 管理端定价页）

## 1. 筛选面板（性别 + 年龄组合）

### 客户端
| 项 | 值 |
|---|---|
| 入口 | 随缘匹配页顶栏「筛选」按钮（`activity_fate_match.xml` `filterButton`） |
| 面板 | `res/layout/bottom_sheet_fate_filter.xml`（原 `bottom_sheet_fate_gender.xml` 已替换） |
| 底板 | `res/drawable/bg_fate_glass_sheet.xml`：黑色系 `#F2181B23 → #F20B0D13`（不透明度约 95%）+ `bg_fate_filter_chip[_selected]` |
| 亚克力 | `applyFateBackdropBlur(window, 96)`（Android S+ 跨窗口模糊；低版本靠高不透明度兜底） |
| 性别 | 不限 / 男 / 女 |
| 年龄 | 不限 / 18-22 / 23-27 / 28-32 / 33-38 / 39-45 |
| 组合 | 两组独立选择，点「查看结果」一起生效；条件变化才重拉星球 |
| 按钮文案 | `筛选 · 女 · 23-27 岁`（性别不限时省略性别；全不限为 `筛选 · 不限`） |

### 接口
- `GET /api/ugb/fate/planet-preview?gender=&minAge=&maxAge=`
- `POST /api/ugb/fate/match` body `{gender, minAge, maxAge}`（`peerId` 仍忽略：服务端真随机）

### 服务端
- `normalizeFateAgeBand`：夹到 18~65，min>max 交换，0/0 = 不限。
- 预览：传年龄带时用 `countPlanetPeersBand + listPlanetPeers(band)`（带内取人、不再按自身年龄扩龄）；不传则保持原扩龄逻辑。
- 匹配：`PickRandomPeer(minAge,maxAge)` 在 SQL 里按 `birthYear ∈ [year-maxAge, year-minAge]` 过滤，与性别条件同时生效。

## 2. 头像预览小字 = 真实资料

| 项 | 值 |
|---|---|
| 触发 | 点击星球头像（未匹配、未加载中） |
| 数据源 | `GET /api/users/{id}`（`PublicProfile`）+ 列表已带回的字段 |
| 上屏 | 先本地已知字段，资料返回后整行覆盖 |
| 字段 | 年龄 / 性别 / 城市 / 在线-离线 / 钻级（蓝红金紫）/ 签名（截 18 字） |
| 移除 | 不再显示「预览中 · 开始匹配仍真随机」 |
| 并发 | 快速连点只认最后一次点击（`previewProfileJob` 取消旧请求） |
| 失败 | 拉不到就保留本地已知字段，绝不编造 |

## 3. 会员定价可配置

### 存储
表 `ugb_vip_plan`（迁移 117）：`id, tier, name, subtitle, days, price_fen, price_yuan, price_diamond, price_u, gift_u, tag, recommend, sort, enabled, created_at, updated_at`。
种子 = 改造前写死的四档（蓝 5800 分 / 红 9800 / 金 29800 / 紫 69800）。

### 服务端
- `vip.PlanCatalog(ctx, db)`：`enabled=1 ORDER BY sort,id`；库不可用回落内置默认价（仅降级）。
- `vip.FindPlanForCheckout(ctx, db, id)`：支付下单与回调履约共用，保证「展示价 = 扣款价」。
- APP：`GET /api/ugb/vip/plans`（读库，响应头 `Cache-Control: no-store`）。
- 管理端：`GET /api/ugb/admin/vip/plans`、`PUT /api/ugb/admin/vip/plans/:id`（`requirePerm("write")`，写审计 `VIP_PLAN_UPDATE`）。

### 校验
`priceFen` 1~10,000,000；`priceYuan/priceDiamond/priceU/giftU/days` ≥ 0；紫钻 `days` 必须 0；非紫钻 `days` > 0；`tier` 不可改。

### APP 即时性
会员中心 `onCreate` 与 `onResume` 都拉 `/api/ugb/vip/plans`；接口不缓存 → 管理端保存后下一次进入即新价。离线兜底价仅在网络失败时使用。

## 4. 验收
1. 性别+年龄可组合筛选并生效。
2. 头像弹层显示真实用户信息。
3. 管理端改价后 APP 显示同步。
