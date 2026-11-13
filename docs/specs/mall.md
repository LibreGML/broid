# Spec · 商城（索引）

> **ROLE**: 商城改动入口；**权威正文在 docs/12**  
> **READ_WHEN**: 任何商城任务  
> **FACT_CHECK**: 2026-11-13

## 规则

1. **唯一权威**：`docs/12-mall-platform-design.md`（收款口径见 ADR `0009`）  
2. 本文件只作收官阶段的变更索引与进度指针，不复制 docs/12 正文。  
3. **对用户文案一律「周边商家」**；禁止「周边商城」（`mall_hub_title` / 入口 / H5）。  
4. **用户购货只扣 U 币**（官方 + 周边商家）；**平台人民币结算周边商家**；禁止再按旧稿做「入驻店禁扣币 / 用户微信代收购货」。  

## 当前进度（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| Hub / 店壳 / 入驻申请 Activity | DONE（壳） |
| Hub API `/api/ugb/mall/*` | PARTIAL（按 docs/12 继续） |
| U币 闭环（UGB 商城 / 周边商家货架、地址簿、订单、退款、商家应付结算） | 见 docs/12 §0a · ADR 0009 |

## 验证

双端按 docs/12 验收项；`scripts/build/verify-*.ps1`；客户端壳改动走 `scripts/android/*` 闭环。

## 权威源码

| 侧 | 指针 |
|---|---|
| 设计 | **`docs/12-mall-platform-design.md`** |
| Android | `feature/mall/**` |
| Go | `ugb-server/internal/mall/` · `internal/pay/` |
