# Gemorin IM / ugb-api 真实并发数据报告

> **文档类型**: 运维观测报告（压测工具原始输出 + 生产 ready/metrics + SSH 拓扑）  
> **采集日**: 2026-11-02（Asia/Shanghai）  
> **刷新**: 2026-11-02 18:06 +08（对照现网配置与 `evidence/2026-11-02/concurrency/`）  
> **环境**: 生产公网 `https://minip.jsxzygb.com/ugb-api`；万级/写压测打主机 loopback `http://127.0.0.1:8080`  
> **发布**: `ugb-server:20261102-173521-be0b0656`  
> **可信度**: 高（数字均可回溯到 evidence 原文；冲突以 evidence 为准）  
> **状态**: 实测快照 · 非营销材料 · 非对外 SLA

---

## 0. 结论摘要（先看这里）

| 维度 | 实测结论 | 评级 |
|---|---|---|
| 可用性 | 公网 `/ready` = ready；MySQL/Redis connected | **优** |
| 万级长连接 | vegeta/k6 **1k / 5k / 10k** 持有；受控档 **0 失败** | **已验证** |
| 业务写满载 | like / social-read / room-visit；29 VU；checks **100%**；**已 restore** | **已验证** |
| L1 读 | loopback 持有 p95 **≈2–10ms**；公网 Runspace 200 并发 p95 **≈38–62ms** | **达标** |
| L1 写 | 写满载 p95 **≈18.7ms**（门槛 &lt;800ms）；错误率 **0%** | **达标** |
| L2 / L3 | 压测后 ready 绿；ugb_* dump restore OK | **达标** |
| 资源等待 | 受控档 `mysqlWait=0`，`redisErrors=0` | **优** |
| 拓扑 | 双副本 `ugb-api` + `ugb-api-2` + nginx lb，均 healthy；`nofile=65535` | **达标** |

**一句话**：在 release `20261102-173521-be0b0656`（FD/LB/池抬升）上，主机侧 vegeta/k6 已验证 **1 万长连接持有 0 失败**（10k：vegeta p95≈1.8ms，k6 hold p95≈9.7ms）；带 backup/restore 的业务写满载 checks 100%、写 p95≈18.7ms。公网 Runspace 读突发（≤200 同时在飞）此前亦满足 L1。

**口径提醒**：早期 vegeta `rate=0` 冲顶曾在 5k 档打出 503（success 93.32%），**不计入**容量结论；受控口径为 `max-workers=N` + `rate≤3000/s` + keepalive。进程内累计 `errors5xx` 会残留该探索窗，**以单次工具报告为准**。

---

## 1. 现网对象与代码预算（2026-11-02 18:06 核验）

### 1.1 拓扑

| 容器 | 镜像 / 角色 | 状态 | `ulimit -n` |
|---|---|---|---|
| `ugb-api` | `ugb-server:20261102-173521-be0b0656` | Up，healthy | **65535** |
| `ugb-api-2` | 同上 | Up，healthy | **65535** |
| `ugb-server` | `nginx:1.27-alpine`（内网 lb → 双 API） | Up，healthy | **65535** |

公网入口仍经 OpenResty → `127.0.0.1:8080`（lb）。万级压测**故意打 loopback**，以测服务容量而非公网单源/TLS。

### 1.2 连接池与 LB（生产 `.env` + 部署文件，无密钥）

| 键 / 项 | 现网值 | 代码约束（`internal/config/config.go`） |
|---|---|---|
| `UGB_MYSQL_MAX_OPEN_CONNS` | **16** / 副本 | 默认 12，上限 **24** |
| `UGB_MYSQL_MAX_IDLE_CONNS` | **12** | ≤ MaxOpen |
| `UGB_REDIS_POOL_SIZE` | **64** | 默认 32，上限 **128** |
| lb 上游 `keepalive` | **2048**（`deploy/lb.conf`） | — |
| lb `keepalive_requests` | **10000** | — |
| nginx `worker_connections` | **16384**（`deploy/nginx-main.conf`） | — |
| nginx `worker_rlimit_nofile` | **65535** | — |
| 容器 `nofile` | soft/hard **65535**（`docker-compose.yml` api/api2/lb） | — |
| HTTP `IdleTimeout` | **120s**（`cmd/server/main.go`） | — |

MySQL 主机（同机 1Panel，2026-11-02 18:06）：

| 指标 | 值 |
|---|---|
| `max_connections` | **151**（默认；压测窗曾临时 `SET GLOBAL 400`，**未持久化**） |
| `Threads_connected` | 40 |
| `Max_used_connections` | 48 |

双副本 ugb 预算：`2 × 16 = 32` 打开连接（Nest 已下线，不再预留共库份额）；相对 `max_connections=151` 有余量，**未**再抬 MySQL 全局上限作为常驻配置。

### 1.3 压测工具与脚本（与仓内代码一致）

| 脚本 | 用途 |
|---|---|
| `scripts/stress/run-conn-ladder.ps1` | vegeta + k6：**1k→5k→10k** 长连接阶梯（默认 loopback） |
| `scripts/stress/run-write-load.ps1` | 写满载：backup → 多账号 k6 → restore |
| `scripts/stress/install-remote-tools.ps1` | 远端 `/opt/200gb-ssd/ugb-stress/bin/{vegeta,k6}`（本机上传优先） |
| `scripts/stress/mint-stress-token[-pool].ps1` | 压测池短信登录（现网 `UGB_SMS_PROVIDER=dev`） |
| `scripts/stress/backup-pre-stress.ps1` / `restore-post-stress.ps1` | L3 闸门 |
| `scripts/stress/run-ladder.ps1` | 公网 Runspace 冒烟（burst 封顶 200；S2=`/api/ugb/trends?limit=20`） |
| `scripts/stress/_remote_pool_boost.sh` | 远端池/FD/somaxconn 抬升后 recreate |

Header：`X-Ugb-Stress: 1`。熔断：工具错误率 &gt;5% 或 `/ready` 失败即停。  
权威门槛：`docs/specs/high-concurrency.md`。

### 1.4 方法学（必须读）

1. **万级口径** = 生产机 loopback 上的 vegeta/k6，不是开发机公网 Runspace 的「标称 n」。  
2. **vegeta 受控档**：`-max-workers=N -rate=min(N,3000)/1s -keepalive`。`rate=0` 会在 4c 主机上把吞吐打出假 503，仅作反例保留。  
3. **k6 持有档**：`ramping-vus` 至 N，`HOLD_SEC` 保活；`vus_max` ≈ 并发连接档。  
4. **写满载**：每 VU 独占压测账号，避免同用户并发 like 撞唯一键；路径均为 `ugb_*` 可 restore 面。  
5. **`/metrics.latencyMs`** = 进程内采样，不含公网 RTT；累计 `errors5xx` 含历史探索窗，**不能**单独否定受控档结论。

---

## 2. 原始数据归档

| 数据集 | 路径 |
|---|---|
| **vegeta/k6 受控主证据（5k/10k）** | `evidence/2026-11-02/concurrency/conn-ladder-v2/` |
| vegeta/k6 1k + 探索反例 | `evidence/2026-11-02/concurrency/conn-ladder/` |
| **写满载主证据 + restore** | `evidence/2026-11-02/concurrency/write-load-v2/` |
| 写满载探索（单账号撞键，已作废为结论） | `evidence/2026-11-02/concurrency/write-load/` |
| 验收摘录 | `evidence/2026-11-02/concurrency/verdict-10k-write.md` |
| 报告刷新 ready/metrics/拓扑 | `evidence/2026-11-02/concurrency/report-refresh/` |
| 公网 Runspace 加压（历史） | `evidence/2026-11-02/concurrency/ladder-boost-rs/` |
| 公网复跑 burst | `evidence/2026-11-02/concurrency/report-raw/` |
| 真机 UX（并行） | `evidence/2026-11-02/concurrency-android/` |
| 压测 dump 台账 | `server-handoff/stress/20261102-180104/`（大包 gitignore） |

---

## 3. 主证据 A · vegeta / k6 万级长连接

目标：`http://127.0.0.1:8080/ready`（除非另注）；时长单档约 45s 持有窗。

### 3.1 vegeta

| 档 | 参数要点 | success | p95 | 请求数 | 证据 |
|---|---|---|---|---|---|
| 1k | `rate=0`，workers=1000（冲顶探索） | **100%** | 347.6ms | 323997 | `conn-ladder/vegeta-1000.*` |
| 5k | `rate=0`，workers=5000（**反例**） | **93.32%**（503×20865） | 2054ms | 312229 | `conn-ladder/vegeta-5000.*` |
| 5k | **受控** `rate=3000/s`，workers=5000 | **100%** | **1.75ms** | 135000 | `conn-ladder-v2/vegeta-5000.*` |
| 10k | **受控** `rate=3000/s`，workers=10000 | **100%** | **1.79ms** | 135000 | `conn-ladder-v2/vegeta-10000.*` |

受控档状态码均为 **200**；QPS 平台约 **3000**（受脚本封顶，非主机打满吞吐）。

### 3.2 k6 长连接持有（`k6/read-hold.js`）

| 档 | `vus_max` | checks | http_req_failed | http_req_duration p95 | 证据 |
|---|---|---|---|---|---|
| 1k | 1000 | 100% | 0% | **1.88ms** | `conn-ladder/k6-1000.*` |
| 5k | 5000 | 100% | 0% | **3.24ms** | `conn-ladder-v2/k6-5000.*` |
| 10k | **10000** | 100% | 0% | **9.70ms** | `conn-ladder-v2/k6-10000.*` |

10k 档约 19.2 万次 HTTP 采样，checks `192335/192335` PASS。

---

## 4. 主证据 B · 业务写满载 + L3 restore

| 项 | 事实 |
|---|---|
| 编排 | `run-write-load.ps1` |
| stamp | `20261102-180104` |
| 账号池 | **29** 个压测号（短信 mint；IP 限流导致未凑满 50） |
| VUs | **29**（1 VU / token，消除 like 唯一键踩踏） |
| 时长 | 90s |
| 路径 | `POST/DELETE /api/ugb/trends/:id/like`；`POST .../social/visitors/read`；`POST .../user-notices/read-all`；`POST .../home/room-visit` |
| trend / room | `80,72,66,65,63,62` / `72..65` |
| checks | **100%**（102565 / 102565） |
| http_req_failed | **0%** |
| http_req_duration p95 | **18.70ms** |
| iterations | 20513（≈228/s） |
| restore | `mysql_restore_ok`；公网 `/ready` ready |
| 证据 | `write-load-v2/write-k6.{txt,json}` + handoff stamp |

**作废对照**：`write-load/` 单 token×200 VU 撞 like 唯一键 → fail≈4.83%，**不得**引用为容量结论。

---

## 5. 辅证据 · 公网 Runspace 读突发（历史，仍有效）

工具：`run-ladder.ps1`（Runspace）；burst 封顶 **200**；目标公网 `/ready`、`/metrics`。

### 5.1 加压主表（16:13，`ladder-boost-rs`）

| 阶段 | 标称 n | burst | ok/fail | 客户端 p95 (ms) | 错误率 |
|---|---|---|---|---|---|
| S0 `/ready` | 200–2000 | 200 | 200/0 | 38.3–52.3 | 0% |
| S1 `/metrics` | 200–2000 | 200 | 200/0 | 39.6–61.7 | 0% |

压后进程内：`errors5xx=0`，`mysqlWait=0`，latency p99=4ms。

### 5.2 当日复跑（16:42，`report-raw/fresh-burst.json`）

| 路径 | n | ok/fail | p95 (ms) |
|---|---|---|---|
| `/ready` / `/metrics` | 50–200 | 全 0 失败 | 主部落在 **33–57**；单次 `/ready` n=50 抖到 195.7（仍 &lt;300） |

说明：此段证明**公网端到端**体验；**不能**外推为万级连接（同时在飞以 burst=200 为准）。

### 5.3 真机 UX（并行）

设备 `192.168.0.129:40931`：五 Tab + 语聊进房 PASS（UI 延迟 12ms）。OkHttp Dispatcher=64 / Pool=32 服务客户端多连接，**≠** 服务端万级证明。

---

## 6. L1 / L2 / L3 对照

| 门槛 | 要求 | 实测 | 判定 |
|---|---|---|---|
| L1 读 P95 | &lt; 300ms | k6 10k **9.7ms**；公网 200 并发 **≈38–62ms** | **PASS** |
| L1 写 P95 | &lt; 800ms | 写满载 **18.7ms** | **PASS** |
| L1 错误率 | &lt; 0.5% | 受控长连接与写满载均为 **0%** | **PASS** |
| L2 5xx | 压测窗 &lt; 1%；无长时全站不可用 | 受控档 0；压后公网 ready | **PASS** |
| L3 restore | ugb_* 与测前一致 + ready | stamp `20261102-180104` restore OK | **PASS** |

---

## 7. 客观评估

### 7.1 有数据支撑的优点

1. **真·万级持有**：k6 `vus_max=10000` + vegeta `max-workers=10000` 受控档双工具交叉，0 失败。  
2. **写路径不再空白**：多账号 like/social/room-visit + L3 restore 闭环。  
3. **系统层瓶颈已拆除**：容器 FD 从 1024 → 65535；LB worker/keepalive 与池参数与代码上限对齐。  
4. **公网读体验仍稳**：Runspace 200 并发 p95≈50ms 量级。

### 7.2 限制（禁止夸大）

1. 万级证据在 **loopback**，未证明跨运营商 TLS 下的 10k。  
2. vegeta 受控档 QPS **封顶 3000**，不是「单机无限吞吐」。  
3. 写满载 VU=**29**（账号 mint 受 `/api/auth` IP 60/min 限制）；证明的是**写路径正确性与延迟**，不是「写路径也到 1 万 VU」。  
4. 未覆盖：真实支付/礼物扣款、进房信令洪峰、异地多源 1k、分副本独立 `/metrics` 拆解。  
5. 现网 `max_connections=151` 为 MySQL 默认；若未来持续抬 MaxOpen，按 `N × MaxOpen` 重算即可（无 Nest 共库占用）。  
6. 进程累计 `errors5xx`（刷新时见 11935）含探索窗 503，解读时必须对照单次 vegeta/k6 文本。

### 7.3 综合打分（满分 5，锚定数据）

| 项 | 分 | 依据 |
|---|---|---|
| 可用性 / ready | 5.0 | 全程可恢复 ready |
| 读路径延迟（loopback 持有） | 4.9 | 10k p95 个位数～十余 ms |
| 公网短突发读 | 4.6 | 200 并发稳；非万级 |
| 万级长连接 | 4.8 | 双工具 10k 受控 100% |
| 业务写 + restore | 4.6 | 0 失败 + L3；VU 规模受限 |
| **加权综合** | **≈4.7 / 5** | 「1 万持有 + 写满载有工具级证据；吞吐/写 VU/公网多源仍有边界」 |

### 7.4 建议的下一测

1. 公网多源对鉴权 `GET /api/ugb/trends` 的 1k 对照（体验，非容量）。  
2. 提高压测账号池（错峰 mint 或专用签发）后再做写 VU 上台阶。  
3. 分副本 metrics（lb 打散后的 mysqlWait）。  
4. 若常驻需要更高 MySQL 打开连接，先改 `max_connections` 并按副本数重算，再动代码上限。

---

## 8. 可复现命令

```powershell
# 现网冒烟
Invoke-WebRequest https://minip.jsxzygb.com/ugb-api/ready -UseBasicParsing
Invoke-WebRequest https://minip.jsxzygb.com/ugb-api/metrics -UseBasicParsing

# 万级长连接（生产机 loopback；需 SSH 密钥）
powershell -NoProfile -File .\scripts\stress\run-conn-ladder.ps1 `
  -Levels '1000,5000,10000' `
  -EvidenceDir .\evidence\$(Get-Date -Format yyyy-MM-dd)\concurrency\conn-ladder-rerun

# 写满载（强制 backup → restore）
powershell -NoProfile -File .\scripts\stress\run-write-load.ps1 `
  -VUs 50 -TokenCount 50 -Duration '90s' `
  -EvidenceDir .\evidence\$(Get-Date -Format yyyy-MM-dd)\concurrency\write-load-rerun

# 公网 Runspace 冒烟（burst≤200）
powershell -NoProfile -File .\scripts\stress\run-ladder.ps1 `
  -MaxStage 1 -Levels '200,500,1000,2000'
```

---

## 9. 签署

| 项 | 内容 |
|---|---|
| 数据采集 | vegeta v12.12.0 · k6 v0.54.0 · SSH 拓扑 · 公网 ready/metrics |
| 报告撰写 / 全面刷新 | 2026-11-02 |
| 利益声明 | 内部工程观测，不构成对外 SLA |
| 造假审查 | 表内数字以 §2 evidence 原文为准 |

**对外可用的克制表述**：  
截至 2026-11-02，生产双副本 ugb-api（`20261102-173521-be0b0656`，MySQL16/Redis64，容器 FD 65535，LB keepalive 2048）在主机 loopback 上经 vegeta/k6 验证 **1k/5k/10k 长连接持有 0 失败**（10k p95 约 2–10ms），并以 backup/restore 完成业务写满载（29 VU，写 p95≈19ms，错误率 0）。公网 200 并发读突发此前亦满足 L1；更大规模写 VU、异地多源与支付类写路径仍不在本报告证明范围内。
