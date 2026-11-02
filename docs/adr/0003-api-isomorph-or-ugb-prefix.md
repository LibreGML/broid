# ADR 0003 · API 同构优先 / 否则 /api/ugb

> **STATUS**: Accepted  
> **FACT_CHECK**: 2026-10-23

## 决定

- 旧 Nest 有等价能力：尽量同构（见 `docs/07`）  
- 否则自由设计 `/api/ugb/...`  

## 后果

客户端 `ApiService` 与后端路由需成对演进；envelope 变更同步 Android DTO。
