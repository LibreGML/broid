# ADR 0001 · 库归属 + ugb_* 前缀

> **STATUS**: Accepted（**2026-11 修订**：Nest/小程序已下线，库归 Go 全权）  
> **DATE**: 2026-10-14（记录日；实践早于文档）  
> **FACT_CHECK**: 2026-11-16

## 背景

早期曾与 Nest/小程序共库；该栈已彻底下线。现网仅 `ugb-server` 服务 App，库名仍为 `yougeban`。

## 决定

- 库归 **Go 全权**；历史表与 `ugb_*` 均可按需演进，**结构变更必须走迁移**  
- 新能力优先 `ugb_*`  
- 勿再按「迁就 Nest / 小程序路由」设计或排障  

## 后果

- 写库前必读 `docs/08-go-db-decoupling.md`  
- 迁移 bump `LatestVersion`；部署失败先 rollback  
