# PROGRESS — 产品/代码状态账本

> **ROLE**: 跨会话唯一**产品/代码**状态（`AGENTS.md` §9）  
> **READ**: 每会话必读 **交接区** → §SNAPSHOT → §BLOCKED → §DELTA  
> **RULE**: 只记代码与功能；禁记文档/INDEX/规范（`docs/conventions/progress-ledger.md`）  
> **DELTA**: 最新在上 · **最多 5 条**  
> **FACT_CHECK**: 2026-11-03

---

## 交接区

| 字段 | 内容 |
|---|---|
| 阶段 | 玩法重构开工（掼蛋真·2v2 + 匹配；标枪并行） |
| 本次 | 掼蛋 2v2 + 匹配三模式**代码落地**（server `matchmaking`/`guandan` + migration 96；Android 大厅 + 四座桌）；Go 单测 + 隔离 MySQL 集成测 PASS |
| 未完成 | **生产部署（schema 96）**；Android 编译出包 + 真机截图闭环；SOLO 队列压测；标枪可选队列；商城货架；RTC 验收；§BLOCKED |
| 下一步 | `verify-server` → `deploy-server`（含迁移 96）→ `/ready`；`build-install` → 私聊「一起玩→掼蛋」四账号闭环（单排 / 组队 / 房号） |
| 坑 | 现网「掼蛋」=`internal/cards` 实为 1v1 半副牌出单张，**不可**在旧表上加座；短信仍 `dev` |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261102-173521-be0b0656` |
| schema | 代码 `LatestVersion=96`；**生产 95**（96 未部署） |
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

### 1. 2026-11-03 · 掼蛋真·2v2 + 匹配（代码 PASS · 未部署 · 未真机）
- server：`internal/guandan/engine`（10 牌型 + 逢人配 + 升级/过 A + 进贡抗贡 + 超时托管）· `internal/guandan`（行锁视角快照）· `internal/matchmaking`（SOLO/PARTY/ROOM，队列锁行串行配对）· migration 96
- 旧 `api/ugb/cards` invite/accept/rematch → 410 `GAME_MIGRATED`；marker 新增 `ugb_guandan:<房号>` / `ugb_guandanparty:<id>`
- Android：`feature/game/guandan/` 大厅 + 四座桌；私聊掼蛋入口改开大厅；`CardsActivity` 仅重定向
- 证据：`go test ./internal/guandan/... ./internal/minigame/`；`UGB_AUTH_TEST_MYSQL_DSN=… go test ./internal/matchmaking/`（MariaDB 10.11 本地）；API 字段契约脚本无新增失败

### 2. 2026-11-03 · 掼蛋 2v2 / 匹配交接立项（规格 PASS · 代码未动）
- 目标：真掼蛋 2v2 + SOLO/组队/房间匹配；旧 `cards` 冻结
- 同事入口：`docs/specs/guandan-2v2.md`；架构：`docs/adr/0007-guandan-2v2-matchmaking.md`
- 标枪：`fight` 引擎保留，可选挂同一 matchmaking

### 3. 2026-11-02 · 交友滚动 + 我的间距 + Release（PASS）
- 交友：`CoordinatorLayout`/`AppBarLayout`，列表不再穿过滤面板
- 我的：`statsRow` marginBottom 40→45dp
- 正式包：`v1.0.1-20261102-1855`

### 4. 2026-11-02 · 万级长连接 + 写满载 + 容量抬升（PASS）
- 部署 `20261102-173521-be0b0656`：nofile 65535、LB keepalive 2048、MySQL16/12、Redis64
- vegeta/k6 1k/5k/10k 持有 0 失败；写满载 29VU checks 100% + restore L3

### 5. 2026-11-02 · Android 体积与性能（PASS）
- ABI 仅 ARM；去 libpag/重复资源；大图 WebP；冷启延后重活；Coil/Tab 预热
- debug≈107MB · release≈79MB；真机五 Tab+语聊冒烟 PASS
