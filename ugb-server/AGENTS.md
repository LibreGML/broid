# ugb-server · Agent 模块卡

> **用途**: 服务端改动入口卡  
> **最后更新**: 2026-11-16  
> **状态**: 最新

完整说明见同目录 `README.md`。Java 上手：`docs/JAVA-ONBOARDING.md`。排错搜索：`docs/SEARCH-INDEX.md`（源码锚点 `LOC:`/`搜:`/`ERR:`/`API:`）。全局：`docs/00-INDEX.md` → 根 `AGENTS.md`。

| 项 | 值 |
|---|---|
| 入口 | `cmd/server` |
| Go | **1.26.10**（`go.mod`） |
| LatestVersion | **112** ← `migrations/embed.go`（以源码为准） |
| 运行守卫 | `MinRuntimeVersion=74` · `MaxRuntimeVersion=112` |
| 验证 | `scripts/build/verify-server.sh`（CI）· `.ps1`（本机） |
| 部署 | **本会话** `deploy-server.ps1` / `.sh`（行为变强制）；main → `pipeline-server.yml` |
| 质量 | `docs/conventions/ai-quality-bar.md` §2.2–§4 |
| 总规 | `docs/07` + `docs/08` |
| CI/CD | `docs/ops/gitea-actions.md` · FILE-LOCATOR §8 |
| 定位图 | `docs/ops/code-map.md` §2 · FILE-LOCATOR §4 |
