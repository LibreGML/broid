# ugb-server · Agent 模块卡

> **用途**: 服务端改动入口卡  
> **最后更新**: 2026-10-23  
> **状态**: 最新

完整说明见同目录 `README.md`。全局：`docs/00-INDEX.md` → 根 `AGENTS.md`。

| 项 | 值 |
|---|---|
| 入口 | `cmd/server` |
| LatestVersion | 读 `migrations/embed.go` |
| 验证 | `scripts\build\verify-server.ps1` |
| 部署 | `scripts\deploy\deploy-server.ps1`（危险） |
| 质量 | `docs/conventions/ai-quality-bar.md` §2.2–§4（幂等/性能/分层） |
| 总规 | `docs/07` + `docs/08` |
| 定位图 | `docs/ops/code-map.md` §2 |
