# Gemorin IM / ugb-api 真实并发数据报告

> **文档类型**: 运维观测报告（只读压测 + 生产 metrics）  
> **采集日**: 2026-11-02（Asia/Shanghai）  
> **环境**: 生产公网 `https://minip.jsxzygb.com/ugb-api`  
> **发布**: `ugb-server:20261102-155944-7eee13c6`  
> **可信度**: 高（数字均可回溯到 `evidence/2026-11-02/concurrency/` 与本机复跑原始文件）  
> **状态**: 实测快照 · 非营销材料

---

## 0. 结论摘要（先看这里）

| 维度 | 实测结论 | 评级 |
|---|---|---|
| 可用性 | 全程 `/ready` = ready；MySQL/Redis connected | **优** |
| 错误率 | 阶梯与复跑 **0%** HTTP 失败；生产 `errors5xx=0` | **优** |
| 服务端延迟 | `/metrics` 进程内 **p50≈0–1ms，p99≈4ms** | **优** |
| 客户端端到端 | 单机 Runspace 并发 200：公网 RTT **p95≈38–62ms**（读路径） | **优（相对 L1）** |
| 资源等待 | `mysqlWait=0`，`redisErrors=0` | **优** |
| 拓扑 | 双 Go 副本 `ugb-api` + `ugb-api-2` + nginx lb，均 healthy | **达标** |
| 相对 L1 门槛 | 读 P95≪300ms；错误率≪0.5% | **达标** |
| 未覆盖能力 | 未做 vegeta/k6 **真·万级长连接**；未冲业务写路径满载 | **有边界** |

**一句话**：在「双副本 + 池抬升后的生产读路径」上，当前服务端延迟与错误率表现优秀；单机可控并发（≤200 同时在飞请求）下公网端到端亦稳定。但本报告**不能**外推为「已验证 2 万长连接业务满载」。

---

## 1. 测试对象与边界

### 1.1 生产拓扑（SSH 实测 2026-11-02 16:43 +08）

| 容器 | 镜像 / 角色 | 状态 |
|---|---|---|
| `ugb-api` | `ugb-server:20261102-155944-7eee13c6` | Up，healthy |
| `ugb-api-2` | 同上 | Up，healthy |
| `ugb-server` | `nginx:1.27-alpine`（入口 lb） | Up，healthy |

连接池（生产 `.env`，非密钥）：

| 键 | 值 |
|---|---|
| `UGB_MYSQL_MAX_OPEN_CONNS` | 12（每副本） |
| `UGB_MYSQL_MAX_IDLE_CONNS` | 8 |
| `UGB_REDIS_POOL_SIZE` | 32 |
| lb `keepalive` | 64（部署配置） |

双副本理论 MySQL 打开连接预算：`2 × 12 = 24`（另有 Nest 等同机消费者，故未盲目抬更高）。

### 1.2 压测方法（必须读）

| 项 | 事实 |
|---|---|
| 入口脚本 | `scripts/stress/run-ladder.ps1` |
| 目标 URL | 公网 `/ugb-api/ready`（S0）、`/ugb-api/metrics`（S1） |
| Header | `X-Ugb-Stress: 1` |
| 熔断 | 错误率 >5% 或 `/ready` 失败即停 |
| 写路径 | **未冲顶**（避免污染生产账本） |
| 鉴权业务 feed | S2 需 token；本轮主证据为 S0/S1 |
| 客户端机 | 开发机 PowerShell 5.1 → 公网腾讯云 |

**方法学偏差（客观披露）**：

1. **Start-Job 档**（`ladder-boost`）进程开销大，会把客户端 p95 抬高（冷启动曾见 5281ms），**不代表**服务端变慢。  
2. **Runspace 档**（`ladder-boost-rs` 与本报告复跑）更接近真实网络 RTT。  
3. `n=2000` 时脚本将 **burst 封顶 200**（单机 Runspace 保护），故「标称 n」≠「同时在飞连接数」；真实同时在飞峰值以 **burst** 为准。  
4. `/metrics` 的 `latencyMs` 为 **服务进程内**采样，不含公网 RTT。  
5. 未使用独立压测机房的 vegeta/k6 万级长连接。

权威门槛：`docs/specs/high-concurrency.md` / `scripts/stress/acceptance.md`  
- L1：读 P95 &lt; 300ms；写 P95 &lt; 800ms；错误率 &lt; 0.5%  
- L2：5xx &lt; 1%  
- L3：有写压测才要求 restore 一致性（本轮只读 → restore N/A）

---

## 2. 原始数据归档

| 数据集 | 路径 |
|---|---|
| 初阶梯（小并发 Job） | `evidence/2026-11-02/concurrency/ladder/ladder-log.txt` |
| 加压 Job 档 | `evidence/2026-11-02/concurrency/ladder-boost/ladder-log.txt` |
| 加压 Runspace 档（主证据） | `evidence/2026-11-02/concurrency/ladder-boost-rs/ladder-log.txt` |
| 收口验收摘录 | `evidence/2026-11-02/concurrency/acceptance-boost.md` |
| 报告当日复跑 JSON | `evidence/2026-11-02/concurrency/report-raw/fresh-burst.json` |
| 报告当日 ready/metrics | `evidence/2026-11-02/concurrency/report-raw/` |
| 拓扑快照 | `evidence/2026-11-02/concurrency/report-raw/topology.txt` |
| 真机 UX（并行会话） | `evidence/2026-11-02/concurrency-android/` |

---

## 3. 阶梯压测结果（历史主证据）

### 3.1 小并发冒烟 · Job 实现（15:48）

路径：`/ready`、`/metrics`；错误率均为 **0%**。

| 阶段 | n=burst | ok/fail | 客户端 p95 (ms) |
|---|---|---|---|
| S0 `/ready` | 5 | 5/0 | 256.3 |
| S0 | 10 | 10/0 | 618.3 |
| S0 | 20 | 20/0 | 608.1 |
| S1 `/metrics` | 5 | 5/0 | 394.0 |
| S1 | 10 | 10/0 | 432.6 |
| S1 | 20 | 20/0 | 514.2 |

评价：功能通；p95 偏高主要来自 **Job 调度开销 + 公网**，仅作连通性证据。

### 3.2 加压 · Job 实现（16:04–16:12）

| 阶段 | 标称 n | 实际 burst | ok/fail | 客户端 p95 (ms) | 错误率 |
|---|---|---|---|---|---|
| S0 | 100 | 100 | 100/0 | **5281.2**（冷启动异常值） | 0% |
| S0 | 300 | 120 | 120/0 | 719.7 | 0% |
| S0 | 600 | 120 | 120/0 | 594.4 | 0% |
| S0 | 1000 | 120 | 120/0 | 728.6 | 0% |
| S1 | 100 | 100 | 100/0 | 678.7 | 0% |
| S1 | 300 | 120 | 120/0 | 581.5 | 0% |
| S1 | 600 | 120 | 120/0 | 828.0 | 0% |
| S1 | 1000 | 120 | 120/0 | 593.1 | 0% |

评价：错误率仍 0；首档 5281ms **不可**当作容量结论，应视为工具噪声。稳态 Job 档公网 p95 约 **0.6–0.8s**（仍含 Job 税）。

### 3.3 加压 · Runspace 实现（主证据，16:13:47–16:13:54）

同时在飞封顶 **burst=200**；标称 n 仅表示阶梯意图。

| 阶段 | 标称 n | burst | ok/fail | 客户端 p95 (ms) | 错误率 |
|---|---|---|---|---|---|
| S0 `/ready` | 200 | 200 | 200/0 | 47.8 | 0% |
| S0 | 500 | 200 | 200/0 | 52.3 | 0% |
| S0 | 1000 | 200 | 200/0 | 43.7 | 0% |
| S0 | 2000 | 200 | 200/0 | 38.3 | 0% |
| S1 `/metrics` | 200 | 200 | 200/0 | 61.7 | 0% |
| S1 | 500 | 200 | 200/0 | 43.4 | 0% |
| S1 | 1000 | 200 | 200/0 | 39.6 | 0% |
| S1 | 2000 | 200 | 200/0 | 54.8 | 0% |

压后生产 `/metrics`（`ladder-boost-rs/metrics-after.json`）：

```json
{
  "status": "ok",
  "uptimeSec": 590,
  "requests": 1444,
  "qps": 2.45,
  "errors5xx": 0,
  "authFail": 0,
  "redisErrors": 0,
  "mysqlWait": 0,
  "latencyMs": { "samples": 1444, "p50": 0, "p95": 0, "p99": 4 }
}
```

评价：这是本报告的 **容量主证据**。在 200 并发读路径下，公网端到端 p95 约 **40–62ms**，远低于 L1 的 300ms；服务端 p99=4ms，零 5xx、零 MySQL 等待。

---

## 4. 报告当日复跑（16:42–16:43 +08，防过期）

工具：同一 Runspace 方法；目标仍为公网。原始：`report-raw/fresh-burst.json`。

| 路径 | 并发 n | ok | fail | 错误率% | p50 | p95 | p99 | 墙钟 ms |
|---|---|---|---|---|---|---|---|---|
| `/ready` | 50 | 50 | 0 | 0 | 44.6 | 195.7 | 225.6 | 556 |
| `/metrics` | 50 | 50 | 0 | 0 | 26.8 | 33.6 | 44.5 | 247 |
| `/ready` | 100 | 100 | 0 | 0 | 27.6 | 58.7 | 66.6 | 410 |
| `/metrics` | 100 | 100 | 0 | 0 | 26.1 | 50.5 | 54.6 | 367 |
| `/ready` | 200 | 200 | 0 | 0 | 29.2 | 51.1 | 58.3 | 650 |
| `/metrics` | 200 | 200 | 0 | 0 | 29.5 | 56.6 | 69.4 | 676 |

说明：`/ready` n=50 的 p95=195.7ms 高于同档 `/metrics`，属单次采样抖动（仍 &lt;300ms L1）；n=100/200 回落到 ~50ms 量级，与 §3.3 一致。

复跑后 `/metrics`（进程内）：

| 指标 | 值 |
|---|---|
| uptimeSec | 2335 |
| requests（累计） | 2266 |
| qps（窗口） | ≈0.97 |
| errors5xx | **0** |
| redisErrors | **0** |
| mysqlWait | **0** |
| latency p50 / p95 / p99 | **0 / 1 / 4** ms |
| `/ready` | status=ready；mysql/redis connected |

---

## 5. 与 SLO / 产品体验对照

### 5.1 L1 / L2（本轮可判定部分）

| 门槛 | 要求 | 实测 | 判定 |
|---|---|---|---|
| L1 读 P95 | &lt; 300ms | 客户端主证据 38–62ms；服务端 0–1ms | **PASS** |
| L1 错误率 | &lt; 0.5% | 0% | **PASS** |
| L1 写 P95 | &lt; 800ms | **未测写路径** | **未覆盖** |
| L2 5xx | &lt; 1% | 0 | **PASS** |
| L3 restore | 写压后一致 | 只读 → N/A | **不适用** |

### 5.2 真机体验（并行证据，非压测机）

设备：`192.168.0.129:40931`（见 `concurrency-android/verdict.md`）。

| 场景 | 结果 |
|---|---|
| 首页 / 交友 / 广场 / 消息 | PASS |
| 语聊房进房 | PASS，UI 显示延迟 **12ms** |
| 加压配置后复装机 | PASS |

客户端侧已配合 OkHttp Dispatcher=64 / ConnectionPool=32；这支撑「多图 feed + 回房悬浮」同时存活，但 **不等于** 服务端万级连接证明。

---

## 6. 客观评估

### 6.1 做得好的地方（有数据支撑）

1. **稳定性**：多轮阶梯与复跑错误率均为 0，生产 `errors5xx=0`。  
2. **服务端处理极轻**：进程内 p99 稳定在 4ms，`mysqlWait=0` 说明当前读压未打满连接池。  
3. **水平扩展形态正确**：双副本 + lb，容器 healthy，池参数已按双实例预算抬到 MySQL12/Redis32。  
4. **公网读路径体验**：200 并发下端到端 p95 约 50ms，对移动端用户体感为「快」。  

### 6.2 限制与不可夸大之处

1. **并发峰值口径**：真实同时在飞请求验证到 **200**，不是脚本字面的 2000，更不是 20000。  
2. **路径偏「健康检查」**：`/ready`、`/metrics` 远轻于动态 feed、鉴权、钱包、进房信令；业务热点需另开带 token 的 S2+ 与写压。  
3. **单源压测**：请求全部来自一台开发机，不能暴露跨地域、跨运营商、TLS 会话复用差异。  
4. **窗口 QPS 低**：metrics 窗口 qps≈1–2.5，反映「短突发 + 长空闲」而非持续高压平台。  
5. **authFail 偶发非零**（复跑后为 1–2）：量级极低，需持续观察，但不足以否定本轮读路径结论。  

### 6.3 综合打分（满分 5，主观但锚定数据）

| 项 | 分 | 依据 |
|---|---|---|
| 读路径正确性 / 可用性 | 5.0 | ready 全程绿，0 失败 |
| 读路径延迟 | 4.8 | 服务端极优；公网 p95 优；偶发抖动 |
| 当前配置下的短突发并发 | 4.5 | 200 并发稳；未测更高同时在飞 |
| 业务写 / 鉴权热点 | 2.0 | 证据不足（刻意未冲） |
| 万级长连接宣称 | 1.5 | **无** vegeta/k6 级证据 |
| **加权综合（运维可读性）** | **≈4.2 / 5** | 「生产读路径优秀；容量叙事需克制」 |

### 6.4 建议的下一测（若要升级结论）

1. 独立压测机 + vegeta/k6：目标 **1k / 5k / 10k** 长连接，路径含鉴权 feed。  
2. 受控写路径（礼物/点赞）在预发或带 restore 闸门的生产窗口。  
3. 观察双副本各自 `/metrics`（经 lb 打散后的分副本 mysqlWait）。  
4. 将 Android 真机与服务端阶梯时间轴对齐，做「用户可感知延迟」对照表。

---

## 7. 可复现命令

```powershell
# Ready
Invoke-WebRequest https://minip.jsxzygb.com/ugb-api/ready -UseBasicParsing

# Metrics
Invoke-WebRequest https://minip.jsxzygb.com/ugb-api/metrics -UseBasicParsing

# 阶梯（Runspace 实现已内置于脚本）
powershell -NoProfile -File .\scripts\stress\run-ladder.ps1 `
  -MaxStage 1 -Levels '200,500,1000,2000' `
  -EvidenceDir .\evidence\$(Get-Date -Format yyyy-MM-dd)\concurrency\ladder-rerun
```

---

## 8. 签署

| 项 | 内容 |
|---|---|
| 数据采集 | 自动化脚本 + SSH 拓扑核验 |
| 报告撰写 | 2026-11-02 |
| 利益声明 | 本文件为内部工程观测，不构成对外 SLA 承诺 |
| 数据造假审查 | 表内数字均可在 §2 路径原文核对；若冲突以 evidence 文件为准 |

**最终表述（对外可用的克制版）**：  
截至 2026-11-02，生产双副本 ugb-api 在只读健康/指标路径上，于单机 200 并发突发下保持 **0 错误**、公网 p95 约 **50ms**、服务端 p99 **4ms**，满足仓库 L1 读延迟与错误率门槛；更高并发与写负载尚待专项工具验证。
