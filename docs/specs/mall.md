# Spec · 商城（索引）

> **ROLE**: 商城改动入口；**权威正文在 docs/12**  
> **READ_WHEN**: 任何商城任务  
> **FACT_CHECK**: 2026-10-23

## 规则

1. **唯一权威**：`docs/12-mall-platform-design.md`  
2. 本文件只作收官阶段的变更索引与进度指针，不复制 docs/12 正文。  
3. **对用户文案一律「周边商家」**；禁止「周边商城」（`mall_hub_title` / 入口 / H5）。  

## 当前进度（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| Hub / 店壳 / 入驻申请 Activity | DONE（壳） |
| Hub API `/api/ugb/mall/*` | PARTIAL（按 docs/12 继续） |

## 验证

双端按 docs/12 验收项；`scripts/build/verify-*.ps1`；客户端壳改动走 `scripts/android/*` 闭环。

## 权威源码

| 侧 | 指针 |
|---|---|
| 设计 | **`docs/12-mall-platform-design.md`** |
| Android | `feature/mall/**` |
| Go | `ugb-server/internal/mall/` · `internal/pay/` |
