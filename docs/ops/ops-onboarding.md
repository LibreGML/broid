# 运维上手与值班手册（新同事 Day-1）

> **用途**：让新运维在最短时间看懂「App 是否健康」、出问题能定位、故障能第一时间被发现  
> **适用对象**：运维 / 值班 / 兼管服务器的后端  
> **最后更新**：2026-11-16  
> **状态**：最新  
> **配对**：`troubleshooting.md` · `SEARCH-INDEX.md`（ugb-server）· `diagnose/*` · `disaster-recovery.md` · `tencent-cloud-deploy-plan.md`

---

## 0. 你要盯住的「一张图」

```
用户 App / 管理台
    │ HTTPS
    ▼
公网入口（OpenResty / nginx LB）
    │
    ├─ ugb-api × N（Go，Docker）  ← 业务真相在这里
    ├─ MySQL（库 yougeban，Go 全权；原 Nest 已下线）
    ├─ Redis
    └─ 外部：微信、腾讯云 IM/COS/CI、短信、地图…
```

**健康不等于「机器 ping 通」**：必须同时看  
1）机器/容器活着  
2）`/ready` 业务就绪  
3）`/metrics` 错误与延迟  
4）日志里有没有持续 `slog.Error`  
5）支付/IM 等外部依赖是否抽风  

---

## 1. 第一周必会（按顺序）

| 天 | 目标 | 打开这些 |
|---|---|---|
| D1 | 会探活、会看容器 | 下文 §2；`scripts/diagnose/ready-check.ps1`；生产 SSH + `docker ps` |
| D2 | 会按症状搜代码/配置 | `docs/ops/troubleshooting.md`；`ugb-server/docs/SEARCH-INDEX.md`；`docs/ops/code-map.md` |
| D3 | 会看指标与降级 | `GET …/ugb-api/ready`；指标用 `scripts/diagnose/metrics-check.ps1`（经 SSH，接入见 `docs/ops/prometheus-metrics.md`）；`UGB_DEGRADE_*` |
| D4 | 会发布/回滚 | `docs/ops/gitea-actions.md`；`scripts/deploy/deploy-server.*` |
| D5 | 会容灾与密钥台账 | `docs/ops/disaster-recovery.md`；`docs/ops/credentials-ledger.md`（只看键名，勿扩散真值） |

**给 AI / 自己排障时固定口令**：先丢 `error.code` 或路径，再搜 `ERR:` / `API:` / `LOC:`（见 `ugb-server/docs/SEARCH-INDEX.md`）。

---

## 2. 日常「运行状态」怎么一眼看清

### 2.1 每小时 / 值班开班（人工）

```powershell
# 仓库根
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
powershell -NoProfile -File .\scripts\diagnose\metrics-check.ps1
powershell -NoProfile -File .\scripts\diagnose\diagnose.ps1
```

公网（以现网为准，常见前缀）：

| 检查 | URL 含义 |
|---|---|
| 就绪 | `GET /ugb-api/ready` → DB/Redis/迁移窗是否 OK |
| 指标 JSON | 公网已不开放（403）。用 `scripts\diagnose\metrics-check.ps1` 经 SSH 在主机取数；接入见 `docs/ops/prometheus-metrics.md` |
| 指标 Prometheus | 同上脚本加 `-Format prometheus`；Prometheus 在容器网络内逐副本抓 `ugb-api:8080/metrics` |

**判读口诀**：

| 看到 | 含义 | 下一步 |
|---|---|---|
| ready 失败 | 进程在但业务不可服务 | 查迁移、MySQL、Redis；`schema_guard` / `.env` 键 |
| metrics 5xx 飙升 | API 正在打脸用户 | 按路径/code 搜 `SEARCH-INDEX`；看容器日志 |
| `DEGRADED` | 高峰非关键写被关掉 | 环境变量 `UGB_DEGRADE_NONCRITICAL_WRITES`；看 degrade 中间件 |
| 仅某一副本挂 | LB 后单容器问题 | `docker ps` / `docker logs` 对 `ugb-api` / `ugb-api-2` |

### 2.2 服务器侧（SSH 上生产）

```bash
docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Image}}'
docker logs --since 30m ugb-api 2>&1 | tail -n 200
df -h
free -h
```

重点容器名以现网 compose 为准（双副本 + nginx lb 见并发报告 `docs/ops/concurrency-report-2026-11-02.md`）。

### 2.3 必须「自动喊人」的信号（第一时间发现）

单靠人肉刷新不够。上线后按优先级接告警（腾讯云监控 / 企业微信 / 短信均可）：

| 优先级 | 告警项 | 建议阈值 | 为何 |
|---|---|---|---|
| P0 | 公网 `GET /ugb-api/ready` ≠ 200 | 1 分钟 | 用户侧整体不可用 |
| P0 | 入口 5xx 率超阈值（如 1% 或绝对数） | 1 分钟 | 正在持续失败 |
| P0 | CVM / MySQL 宕机、磁盘 > 90% | 1～5 分钟 | 基础设施 |
| P1 | Redis 宕机或延迟飙升 | 1～5 分钟 | 登录限流/在线/缓存；注意有 fail-open |
| P1 | 单副本 Docker unhealthy | 1 分钟 | LB 后半残 |
| P1 | 证书到期（HTTPS / 微信支付） | 每天 | 突发全站或支付挂 |
| P2 | CPU > 80% 持续 10 分钟 | 5 分钟 | 容量 |
| P2 | 部署流水线 `pipeline-server` 失败 | 事件 | 发版风险 |

**最低可落地（本周就能做）**：  
腾讯云「拨测」打 `/ugb-api/ready` + 云监控磁盘/CPU/MySQL + 告警到运维手机/企微。  
有余力再上：Prometheus 逐副本刮 `ugb-api:8080/metrics`（默认抓取配置即可，见 `docs/ops/prometheus-metrics.md`）+ Grafana 一张「UGB 总览」看板。

---

## 3. 出问题怎么查（标准 5 步）

```
1. 定范围：全站挂？还是登录/支付/IM/语聊房/管理台？
2. 探活：ready → metrics → 容器日志（近 30 分钟 slog）
3. 定性：基础设施 / 配置密钥 / 业务代码 / 外部厂商
4. 定位：docs/ops/troubleshooting.md 对症状
         或 ugb-server/docs/SEARCH-INDEX.md 搜 ERR:/API:/日志原文
5. 处置：回滚发版 / 扩容或重启副本 / 关降级或开降级 / 修配置（先记台账）
```

### 3.1 高频生产对照（摘录）

| 现象 | 先搜 / 先看 |
|---|---|
| 微信扣了款钻石没到 | `MarkPaid` · `/api/ugb/pay/wechat/notify` · 支付证书 |
| 全体 503「高峰降级」 | `DEGRADED` · `UGB_DEGRADE_NONCRITICAL_WRITES` |
| 登录被刷 / 拒绝 | `auth login rejected` · backoff |
| IM 全挂 | `TENCENT_IM_*` · `im rest error` |
| 启动即挂 | `schema_guard` · 迁移版本 · `UGB_MYSQL_DSN` |
| 语聊房状态打架 | `PARTY_ROOM_REVISION_CONFLICT` |

完整表：`ugb-server/docs/SEARCH-INDEX.md` §1～§3。

---

## 4. 权限与红线（避免运维「帮倒忙」）

| 可以 | 不要 |
|---|---|
| 重启 API 容器、看日志、扩盘、查 ready/metrics | 生产手工 ALTER 表（必须走迁移） |
| 按 deploy 脚本发版/回滚 | 把 `.env` / 证书贴到群里或 PR |
| 临时打开/关闭文档记载的降级开关 | 手工改 `ugb_*` 表「先救火」却不记迁移 |
| 在台账登记轮换密钥 | 在流水线日志 `echo` 密钥 |

密钥只认：`docs/ops/credentials-ledger.md` + 服务器受控路径。

---

## 5. 建议交给新人的「交割包」

1. 本文件 + `troubleshooting.md` + `SEARCH-INDEX.md`  
2. 现网拓扑一页纸：域名、LB、容器名、MySQL/Redis 地址（内网）、告警群  
3. SSH / 堡垒机账号（只读日志 + 有限重启）  
4. 腾讯云监控控制台只读或告警接收人  
5. 一次桌面演练：人为停一个 `ugb-api` 副本 → 看告警是否响、LB 是否仍可用、如何 `docker logs` 定位  

---

## 6. 成熟度阶梯（别一次上太重）

| 阶段 | 状态 | 目标 |
|---|---|---|
| L0 现在就能做 | 脚本探活 + 文档排障 | 人在就能查 |
| L1 新人入职当周 | 云拨测 ready + 磁盘/CPU/MySQL 告警到手机 | **故障先喊人** |
| L2 一个月内 | 指标接 Prometheus/Grafana（应用侧已适配，接入见 `docs/ops/prometheus-metrics.md`）；5xx/延迟面板；日志集中（CLS） | 分钟级定位 |
| L3 季度 | 按业务 SLO（登录/支付/IM）分告警；演练回滚与双机切换 | 少熬夜 |

---

## 7. 相关入口速查

| 文档 / 脚本 | 作用 |
|---|---|
| `docs/ops/troubleshooting.md` | 全栈症状 → 位置 |
| `ugb-server/docs/SEARCH-INDEX.md` | Go 后端 ERR/API/日志/环境变量索引 |
| `ugb-server/docs/JAVA-ONBOARDING.md` | 后端代码怎么读（运维兼排查时有用） |
| `scripts/diagnose/*` | ready / metrics / 综合诊断 |
| `docs/ops/gitea-actions.md` | CI/CD 与失败怎么跟 |
| `docs/ops/disaster-recovery.md` | 换机从零恢复 |
| `docs/ops/tencent-cloud-deploy-plan.md` | 经典双机容量与监控预算 |
| `docs/FILE-LOCATOR.md` | 仓库地图 |
