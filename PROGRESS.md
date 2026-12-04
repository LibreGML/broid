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
| 阶段 | 周边商家 U币 闭环 + 私聊随心涂鸦（分支 `feat/mall-loop-doodle`，未部署）；Prometheus 指标接入（PR 待合并，合入 main 后由 Gitea CD 部署） |
| 本次 | UGB 商城/商家原生货架、U币 下单（商家仅充值池 + 应付台账）、地址簿、我的订单、申请状态；后台审核/店铺/商品/订单退款/结算；私聊「你画我猜」→「随心涂鸦」；已 rebase 最新 main（引导选填 + 礼物飘条一次性）；**Prometheus 指标**：`/metrics` 改用 `client_golang`（接口/方法/状态码 + 耗时直方图 + panic + 限流结果 + 连接池 + Go 运行时），nginx 收紧公网 `/metrics`，相关脚本改走 SSH |
| 未完成 | 业主未要求：部署 schema 109 + 真机验收截图；应付口径（fenPerU/佣金）待业主拍板；双号对打跟杆；Nest java；§BLOCKED；Prometheus 指标与 nginx 收紧待 PR 合并后部署 |
| 下一步 | 合并本 PR → 业主确认口径后部署 109 → 后台通过一个入驻申请 → 真机走完下单/退款/结算；按 `fix/metrics-public-access` → `feat/prometheus-metrics-endpoint` → `docs/prometheus-metrics-handoff` 的顺序合并 → Gitea CD 自动部署 → `metrics-exposure-smoke.ps1` 退出 0 |
| 坑 | 人气 Lv≥10 起显；Sheet 禁透明壳下另垫填色；底栏 scrub 松手前禁切 Fragment；`client_golang` 强制把 `golang-jwt/v5` 升到 v5.3.1；当前开发机没有生产 SSH 密钥 |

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

### 1. 2026-12-04 · 动态评论图片审核提示 + 视频封面卡死修复（分支 `fix/trend-media-audit-poster`，PR 待合并 · 工单 #30 #31 #32）
- Go `trend/comment_media.go`：评论附件审核中、驳回、无效分别返回 `MEDIA_AUDIT_PENDING` / `MEDIA_AUDIT_BLOCKED` / `MEDIA_INVALID`，不再回落成「200 字」；发布动态的媒体错误改为 `MEDIA_INVALID`（原来报「2000 字」）；`upload.Reference` 在审核行已有结论时以它为准，与 `/media/:id/audit` 一致
- Android：评论图等审核通过后才能发送；新增 `common/media/VideoPoster`（多数据源、多取帧策略、系统缩略图兜底、12 秒超时）；视频封面改为可选，删除 `#poster` 假 key 和 `retryPoster`；Activity 重建后继续轮询审核；长按可清除被驳回的媒体；私聊视频抽帧失败或审核超时不再中断发送
- 验证：`go test ./...` 全部通过；MySQL 集成测试新增审核用例（旧代码上能复现「200 字」报错）；`compileDebugKotlin` 通过；trend 单测 28/28 通过
- 未做：真机截图（本机没有 adb 设备）；生产部署（本机没有生产密钥，合入 main 后由 CD 部署）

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
