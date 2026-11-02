# PROGRESS — 产品/代码状态账本

> **ROLE**: 跨会话唯一**产品/代码**状态（`AGENTS.md` §9）  
> **READ**: 每会话必读 **交接区** → §SNAPSHOT → §BLOCKED → §DELTA  
> **RULE**: 只记代码与功能；禁记文档/INDEX/规范（`docs/conventions/progress-ledger.md`）  
> **DELTA**: 最新在上 · **最多 5 条**  
> **FACT_CHECK**: 2026-11-02

---

## 交接区

| 字段 | 内容 |
|---|---|
| 阶段 | N 系列收官维护（M0–M9 基线已完成） |
| 本次 | 交友列表滚动修复；我的页 stats 间距 +5dp；高并发 FD/LB/池抬升 + vegeta/k6 万级/写满载；正式包 `v1.0.1-20261102-1855` |
| 未完成 | 商城真实货架；首页真实 RTC 验收；§BLOCKED 四项 |
| 下一步 | 商城 Hub（`docs/12`）；RTC 真机验收；正式短信/支付资质 |
| 坑 | 首页 RTC PARTIAL；商城 Hub PARTIAL；管理端 IMS 凭据未注入；短信仍为 `dev` |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261102-173521-be0b0656` |
| schema | `LatestVersion=95`（`migrations/embed.go`） |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261102-145049` |
| 正式包 | GitHub `LibreGML/broid` · tag `v1.0.1-20261102-1855` · ~79MB |
| 部署 | `scripts/deploy/deploy-server.ps1` · 主机见灾备（文档禁抄密钥） |

---

## 能力速查

| 面 | 状态 |
|---|---|
| 五 Tab | 交友/广场/消息/我的 **DONE**；首页语聊推荐 **PARTIAL**（RTC 待验） |
| 登录 | 密码 DONE；短信 **PARTIAL**（`UGB_SMS_PROVIDER=dev`） |
| IM / 语聊 / 广场 / 关系 / 玩法 / 钱包VIP | 主体 **DONE**；CallKit PARTIAL |
| 商城 / APP 支付 | 占位 DONE；货架与支付资质 **PARTIAL / BLOCKED** |
| Feature 包 | `login friend trend main message mine voiceroom game mall gift web`（family 已下线） |

运行时（无密钥）：`UGB_ENV=production` · 微信支付开 · TIM 生产核实 `false` · wire 默认 `legacy_u_<id>`。

---

## BLOCKED

| ID | 项 |
|---|---|
| B1 | 正式短信通道 |
| B2 | TIM/TRTC 专业版生产核实 |
| B3 | 微信移动应用 + APP 支付资质 |
| B4 | 人脸核身厂商 |

安全余项：`docs/13` R01–R15。

---

## REMOVED（禁恢复）

圈子/Family · 签到/任务中心 · 公会 · 宠物家园 · 靓号/装扮中心入口等（完整名单见历史 ADR/产品决策；勿私自加回）。

---

## DELTA（近 5 条 · 仅代码/功能）

### 1. 2026-11-02 · 交友滚动 + 我的间距 + Release（PASS）
- 交友：`CoordinatorLayout`/`AppBarLayout`，列表不再穿过滤面板
- 我的：`statsRow` marginBottom 40→45dp
- 清空构建缓存重打正式包；GitHub Latest：`v1.0.1-20261102-1855`

### 2. 2026-11-02 · 万级长连接 + 写满载 + 容量抬升（PASS）
- 部署 `20261102-173521-be0b0656`：nofile 65535、LB keepalive 2048、MySQL16/12、Redis64
- vegeta/k6 1k/5k/10k 持有 0 失败；写满载 29VU checks 100% + restore L3
- 工具：`scripts/stress/run-conn-ladder.ps1` · `run-write-load.ps1`

### 3. 2026-11-02 · Android 体积与性能（PASS）
- ABI 仅 ARM；去 libpag/重复资源；大图 WebP；冷启延后重活；Coil/Tab 预热
- debug≈107MB · release≈79MB；真机五 Tab+语聊冒烟 PASS

### 4. 2026-11-02 · 高并发基建双副本（PASS）
- 鉴权 Redis 缓存、LikedBatch、migration 95、Redis IP 限流、`/metrics`
- 双副本 + lb；真机 40931 五 Tab+语聊 PASS（前序 release 已由 §DELTA.2 承接）

### 5. 2026-11-02 · 管理端调账短屏 + 侧栏清剿（PASS）
- 调账 Sheet 短屏限高可滚；侧栏清剿冗余项
- admin static `20261102-145049`
