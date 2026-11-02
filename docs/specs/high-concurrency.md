# 高并发 · 观测门槛与压测隔离

> **用途**: 20k 档优化/压测的验收门槛与隔离约定  
> **状态**: 最新  
> **配对**: `scripts/stress/*` · `GET /metrics` · `GET /ready`

## 0. 观测

| 面 | 路径 |
|---|---|
| Ready | `GET /ugb-api/ready` |
| Metrics JSON | `GET /ugb-api/metrics` |
| Metrics Prometheus | `GET /ugb-api/metrics?format=prometheus` |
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

- MySQL：`N × UGB_MYSQL_MAX_OPEN_CONNS + Nest < max_connections`（默认 MaxOpen=8，上限 16）
- Redis：`UGB_REDIS_POOL_SIZE`（默认 8，上限 64）
- 现网双实例：`api` + `api2` + 主机侧 `lb` → `127.0.0.1:8080`
