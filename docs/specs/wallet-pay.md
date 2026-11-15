# Spec · 钱包与支付

> **ROLE**: 钱包/充值/支付改动前必读  
> **READ_WHEN**: 改 `WalletActivity`、`RechargeActivity`、wallet/pay API  
> **FACT_CHECK**: 2026-10-23

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | 约束 |
| §4 | 权威源码 |

## 1. 范围

余额展示、兑换、充值、微信支付桥。

## 2. 当前行为

| 项 | 状态 |
|---|---|
| 钱包页 | DONE（双池展示） |
| U币充值 | 真钱（微信 APP）；支付宝/银联 UI 预留 |
| 会员开通 | 真钱（与充值同通道）；**禁止 U币购会员** |
| 付款 UI | 黑色 `PayBottomSheet`（微信 / 支付宝 / 银联） |
| 微信支付开关 | `UGB_WECHAT_PAY_ENABLED=true`（PROGRESS） |
| APP 支付资质 | BLOCKED（§8 B3） |

## 3. 约束

金额服务端计价；回调验签；证书路径见 `ugb-server/certs/wechat`（值勿写入文档）。  
会员与充值下单均走 `/api/ugb/pay/...`；回调统一 `/api/ugb/pay/wechat/notify`。

## 4. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `PayBottomSheet` · `RechargeActivity` · `WechatPayBridge` · `VipActivity` |
| Go | `internal/pay/` · `internal/vip`（现金开通履约） · `ugb_recharge_order.product_kind` |
| 证书台账 | `docs/ops/credentials-ledger.md` §1 |

充值档位 / 商品 ID / 回调路径：**读 handler 与 `.env` 键名**，不在本 spec 维护数值表。