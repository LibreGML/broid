# 高并发 · 观测门槛与压测隔离

> **用途**: 20k 档优化/压测的验收门槛与隔离约定  
> **状态**: 最新  
> **配对**: `scripts/stress/*` · `GET /metrics` · `GET /ready`

## 0. 观测

| 面 | 路径 |
|---|---|
| Ready | `GET /ugb-api/ready` |
| Metrics JSON | 公网 403；`scripts/diagnose/metrics-fetch.ps1`（经 SSH，可按副本） |
| Metrics Prometheus | 同上加 `-Format prometheus`；接入见 `docs/ops/prometheus-metrics.md` |
| 采证目录 | `evidence/<yyyy-MM-dd>/concurrency/` |
| 压测台账 | `server-handoff/stress/<stamp>/manifest.json`（大包 gitignore） |

## 1. 分档验收（L1 / L2 / L3）

| 档 | 门槛 |
|---|---|
| **L1 稳态** | 核心读 P95 &lt; 300ms；写 P95 &lt; 800ms；错误率 &lt; 0.5% |
| **L2 峰值** | 压测窗 5xx &lt; 1%；无长时间全站不可用；正常账号抽检登录/广场/消息/进房 PASS |
| **L3 恢复** | restore 后关键表校验与测前快照一致；schema version 对齐；`/ready` PASS |

客户端：Trend / Message / VoiceRoom 真机慢帧采样；禁止口头「不卡」。

## 2. 压测隔离

- Header：`X-Ugb-Stress: 1`
- 账号：专用压测池；biz 前缀 `STRESS_`；禁止打真实老板号 / 福利池特殊账号 / 真实支付
- 降级开关（默认关）：`UGB_DEGRADE_NONCRITICAL_WRITES=true`（访客等非关键写 503）

## 3. 连接预算

- MySQL：`N × UGB_MYSQL_MAX_OPEN_CONNS < max_connections`（默认 MaxOpen=12，上限 24；生产双副本常用 16；Nest 已下线无共库预留）
- Redis：`UGB_REDIS_POOL_SIZE`（默认 32，上限 128；生产常用 64）
- LB：`keepalive 2048` / `worker_connections 16384` / 容器 `nofile 65535`（见 `deploy/lb.conf` · `nginx-main.conf`）
- 现网双实例：`api` + `api2` + 主机侧 `lb` → `127.0.0.1:8080`
- **滚动发布**：摘 upstream → 排水 → 单副本重建 → 回挂（`ugb_deploy.sh` `roll_to_image`）；LB `proxy_next_upstream` 遇 502/503 打另一台

## 4. 万级长连接 + 写满载入口

| 脚本 | 用途 |
|---|---|
| `scripts/stress/install-remote-tools.ps1` | 远端安装 vegeta + k6 |
| `scripts/stress/run-conn-ladder.ps1` | vegeta/k6：**1k → 5k → 10k** 长连接阶梯（默认打主机 `127.0.0.1:8080`） |
| `scripts/stress/run-write-load.ps1` | 业务写满载（like / room-visit / social-read）；强制 backup→restore |
| `scripts/stress/mint-stress-token.ps1` | 压测池短信登录拿 Bearer |

熔断：错误率 >5% 或 `/ready` 失败即停。写压测必须过 L3 restore。
