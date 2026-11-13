# ADR 0009 · 周边商家实物改为平台内 U币 购买 + 商家应付结算

> **STATUS**: Accepted（覆盖 docs/12 §1 口径 3/4/5 与 §1.1「入驻店钻石支付」不做项）  
> **FACT_CHECK**: 2026-11-13  
> **迁移**: `ugb-server/migrations/000109_mall_u_coin_loop`

## 背景

docs/12 原口径：入驻商家（MERCHANT）禁止扣 U币，只能商家自收（SELF）或平台人民币代收（PLATFORM）。业主新需求：商家商品与 UGB 商城一样在平台内用 U币 购买，平台按期把货款（人民币）结算给商家；个人店、商家自收、微信收款买实物、商家持有 U币 均不做。

## 决定

1. **两类店都用 U币 下单**，全部由服务端计价；客户端只传 `productId / qty / addressId / requestId`。
2. **UGB 商城（`ugb_official`，OFFICIAL）**：重新上线（`status=ON`），独立入口，**仍不出现在周边商家 Hub**。福利优先（日限额）再扣充值池；是否允许福利由店级开关 `allow_welfare`（服务端）控制，OFFICIAL 默认 1。不产生商家应付。
3. **周边商家（MERCHANT）**：**只扣充值池**（`wallet.DebitPaidOnly`），充值池不足直接拒绝（`MALL_PAID_ONLY`：福利 U币不可用于周边商家实物），并在**同一事务**写入 `ugb_mall_merchant_payable`。
4. **应付口径（默认，可配置切换）**：`payable_fen = ⌊priceU × qty × fenPerU × (1 − commission_bps/10000)⌋`，`commission_fen = 毛额 − payable`。`fenPerU` 默认 10（1 元 = 10 U币，`UGB_MALL_FEN_PER_U`）；佣金基点按店存 `ugb_mall_shop.commission_bps`，后台可改，新店默认 `UGB_MALL_DEFAULT_COMMISSION_BPS`（默认 0）。订单落快照：`amount_u / welfare_debit / paid_debit / commission_bps / payable_fen`，事后改佣金不影响历史单。
5. **防超卖 / 幂等**：`stock >= qty` 条件更新；`(user_id, request_id)` 唯一键 + 既有 `securityops.Execute`，重放返回原单。
6. **退款（后台最小闭环）**：`PAID/SHIPPED → REFUNDED`，回库存，按原拆分退回福利池（先 `ReserveIssued` 保持福利总池守恒）与充值池；应付 `PENDING → REVERSED`；若已 `SETTLED`，插入负数冲正行（`kind=REVERSAL`，`PENDING`）在下次结算抵扣。全部同一事务，重复退款为空操作。
7. **结算**：后台按店汇总待结算净额，线下打款后填写凭证号标记 `SETTLED`；净额为负拒绝结算。
8. **入驻审核**：后台通过即创建 `ugb_mall_merchant` + `ON` 的 MERCHANT 店（`NATIVE_SHELF`，按 `shelfShopId` 打开原生货架）；驳回需填原因，申请人在 App 可见。
9. 管理端接口统一走 `/api/ugb/admin/mall/*`（管理员 JWT + RBAC + 审计），不再依赖 `X-Ugb-Mall-Admin` 令牌（旧接口保留兼容）。

## 后果

- docs/12 §1 口径 3/4/5、§1.1「入驻店钻石支付」、§5.3「禁止的 API」以本 ADR 为准；SELF / PLATFORM 人民币代收能力冻结（不删表）。
- 业主仍可调整「应付 = U币 × 分值 ×（1−佣金）」的取值：只改环境变量 / 店铺佣金，无需改代码。
- 已知取舍：退款不回滚福利日限额计数与 VIP 赠币剩余（保守口径）。
