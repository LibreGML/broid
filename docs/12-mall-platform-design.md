# 12 · 周边商家平台（唯一权威）

> **用途**: 商城 / 品牌馆 / 入驻的设计与实施规格（高于其它草稿）  
> **适用对象**: 任何商城任务（客户端或后端）  
> **最后更新**: 2026-11-13  
> **状态**: 最新（实现进度以 PROGRESS 为准）  
> **可信度**: 高  
> **约束**: `AGENTS.md` + `docs/conventions/ai-manual.md` + `docs/07` + `docs/08`

开篇三句：商城唯一权威正文。任何商城任务先读本文。读完按本文规格实施，勿另起冲突草稿。

---

## 0. INDEX（跳转）

| 锚点 | 内容 |
|---|---|
| §0a | **2026-11 资金口径变更（ADR 0009，优先于下文冲突条款）** |
| §0b | 一句话目标 |
| 后文各节 | Hub/Shop/Connector/收款/分期（保持原编号正文） |

实现状态看 `PROGRESS.md` §3.6，不要假设本文清单已全部落地。

---

## 0a. 2026-11 资金口径变更（ADR 0009，覆盖下文冲突条款）

> 详见 `docs/adr/0009-mall-merchant-u-coin.md`；迁移 `000109_mall_u_coin_loop`。下文 §1 口径 3/4/5、§1.1「入驻店钻石支付」、§5.3「禁止的 API」凡与本节冲突，以本节为准。

| 项 | 新口径 |
|---|---|
| UGB 商城（`ugb_official`） | `status=ON`，独立入口（「我的」→ UGB商城），**不进周边商家 Hub**；U币 福利优先（日限额）再充值，开关 `ugb_mall_shop.allow_welfare` |
| 周边商家（MERCHANT） | 平台内原生货架（`NATIVE_SHELF` + `shelfShopId`），**U币 仅充值池**；福利 U币 不可用（`MALL_PAID_ONLY`） |
| 商家应付 | 下单同事务写 `ugb_mall_merchant_payable`：`payable_fen = ⌊U币 × fenPerU × (1 − commission_bps/10000)⌋`；`fenPerU` 默认 10（`UGB_MALL_FEN_PER_U`），佣金按店可改 |
| 退款 | 后台操作：回库存、原路退回两池；应付 PENDING→REVERSED，已结算则插负数冲正行 |
| 结算 | 后台按店汇总，线下打款后填凭证号标记 SETTLED |
| 不做 | 个人店、商家自收（SELF）、平台人民币代收（PLATFORM）、微信收款买实物、商家持有 U币、完整商家自助后台 |

C 端新增 API（均需登录）：`GET /shops/:id/products`（id 或 code）、`GET /products/:id`、`GET /orders/:id`、`GET|POST /addresses`、`PUT|DELETE /addresses/:id`、`POST /addresses/:id/default`、`GET /apply/mine`；`POST /buy` 新增 `qty`、`addressId`（金额仍服务端计）。管理端：`/api/ugb/admin/mall/{applies,shops,products,orders,payables}`（JWT + RBAC + 审计）。

---

## 0b. 一句话目标

把现有单体 H5 周边店，升级为 **「商城中枢 Mall Hub + 多店铺 Shop + 可插拔 Connector + 按店收款模式」** 的松耦合品牌馆联盟：Hub **不展示官方店**（`ugb_official` 仅作遗留货架/钻银 API 占位，`status=OFF`）；首版以多主题**实例接入店**（`DEMO`，可 SQL 热删）+ **商家入驻申请**（`POST /api/ugb/mall/apply`）为主；钻石仅 `WALLET` 官方货架；入驻店可商家自收或平台代收（按店配置）。

---

## 1. 产品口径（不可违背）

| # | 规则 |
|---|---|
| 1 | 中枢负责：**店目录、跳转、角标**；不是统一淘宝式交易中台（代收为按店可选能力）。 |
| 2 | **演示店纯数据**：增删改不发版 App；禁止客户端硬编码 `demo_*`。 |
| 3 | **钻石 / 银币**仅 `collectMode=WALLET`（官方店）；**禁止**入驻店扣钻。 |
| 4 | 入驻店默认 **`SELF`（商家自收）**；商务谈妥后该店可改为 **`PLATFORM`（平台代收人民币再结算）**。 |
| 5 | **代收 ≠ 钻石**；代收走微信/支付宝等人民币通道。 |
| 6 | 导航**不得遮挡**店内主内容（顶栏占位；店切换用 BottomSheet）。 |
| 7 | 新增打开方式 = 新 Connector 适配器；新增店 = 一行配置。 |
| 8 | yougeban 只读；商城表一律 `ugb_mall_*`。 |

### 1.1 明确不做

- 个人店 / 低门槛开店平台  
- 入驻店钻石支付  
- 强制所有店代收或全部自收  
- 首版不做完整商家后台（可用 SQL / 简易 admin / 内部接口）  
- 不修改 yougeban 任何文件  

---

## 2. 现状（改造起点，2026-10 事实）

| 层 | 现状路径 | 说明 |
|---|---|---|
| 入口 | `NewMineFragment` / `WalletActivity` → `WebViewActivity` + `file:///android_asset/h5/mall.html` | 直开单体店，无中枢 |
| H5 | `ugb-android/app/src/main/assets/h5/mall.html` | 钻/银购买 UI |
| API | `GET/POST /api/ugb/mall/{catalog,buy,orders,address}` | [`ugb-server/internal/mall/mall.go`](../ugb-server/internal/mall/mall.go) |
| 表 | `ugb_mall_product` / `ugb_mall_order` / `ugb_mall_address` | migration `000057`；**无 shop_id** |
| 通知 | `MALL_ORDER` → 仍打开 `mall.html` | 需改为进 Hub 或官方店 |

改造原则：**官方货架 API 长期兼容**；商品/订单表演进加 `shop_id`，现有行归属官方店。

---

## 3. 领域模型

### 3.1 概念

```mermaid
flowchart TB
  Marketplace[Marketplace平台] --> Merchant[Merchant商家]
  Marketplace --> Shop[Shop店]
  Merchant --> Shop
  Shop --> Connector[Connector打开方式]
  Shop --> Collect[collectMode收款]
  Shop --> Product[Product仅WALLET或PLATFORM联营]
  Collect --> WALLET
  Collect --> SELF
  Collect --> PLATFORM
  Collect --> NONE
```

- **Merchant**：ToB 主体（执照、合同、入驻金）。演示店可 `merchant_id=NULL`。  
- **Shop**：C 端可见的「一家店」；中枢只渲染 Shop 列表。  
- **Connector**：怎么打开（与收款正交）。  
- **collectMode**：谁收钱。  
- **Product / Order（平台侧）**：仅官方 WALLET 与（P2）PLATFORM 联营货架使用。

### 3.2 Shop.kind

| 值 | 含义 | 可被「清演示」删除 |
|---|---|---|
| `OFFICIAL` | UGB 官方店；`shop_code` 固定 `ugb_official` | **否**（保护） |
| `DEMO` | 演示品牌馆 | **是** |
| `MERCHANT` | 真实入驻 | 否（走下架） |
| `COMING_SOON` | 即将开业占位 | 可删可改 |

### 3.3 connector.type + openIn（零发版接入）

**原则**：客户端**只认五种 openIn 原语**；connector.type 是业务语义；服务端 	oDescriptor 把任意 type **归一化**成 openIn。新店/新类型 = 改库或改后端映射，**不必发 App**。

| openIn（客户端原语） | 行为 |
|---|---|
| NATIVE_SHELF | 官方货架（钱包 JS Bridge + catalog/buy） |
| SHELL_WEBVIEW | 店壳顶栏 + 内嵌 WebView（可切店） |
| PLAIN_WEBVIEW | 无店壳，直接 WebView |
| SYSTEM_BROWSER | 系统浏览器打开 entryUrl |
| NONE | Toast「即将开业」 |

| connector.type | 默认 openIn（可被 params.openIn 覆盖） |
|---|---|
| NATIVE_SHELF | NATIVE_SHELF |
| PLATFORM_H5 | SHELL_WEBVIEW |
| EXTERNAL_H5 | SHELL_WEBVIEW |
| EXTERNAL_BROWSER | SYSTEM_BROWSER |
| NONE | NONE |
| MINI_PROGRAM / LIVE_ROOM / PAVILION / 未知 | 有 entryUrl → SYSTEM_BROWSER，否则 NONE |

**params 字段**：entryUrl、shelfShopId、openIn、jsBridge（
one|mall_wallet）、annerText、ccentColor。

**扩展步骤（零发版优先）：** ① INSERT/UPDATE 店铺行 ② 新语义 type 仅改服务端 defaultOpenIn 映射 ③ 仅原生能力不足时才改 App 并升 schemaVersion ④ **禁止**客户端按 shop.code / URL 子串分支。

### 3.4 collectMode（收款，按店）

| 值 | 谁收银 | 钻石 | 平台支付单 |
|---|---|---|---|
| `WALLET` | ugb 钱包钻/银 | 是 | 否（钱包扣款） |
| `SELF` | 商家页内 | 否 | 否 |
| `PLATFORM` | 平台微信/支付宝 | 否 | 是 |
| `NONE` | 无 | 否 | 否 |

**合法组合校验（服务端 SaveShop 时强制）：**

| connector | 允许的 collectMode |
|---|---|
| `NATIVE_SHELF` | 仅 `WALLET` |
| `PLATFORM_H5` | `NONE`（演示）或 `PLATFORM`（联营页） |
| `EXTERNAL_H5` / `EXTERNAL_BROWSER` | `SELF`（默认）或极少 `NONE` |
| `NONE` | 仅 `NONE` |
| 其它 | 实现该 Connector 时在校验表补齐 |

### 3.5 Shop Descriptor（C 端唯一店模型）

`schemaVersion` 当前 = **3**（Hub tabs 由 `category_tags` 并集推导；Descriptor 仍含 openIn 原语）。字段名 JSON camelCase：

```json
{
  "schemaVersion": 3,
  "id": "1",
  "code": "ugb_official",
  "kind": "OFFICIAL",
  "name": "UGB官方周边店",
  "slogan": "钻石兑换实物周边",
  "logoUrl": "https://...",
  "coverUrl": "https://...",
  "categoryTags": ["官方", "周边"],
  "badge": "",
  "themeColor": "#C77BFF",
  "status": "ON",
  "sortOrder": 0,
  "collectMode": "WALLET",
  "collectLabel": "",
  "connector": {
    "type": "NATIVE_SHELF",
    "params": {
      "entryUrl": "file:///android_asset/h5/mall.html",
      "shelfShopId": "1",
      "openIn": "NATIVE_SHELF",
      "jsBridge": "mall_wallet",
      "bannerText": "",
      "accentColor": "#D4A5FF"
    }
  }
}
```

角标文案（客户端也可本地映射）：

- `kind=DEMO` → 「演示」  
- `collectMode=SELF` → 「品牌直营」  
- `collectMode=PLATFORM` → 「平台担保」  
- `kind=COMING_SOON` → 「即将开业」

---

## 4. 数据库设计

### 4.1 新表（新 migration，编号接现网最大号 +1，实施时查 `ugb-server/migrations`）

#### `ugb_mall_merchant`

```sql
CREATE TABLE `ugb_mall_merchant` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(128) NOT NULL,
  `license_no` VARCHAR(64) NOT NULL DEFAULT '',
  `contact_name` VARCHAR(64) NOT NULL DEFAULT '',
  `contact_phone` VARCHAR(32) NOT NULL DEFAULT '',
  `status` VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
  -- ACTIVE | SUSPENDED
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### `ugb_mall_shop`

```sql
CREATE TABLE `ugb_mall_shop` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `shop_code` VARCHAR(64) NOT NULL,
  `merchant_id` BIGINT NULL,
  `kind` VARCHAR(32) NOT NULL,
  -- OFFICIAL | DEMO | MERCHANT | COMING_SOON
  `name` VARCHAR(128) NOT NULL,
  `slogan` VARCHAR(255) NOT NULL DEFAULT '',
  `logo_url` VARCHAR(512) NOT NULL DEFAULT '',
  `cover_url` VARCHAR(512) NOT NULL DEFAULT '',
  `category_tags` VARCHAR(255) NOT NULL DEFAULT '',
  -- JSON array string, e.g. ["潮玩","国货"]；Hub Tab 唯一权威字段（并集 → tabs）
  `theme_color` VARCHAR(16) NOT NULL DEFAULT '#C77BFF',
  `status` VARCHAR(16) NOT NULL DEFAULT 'ON',
  -- ON | OFF
  `is_seed` TINYINT(1) NOT NULL DEFAULT 0,
  `sort_order` INT NOT NULL DEFAULT 100,
  `collect_mode` VARCHAR(16) NOT NULL,
  -- WALLET | SELF | PLATFORM | NONE
  `connector_type` VARCHAR(32) NOT NULL,
  `connector_params` JSON NOT NULL,
  -- {"entryUrl":"...","shelfShopId":"1",...}
  `deleted_at` DATETIME(3) NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_mall_shop_code_uk` (`shop_code`),
  KEY `ugb_mall_shop_hub_idx` (`status`, `deleted_at`, `sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### `ugb_mall_settlement_order`（入驻金 ToB，P1）

```sql
CREATE TABLE `ugb_mall_settlement_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `merchant_id` BIGINT NOT NULL,
  `amount_fen` BIGINT NOT NULL,
  -- 人民币分
  `tier_code` VARCHAR(64) NOT NULL DEFAULT 'DEFAULT',
  `status` VARCHAR(32) NOT NULL DEFAULT 'PENDING',
  -- PENDING | PAID | CANCELLED
  `paid_at` DATETIME(3) NULL,
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_settle_merchant_idx` (`merchant_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### `ugb_mall_platform_payment`（PLATFORM 代收，P2）

```sql
CREATE TABLE `ugb_mall_platform_payment` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `shop_id` BIGINT NOT NULL,
  `user_id` BIGINT NOT NULL,
  `order_id` BIGINT NOT NULL,
  `channel` VARCHAR(16) NOT NULL,
  -- WECHAT | ALIPAY
  `amount_fen` BIGINT NOT NULL,
  `status` VARCHAR(32) NOT NULL DEFAULT 'CREATED',
  -- CREATED | PAID | FAILED | REFUNDED
  `provider_trade_no` VARCHAR(64) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ugb_mall_pp_shop_user_idx` (`shop_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 4.2 既有表演进

```sql
-- ugb_mall_product
ALTER TABLE `ugb_mall_product`
  ADD COLUMN `shop_id` BIGINT NOT NULL DEFAULT 0 AFTER `id`,
  ADD KEY `ugb_mall_product_shop_idx` (`shop_id`, `status`, `sort_order`);

-- ugb_mall_order
ALTER TABLE `ugb_mall_order`
  ADD COLUMN `shop_id` BIGINT NOT NULL DEFAULT 0 AFTER `user_id`,
  ADD COLUMN `pay_channel` VARCHAR(32) NOT NULL DEFAULT 'WALLET' AFTER `pay_currency`,
  ADD KEY `ugb_mall_order_shop_idx` (`shop_id`, `created_at`);
```

Seed 官方店插入后：

```sql
UPDATE ugb_mall_product SET shop_id = (SELECT id FROM ugb_mall_shop WHERE shop_code='ugb_official' LIMIT 1) WHERE shop_id=0;
UPDATE ugb_mall_order SET shop_id = (SELECT id FROM ugb_mall_shop WHERE shop_code='ugb_official' LIMIT 1) WHERE shop_id=0;
```

### 4.3 种子数据（P0 必须）

| shop_code | kind | collect_mode | connector_type | is_seed | 说明 |
|---|---|---|---|---|---|
| `ugb_official` | OFFICIAL | WALLET | NATIVE_SHELF | 1 | 保护，不可清演示删掉 |
| `demo_toy` | DEMO | NONE | PLATFORM_H5 | 1 | 演示潮玩；params.entryUrl=演示页 |
| `demo_guohuo` | DEMO | NONE | PLATFORM_H5 | 1 | 演示国货 |

演示 H5：可用 `file:///android_asset/h5/mall_demo_shop.html?shop=demo_toy` 或生产静态托管 URL；内容为假商品展示 + 「演示品牌馆」条，**无真实支付**。

### 4.4 演示店运维（AI / 运营）

```sql
-- 隐藏一家
UPDATE ugb_mall_shop SET status='OFF' WHERE shop_code='demo_toy' AND kind='DEMO';

-- 软删一家
UPDATE ugb_mall_shop SET deleted_at=NOW(3), status='OFF' WHERE shop_code='demo_toy' AND kind='DEMO';

-- 清除全部演示（保留官方）
UPDATE ugb_mall_shop SET deleted_at=NOW(3), status='OFF'
WHERE kind='DEMO' AND deleted_at IS NULL;

-- 新增演示
INSERT INTO ugb_mall_shop
(shop_code, kind, name, slogan, logo_url, cover_url, category_tags, status, is_seed, sort_order, collect_mode, connector_type, connector_params)
VALUES
('demo_wine', 'DEMO', '演示·酒礼馆', '招商演示', '', '', '["酒水"]', 'ON', 1, 50, 'NONE', 'PLATFORM_H5',
 JSON_OBJECT('entryUrl', 'https://minip.jsxzygb.com/ugb-static/mall/demo_wine.html'));
```

Hub 查询条件：`status='ON' AND deleted_at IS NULL`，按 `sort_order ASC, id ASC`；排除 `kind=OFFICIAL`。  
`tabs` = `__all__` + 全量店铺 `category_tags` 并集（频次降序）；`shops` 扁平列表。无店则 tabs 仅「全部」、shops 空。

---

## 5. 后端架构（ugb-server）

### 5.1 包结构（目标）

```
ugb-server/internal/mall/
  mall.go              -- 保留：官方货架 Catalog/Buy/Orders/Address（收窄为官方 shop）
  hub.go               -- Hub / ShopDetail
  shop_store.go        -- shop/merchant 持久化
  opener_validate.go   -- connector+collectMode 校验
  admin.go             -- P1：内部增删店、清演示、确认入驻金（需管理鉴权或临时内网）
  platform_pay.go      -- P2：代收
  ticket.go            -- P2：shop_ticket SSO（可选）
```

### 5.2 端口（逻辑接口，便于扩展）

```text
ShopDirectory.ListHub(ctx) []ShopDescriptor
ShopDirectory.Get(ctx, id) ShopDescriptor
ShopOpener  -- 客户端侧；服务端只下发 descriptor
PaymentPort.ChargeWallet / ChargePlatform  -- 仅 WALLET / PLATFORM
SettlementPort  -- 入驻金 + 代收应付
```

### 5.3 C 端 API

统一前缀：`/api/ugb/mall`，鉴权与现网一致（`RequireAuth`）。  
响应包络与现网 `response.Data` 一致。

#### `GET /api/ugb/mall/hub`

响应（`schemaVersion=3`）：

```json
{
  "data": {
    "schemaVersion": 3,
    "tabs": [
      { "key": "__all__", "title": "全部" },
      { "key": "潮玩", "title": "潮玩" },
      { "key": "即将开业", "title": "即将开业" }
    ],
    "shops": [ /* ShopDescriptor 扁平列表：DEMO + MERCHANT + COMING_SOON */ ],
    "sections": [
      {
        "key": "brands",
        "title": "入驻商店",
        "shops": [ /* 与 shops 相同；过渡兼容旧客户端 */ ]
      }
    ]
  }
}
```

规则：

- **永不返回** `kind=OFFICIAL`（官方店不出现在 Hub）
- **Tab 唯一来源**：各店 `category_tags` 并集；客户端零业务标签白名单
- `kind=COMING_SOON` **不**再单独成区；若需「即将开业」Tab，给该店打标签 `"即将开业"` 即可
- 多标签店出现在每一个对应 Tab 下；无标签店仅出现在「全部」

#### `POST /api/ugb/mall/apply`

商家入驻申请（需登录）。Body：`brandName` / `contactName` / `contactPhone` / `category` / `city` / `collectPref`（`SELF|PLATFORM|UNSURE`）/ `remark`。落库 `ugb_mall_merchant_apply`，返回 `{ id, status:"PENDING" }`。

#### `GET /api/ugb/mall/shops/:id`

返回单个 `ShopDescriptor`；不存在或已删 → `404 SHOP_NOT_FOUND`。

#### 官方货架（兼容，遗留钻银 API；Hub 不入口）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/catalog` | 仅 `shop_id=官方` 且 ACTIVE |
| POST | `/buy` | 仅官方商品；`payWith=diamond\|silver` |
| GET | `/orders` | 可先仍返回用户全部平台订单；P2 起带 `shopId` |
| GET/PUT | `/address` | 不变 |

#### P1 运营（建议挂 `/api/ugb/mall/admin/*`，强鉴权）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/admin/shops` | 创建店（待补） |
| PATCH | `/admin/shops/:id` | **已实现**：改 `coverUrl`/`logoUrl`/`themeColor`/`name`/`slogan`/`categoryTags`/`status`/`collectMode`/`sortOrder`；头 `X-Ugb-Mall-Admin` |
| POST | `/admin/demos/clear` | 清全部 DEMO |
| POST | `/admin/settlements/:id/confirm` | 入驻金确认到账 |

改封面推荐流程：① `POST /api/ugb/media`（`kind=mall_cover`）拿 `url` ② `PATCH /api/ugb/mall/admin/shops/:id` body `{"coverUrl":"<url>"}` → Hub 立刻出图，免发版。亦可直接 `coverUrl` 填公网 `https://...`。

若暂无 admin：P0/P1 允许用 migration/SQL，但行为必须与上表语义一致。

#### P2 代收（仅 `collectMode=PLATFORM`）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/platform/orders` | 创建代收订单 |
| POST | `/platform/orders/:id/pay` | 拉起渠道 |
| GET | `/platform/orders/:id` | 查询 |

未开通代收的 shop → `403 COLLECT_MODE_FORBIDDEN`。

#### 禁止的 API

- 任何「对 MERCHANT/DEMO 扣钻石」的接口  

### 5.4 Go 模型补充

在 `internal/store/mysql/ugb/` 增加 `MallShop`、`MallMerchant` 等，`TableName()` 映射上表；**禁止 AutoMigrate 盲改生产**，一律 migration。

### 5.5 Catalog 改造要点

`ListProducts` 增加 `shop_id` 条件；Buy 时校验 product.shop_id == official。  
`shop_id=0` 历史数据在 migration 中已刷到官方。

---

## 6. 客户端架构（ugb-android）

### 6.1 入口改造

| 位置 | 现行为 | 目标 |
|---|---|---|
| `NewMineFragment` mallEntry | 打开 `mall.html` | 打开 **MallHub** |
| `WalletActivity` mallEntry | 同上 | 同上 |
| `NoticeActivity` MALL_ORDER | 打开 `mall.html` | 打开 Hub，或深链官方店订单页 |

### 6.2 建议模块

```
feature/mall/
  MallHubActivity.kt          -- 中枢
  ShopShellActivity.kt        -- 进店壳（顶栏+内容容器）
  ShopOpener.kt               -- type → 打开策略注册表
  MallApi models              -- 可放 ApiService.kt
  ui/
    activity_mall_hub.xml
    item_mall_shop_card.xml
    sheet_mall_shop_switcher.xml
```

演示/平台 H5：`WebViewActivity` 或 ShopShell 内嵌 WebView。  
官方 NATIVE_SHELF：ShopShell 内嵌现有货架（可先 WebView 加载改造后的 `mall_official.html`，或原生列表；**P0 允许官方仍用 H5 货架，但必须从 Hub 点进**）。

### 6.3 ShopOpener（只认 openIn 原语）

```kotlin
object ShopOpener {
  fun open(activity: Activity, shop: ShopDescriptor) {
    when (shop.connector.params.openIn.ifBlank { derive(shop) }) {
      "NATIVE_SHELF" -> openNativeShelf(activity, shop)
      "SHELL_WEBVIEW" -> ShopShellActivity.start(activity, shop, entryUrl)
      "PLAIN_WEBVIEW" -> WebViewActivity.start(activity, entryUrl, shop.name)
      "SYSTEM_BROWSER" -> openBrowser(activity, entryUrl)
      "NONE" -> UgbTip.show(activity, R.string.mall_coming_soon)
      else -> /* 有 URL → 浏览器，否则升级提示 */
    }
  }
}
```

**禁止** `if (shop.code == "demo_*")`；**禁止**用 URL 子串决定壳/桥接（用 `openIn` / `jsBridge`）。

### 6.4 Mall Hub UI 规格

- 标题：品牌馆 / **周边商家**（简体中文；禁止「周边商城」文案）  
- **动态 Tab chips**：完全渲染后端 `tabs[]`（「全部」+ 标签并集）；选中后按 `categoryTags` 过滤网格  
- **禁止**硬编码「预告 / 精选 / 品牌」分段  
- 店铺网格：封面、Logo、店名、slogan、tags、角标  
- 顶栏占位 + 安全区；列表 `padding` 不被悬浮层覆盖  
- 点击卡片 → `ShopOpener.open`  
- 现代化：留白、大封面、少贴纸；中枢用平台气质，店内可用 `themeColor`

### 6.5 Shop Shell UI 规格

- 顶栏：返回 | 店名 | 「全部品牌」  
- 「全部品牌」→ BottomSheet 再选店（不常驻底栏挡内容）  
- DEMO：店壳顶栏不再展示「演示 / 非真实交易」提示条  
- WebView / 货架从顶栏下沿开始布局  

### 6.6 网络层

`ApiService` 增加：

```kotlin
@GET("api/ugb/mall/hub")
suspend fun mallHub(): ApiEnvelope<MallHubResponse>

@GET("api/ugb/mall/shops/{id}")
suspend fun mallShop(@Path("id") id: String): ApiEnvelope<ShopDescriptor>
```

保留现有 `mallCatalog` / `mallBuy` / …。

### 6.7 文案（strings.xml 增补）

- `mall_hub_title` 周边商家  
- `mall_hub_subtitle_v2` 按品类逛入驻品牌馆…  
- `mall_shop_count_fmt` `%1$d 家商店`  
- `mall_badge_demo` / 角标由后端 `badge`/`collectLabel` 下发  
- `mall_coming_soon` 即将开业，敬请期待（`openIn=NONE` 提示，非 Tab）  
- `mall_upgrade_required` 请升级应用后打开该店铺  
- Tab 文案一律用后端 `tabs[].title`，客户端不维护标签字典  

---

## 7. 演示 H5 与官方 H5

| 文件 | 用途 |
|---|---|
| `h5/mall.html` | **演进为官方货架页**（或改名为 `mall_official.html` 并改入口）；去掉「唯一商城」文案 |
| `h5/mall_demo_shop.html` | 演示馆模板；读 query `shop`；假数据；无支付 |
| `h5/mall_hub.html` | **不推荐**作为主中枢（中枢优先原生）；若工期极紧 P0 可用 H5 Hub，但 Opener 仍按 Descriptor |

---

## 8. 分期实施清单（AI 逐步打勾）

### P0 — 中枢可逛 + 种子店 + 官方不回归

**后端**

1. [ ] 新建 migration：merchant/shop 表 + product/order 加 `shop_id` + 种子 3 店 + 刷 product.shop_id  
2. [ ] Model `MallShop` 等  
3. [ ] `GET /hub`、`GET /shops/:id`  
4. [ ] `Catalog`/`Buy` 限制官方 `shop_id`  
5. [ ] 本地 `go build` / `go vet`；部署生产 migration + 重启 ugb-server（遵 docs/07 §11）  
6. [ ] curl 验证 hub 返回 3 店  

**Android**

7. [ ] `MallHubActivity` + 布局 + Adapter  
8. [ ] `ShopOpener`：NATIVE_SHELF / PLATFORM_H5 / NONE  
9. [ ] `ShopShellActivity` 或复用 WebView；导航不挡内容  
10. [ ] 入口三处改 Hub  
11. [ ] `mall_demo_shop.html` + 种子 entryUrl  
12. [ ] `assembleDebug` + 真机安装  
13. [ ] 截图：Hub 三店、进官方能买、进演示能逛、演示 SQL 清后 Hub 无演示仅官方 → `.shots/live/mall_hub_YYYYMMDD/`  
14. [ ] 更新 `PROGRESS.md`  

**P0 验收**

- Hub 非空；演示可 SQL 删除且不发版  
- 官方钻/银购买成功  
- 无硬编码 demo code  

### P1 — 招商与自收店

1. [ ] 入驻金表 + 确认到账改 merchant/shop  
2. [ ] admin 或文档化 SQL：建 MERCHANT + EXTERNAL_H5 + SELF  
3. [ ] Opener 支持 EXTERNAL_H5 / EXTERNAL_BROWSER  
4. [ ] 清演示 API 或后台按钮  
5. [ ] coming soon 卡  

### P2 — 平台代收

1. [ ] `collectMode=PLATFORM` 下单/支付表  
2. [ ] 微信/支付宝适配器（受 `PROGRESS.md` 阻塞则先 mock 渠道 + 真状态机）  
3. [ ] 结算字段 / 应付商家  
4. [ ] 非 PLATFORM 店调用代收 API → 403  

### P3 — 生态 Connector

1. [ ] MINI_PROGRAM / LIVE_ROOM / PAVILION 择需  
2. [ ] SELF 订单 Webhook 回传（可选）  
3. [ ] shop_ticket SSO（可选）  

---

## 9. 测试用例（最低集）

| ID | 步骤 | 期望 |
|---|---|---|
| T1 | 打开周边商家 | Hub 见官方+2演示 |
| T2 | 点官方店 → 买一件钻 | 订单成功，余额减 |
| T3 | 点演示店 | 进入演示 H5，无真实扣款 |
| T4 | SQL 清全部 DEMO 后杀进程重进 | Hub 仅官方（或官方+真商） |
| T5 | INSERT 新 DEMO 后下拉/重进 | 新卡出现，无发版 |
| T6 | 点 COMING_SOON | Toast 即将开业 |
| T7 | （P1）SELF 外链店 | WebView 打开商家 URL，平台无支付单 |
| T8 | （P2）PLATFORM 店支付 | 平台支付单；WALLET 店不受影响 |
| T9 | 未知 connector type | 升级提示，不崩溃 |

---

## 10. 配置与环境

- 演示静态资源：优先 `assets/h5`；生产可同步到现有静态目录（若已有 ugb static）。  
- 入驻金档位：配置项或表 `tier_code`，**不写死 500000000 分**；示例档 `TIER_5M`。  
- 支付开关：PLATFORM 渠道受 `PROGRESS.md` 阻塞表；未就绪时 collectMode 可配但支付返回「渠道未开通」。  

---

## 11. 与全局文档关系

| 文档 | 关系 |
|---|---|
| `AGENTS.md` | 总铁律；商城任务额外必读**本文** |
| `docs/07` / `08` | 部署、migration、共享库红线 |
| `PROGRESS.md` §阻塞 | 微信/支付宝代收采购阻塞 |
| `PROGRESS.md` | 每阶段收口更新指针与证据路径 |
| 旧 plan 文件 | **作废**，不以之开发 |

---

## 12. AI 开工检查清单（每个会话）

1. 读本文 §1 口径与当前分期（P0/P1/…）  
2. 读 `PROGRESS.md` 现场快照  
3. 只改 `ugb-server/internal/mall/**`、`migrations/**`、`ugb-android/.../mall/**`、相关入口与 `h5/mall*`、`ApiService` 商城段、`strings`  
4. 不改 yougeban  
5. 演示增删只动 `ugb_mall_shop` 数据  
6. 阶段完成：构建、真机/生产验证、PROGRESS、截图  

---

## 13. 术语表

| 术语 | 含义 |
|---|---|
| Hub | 商城中枢页 |
| Shop | 一家店 |
| Connector | 打开方式适配 |
| collectMode | 收款模式 |
| WALLET | 官方钻银 |
| SELF | 商家自收 |
| PLATFORM | 平台代收 |
| DEMO | 演示店 kind |
| Descriptor | 下发给客户端的店 JSON |

---

**文档结束。** 实施时若事实与本文冲突：以代码/生产库事实为准，并**回写更新本文**（保持唯一权威）。
