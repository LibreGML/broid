# 仓根运维 Skills 索引（生产出事用）

> 路径：`.agents/skills/<name>/`  
> **本仓优先入口**：`ugb-ops`（先 diagnose / troubleshooting，再开下面通用 skill）  
> 安装日：2026-11-02

## 怎么用

1. 线上异常 → 先加载 **`ugb-ops`**  
2. 按症状再开 1～2 个通用 skill（勿一次全塞）  
3. 部署动作仍走 **`server-deploy`** + `deploy-server.ps1` / **`.sh`**（main 另有 Gitea `pipeline-server`）

## 本仓专用

| Skill | 用途 |
|---|---|
| `ugb-ops` | Gemorin/UGB 生产排障总入口（ready/LB/双副本/并发/回滚） |
| `diagnose` | 一键诊断脚本 |
| `server-deploy` | 生产自部署 |

## 通用运维（已装）

| 类别 | Skills |
|---|---|
| SRE / 事故 | `sre-engineer` · `observability-sre-triage` · `ai-sre-incident-response` · `incident-runbook-templates` · `on-call-handoff-patterns` |
| 复盘 | `postmortem-writing` · `writing-postmortems` |
| DevOps 发版 | `devops-engineer` · `devops-rollout-plan` |
| SLO / 指标 | `slo-implementation` · `prometheus-configuration` |
| Nginx / 反代 | `nginx-configuration` · `nginx-config-optimizer` · `reverse-proxy` |
| Docker | `docker-patterns` · `multi-stage-dockerfile` |
| MySQL | `mysql` · `sql-optimization` · `golang-database` |
| Redis | `redis-core` · `redis-patterns` |
| Go 服务 | `golang-troubleshooting` · `golang-observability` |

## 与产品栈对齐说明

现网：`ugb-api` + `ugb-api-2` + nginx LB · MySQL · Redis · Go metrics。  
上表覆盖该栈；**未装**纯 Azure/Salesforce 运维包（与本仓无关）。
