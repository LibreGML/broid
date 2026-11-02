# ADR 0001 · 共享库 + ugb_* 前缀

> **STATUS**: Accepted  
> **DATE**: 2026-10-14（记录日；实践早于文档）  
> **FACT_CHECK**: 2026-10-23

## 背景

UGB 与既有 Nest/小程序共用 MySQL（及 Redis），需扩展能力且不破坏小程序。

## 决定

- 不对 Nest 既有表做 `ALTER/DROP/RENAME`  
- 新表/新能力仅使用 `ugb_*`  
- 不修改 yougeban-api 容器与小程序既有路由  

## 后果

- 写库前必读 `docs/08-go-db-decoupling.md`  
- 迁移 bump `LatestVersion`；部署失败先 rollback  
