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
| 阶段 | CI/运营收尾（分支 `fix/ci-ops-webadmin-2`，未部署）：官网联系表单 + 压测隔离/凭据 + 每夜 staging 只读回归 + 后台字段/回跳/重复提交 + 镜像保留 + 双副本演练 |
| 本次 | 见 DELTA 1：官网联系表单接口（迁移 114）+ 共享轮询 + 画布降级；压测只跑清单表/隔离库、遇资金表拒绝、token 移出证据；Android Live 测试改 staging 基址 + 每夜只读回归；后台分类字段对齐、登录回跳兼容、发送中早退、弹窗失败不关；镜像清理保留回滚镜像 + 双副本演练脚本 |
| 未完成 | 部署 schema 114（含新接口，B5 本机无生产密钥，待 main CD）；官网/后台未构建（无 node_modules、npm 离线被策略禁用）；PowerShell 未执行（无 pwsh）；Android 未编译（无 SDK）；压测/演练未在隔离环境实跑 |
| 下一步 | 合并本 PR → Gitea CD 部署 114 → 官网提交一条联系表单验证三态 → 隔离环境跑 `backup/run-write-load/restore` 验证清单表与清理 → 配仓库变量 `UGB_STAGING_API_BASE_URL` 后观察每夜只读回归 → 隔离环境 `drill-dual-replica.sh --execute` 四场景 |
| 坑 | MySQL `ON CONFLICT DO NOTHING` 的 RowsAffected 不可靠（会把重复当新写入）→ 先查 + 唯一索引 1062 兜底；GORM `Updates` 自带事务（sqlmock 需 Begin/Commit）；Admin `ctx.run` 吞异常（必须按返回值决定关弹窗）；npm 离线安装被 `EALLOWREMOTE` 阻断；当前开发机没有生产 SSH 密钥 |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261112-150603-ca1e6311`（Go · `/opt/200gb-ssd/ugb-server` · ready） |
| schema | 生产 **108**（vip_privacy hide_popularity + allow_view_fans） |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261106-143203` |
| 官网 | `https://minip.jsxzygb.com/` · `ugb-office` static `20261108-143931` |
| 正式包 | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（`1.0-20261113-1735` · ~89MB · SHA256 `BCAD041A…0F2600` · 非 GitHub） |
| 部署 | `scripts/deploy/deploy-server.ps1` · `deploy-office.ps1` · 主机见灾备（文档禁抄密钥） |

---

## 能力速查

| 面 | 状态 |
|---|---|
| 五 Tab | 交友/广场/消息/我的 **DONE**；首页语聊推荐 **PARTIAL**（RTC 待验） |
| 登录 | 密码 DONE；短信 **PARTIAL**（`UGB_SMS_PROVIDER=dev`）；UI 蓝紫主题本地已合入 |
| IM / 语聊 / 广场 / 关系 / 玩法 / 钱包VIP | 主体 **DONE**；CallKit PARTIAL |
| 图片安审 | **DONE**：COS + CI；**审后可见**（动态图/头像/相册/背景）+ 驳回站内信 |
| 商城 / APP 支付 | 占位 DONE；货架与支付资质 **PARTIAL / BLOCKED** |
| Feature 包 | `login friend trend main message mine voiceroom game mall gift web`（family 已下线） |

运行时（无密钥）：`UGB_ENV=production` · 微信支付开 · TIM 生产核实 `false` · wire 默认 `legacy_u_<id>` · COS `yougeban-1474147434` / `pic.jsxzygb.com`。

---

## BLOCKED

| ID | 项 |
|---|---|
| B1 | 正式短信通道 |
| B2 | TIM/TRTC 专业版生产核实 |
| B3 | 微信移动应用 + APP 支付资质 |
| B4 | 人脸核身厂商 |
| B5 | 当前开发机没有生产 SSH 密钥（`shanghai_cvm_ugb.pem` / `id_ed25519_1panel`）→ 后端改动无法自部署，只能经 Gitea CD 上线 |

安全余项：`docs/13` R01–R15。

---

## REMOVED（禁恢复）

圈子/Family · 签到/任务中心 · 公会 · 宠物家园 · 靓号/装扮中心入口等（完整名单见历史 ADR/产品决策；勿私自加回）。

---

## DELTA（近 5 条 · 仅代码/功能）

### 1. 2026-12-05 · CI/运营收尾：#62 官网 / #44 压测隔离 / #43 压测凭据 / #41 每夜 staging / #47 演练与镜像 / #57 后台字段
- 官网：新增 `POST /api/ugb/office/contact`（迁移 **114** `ugb_office_contact` + 10 分钟指纹去重 + 10 次/分钟/IP 限流；成功/重复/失败三态反馈）；下载统计改共享轮询（仅页面可见、三入口一次）；联系表单/下载统计注释明确网关与匿名口径；HeroStage 加 WebGL 探测 + 画布错误边界降级
- 压测：`stress-policy.ps1` 统一清单表/资金表模式/清理条件/专用账号；备份只 dump 清单表 + CHECKSUM 基线，恢复只进隔离库、只重放清单表、遇资金表拒绝、按账号清理并按本轮 Redis 前缀（`STRESS_<stamp>`）；写压测要求隔离基址、备份失败即刻中止
- 压测凭据：mint 只读隔离环境短信配置、号码限 `stress-accounts.txt`、token 移出证据目录（`server-handoff/stress/tokens/` 已 gitignore），证据只记 sha256 前 12 位/长度
- Android：5 个 Live 类 + 视频 3 例 + 安全远程用例改读 `-e ugbApiBaseUrl`（拒绝生产域名、校验包基址）；新增每夜 `pipeline-android-nightly.yml`（只组装 staging + 测试 APK，用 am instrument 跑 25 个只读用例）；staging 变体加 `matchingFallbacks=debug`（AGP 9 下库模块无 staging 变体）
- 后台：分类 `visible/name/sort` 与服务端 `enabled/label/sortOrder` 双向对齐；登录 `from` 兼容 basename 有/无两种写法；客服 Ctrl+Enter 发送中早退；弹窗提交失败保持打开并保留输入（`ctx.run` 返回 bool）
- 运维：`prune_disk.sh` 保护 `.last-good-image`/最近 release/最近 3 个标签；新增 `drill-dual-replica.sh`（默认 dry-run，拒绝生产，四场景 A/B/C/D，C 未给命令则 SKIP）+ `docs/ops/dual-replica-drill.md`
- 验证：`verify-server.sh` 通过（真实 MySQL 3307，含新增 `TestMySQLOfficeContactDedupe`）；官网/后台未构建（本机无 node_modules、npm 离线被策略禁用 remote 包）；PowerShell 未执行（无 pwsh，仅内嵌 Python 编译 + `bash -n`）；未部署（B5，待 main CD）

### 2. 2026-11-26 · Prometheus 指标接入 + `/metrics` 公网收紧（ADR 0010）
- `internal/server/metrics.go` 改用 `client_golang` v1.25.0：按接口/方法/状态码的计数、耗时直方图、in-flight、panic、限流结果、MySQL/Redis 连接池、Go 运行时；Prometheus 按默认配置即可抓
- JSON 汇总去掉探活；`authFail`→`unauthorized`、`redisErrors`→`rateLimitRedisErrors`、删 `mysqlWait`
- `deploy/ugb-api.conf` 加 `location = /ugb-api/metrics { deny all; }`；新增 `metrics-fetch` / `metrics-exposure-smoke`，`metrics-check` / `backup-pre-stress` / `run-ladder` 改走 SSH
- 依赖被动升级 `golang-jwt/v5` v5.3.0→v5.3.1（`client_golang` 强制；`internal/auth`、`internal/admin` 测试通过）
- 本机无生产密钥（B5），未自部署：合入 main 后由 Gitea CD 部署；本地 CI 门禁通过、真实 Prometheus 演练 16 项通过、nginx 预演通过；上线判据 `metrics-exposure-smoke.ps1` 退出 0

### 3. 2026-11-13 · 周边商家 U币 闭环 + 随心涂鸦（ADR 0009）
- 迁移 `000109_mall_u_coin_loop`：多地址表、订单快照/幂等、`ugb_mall_merchant_payable`、申请审核字段、`ugb_official` ON
- Go `internal/mall/{order,money,address,shelf,merchant_admin}.go`；后台 `/api/ugb/admin/mall/*`；ugb-admin 6 页
- Android `MallShelfActivity` / `MallOrdersActivity` / `MallAddressActivity`；`feature/message/doodle/`
- 未部署、未真机（业主本次明确不要）

### 4. 2026-11-13 · 资料引导选填 + 礼物飘条一次性
- 引导：签名/声线/交友卡片选填；头像/昵称/城市/性别/生日必填；服务端收尾校验对齐
- 礼物 recent：2h 窗口 + `recordNo` 已读去重，禁止循环重播多房旧事件

### 5. 2026-11-13 · 登录底视频/字标与取消默认手机号
- `login_bg_video.mp4` centerCrop；透明底 `ic_login_logo.png`；去掉 DEBUG 预填手机号

