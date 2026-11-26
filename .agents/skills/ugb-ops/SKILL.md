---
name: ugb-ops
description: Gemorin/UGB 生产运维排障入口。线上 ready/5xx/延迟/连接打满/部署回滚/Nginx·LB·MySQL·Redis·双副本 ugb-api 出问题时优先加载；先跑仓内 diagnose 与 ops 文档，再结合通用 SRE skills。
---

# SKILL — ugb-ops（本仓生产运维）

> **产品**: Gemorin IM · `ugb-server`（Go/Gin）+ Nginx LB + MySQL + Redis · 现网 `https://minip.jsxzygb.com/ugb-api`  
> **原则**: 先仓内剧本与脚本，再通用运维 skill；表结构变更走迁移；密钥不写进文档明文。

## 1. 出事时 60 秒顺序（MUST）

1. 读本 skill + `docs/ops/troubleshooting.md`  
2. 跑：`powershell -NoProfile -File scripts\diagnose\diagnose.ps1`  
3. Ready / Metrics：  
   - `scripts\diagnose\ready-check.ps1`  
   - `scripts\diagnose\metrics-check.ps1`  
   - 或 `GET https://minip.jsxzygb.com/ugb-api/ready`；`/ugb-api/metrics` 公网已 403，指标经 SSH 取（`docs/ops/prometheus-metrics.md`）  
4. 现象 → 文件：`docs/ops/code-map.md` · 精定位 `docs/FILE-LOCATOR.md`  
5. 高并发/打满：`docs/ops/concurrency-report-2026-11-02.md` · `docs/specs/high-concurrency.md` · `scripts/stress/`  
6. 需要回滚/重发：`.agents/skills/server-deploy/SKILL.md` + `docs/workflow/server-autodeploy.md`  
7. 写结论到仓根 `PROGRESS.md`（仅代码/线上处置事实；纯文档不写）

## 2. 现网拓扑速记

| 组件 | 落点 |
|---|---|
| API 双副本 | Docker `ugb-api` + `ugb-api-2` |
| LB | `ugb-server`（nginx；配置在 `ugb-server/deploy/lb.conf` · `nginx-main.conf`） |
| 部署脚本 | `deploy-server.ps1` / **`.sh`** → `ugb-server/deploy/` |
| Actions | `.gitea/workflows/pipeline-server.yml` · `docs/ops/gitea-actions.md` |
| 池上限 | MySQL MaxOpen ≤24；Redis ≤128（见 `internal/config` / 并发报告） |
| 迁移版本 | `migrations/embed.go` → `LatestVersion`（现网 **112**） |
| 灾备/凭证路径 | `docs/ops/disaster-recovery.md` · `credentials-ledger.md` · `server-handoff/` |
| 管理端 / 官网 | `deploy-admin.*` · `deploy-office.*` |

## 3. 症状分流 → 加载哪个通用 skill

| 症状 | 先本仓 | 再加载（根 `.agents/skills/`） |
|---|---|---|
| 整体不可用 / ready 红 | diagnose + troubleshooting | `sre-engineer` · `observability-sre-triage` |
| 502/504 / 上游挂 | deploy 日志 · docker ps | `reverse-proxy` · `nginx-configuration` |
| 延迟高 / 打满 / 503 | concurrency-report · metrics | `prometheus-configuration` · `golang-observability` · `golang-troubleshooting` |
| DB 慢 / 锁 / 连接耗尽 | config 池 · slow log | `mysql` · `sql-optimization` · `golang-database` |
| 缓存击穿 / Redis | store/redis | `redis-core` · `redis-patterns` |
| 镜像/容器异常 | `ugb-server/deploy/` | `docker-patterns` · `multi-stage-dockerfile` |
| 事故过程管理 | PROGRESS 记处置 | `incident-runbook-templates` · `on-call-handoff-patterns` |
| 事后复盘 | — | `postmortem-writing` · `writing-postmortems` |
| 发版节奏 / 风险 | server-autodeploy | `devops-rollout-plan` · `devops-engineer` |
| SLO/错误预算（规划） | high-concurrency 门槛 | `slo-implementation` |

## 4. 绝对禁区（对齐 AGENTS）

- 不问「要不要部署」代替执行；行为变更走 §7.5 自部署  
- 生产表结构变更必须走迁移（勿手工 ALTER/DROP/RENAME）  
- 不用旧密钥 / `*.wemogu.net`  
- 压测写路径必须 backup/restore 闸门（`scripts/stress/`）  
- 毁机级操作禁止（§5.6）

## 5. 收工检查

- [ ] ready 绿或已登记 BLOCKED 原因  
- [ ] 若改了 `ugb-server` 线上行为 → 已 deploy + ready  
- [ ] PROGRESS 写明 release id / 处置事实（若有代码或线上动作）  
- [ ] 未把密钥明文写入 docs  
