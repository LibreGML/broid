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

> 2026-12-06 批次说明：PR #33 / #64 / #65 / #66 / #67 / #68 共用下面这一段（六个分支字节一致），任意顺序合并都不会在本文件冲突；「待合并」以 Gitea 上 PR 状态为准。

### 1. 2026-12-05 · CI/运营收尾：#62 官网 / #44 压测隔离 / #43 压测凭据 / #41 每夜 staging / #47 演练与镜像 / #57 后台字段（PR #68，待合并；依赖 #33 #66）
- 官网：新增 `POST /api/ugb/office/contact`（迁移 **116** `ugb_office_contact`（114/115 已由 #66 占用） + 10 分钟指纹去重 + 10 次/分钟/IP 限流；成功/重复/失败三态反馈）；下载统计改共享轮询（仅页面可见、三入口一次）；联系表单/下载统计注释明确网关与匿名口径；HeroStage 加 WebGL 探测 + 画布错误边界降级
- 压测：`stress-policy.ps1` 统一清单表/资金表模式/清理条件/专用账号；备份只 dump 清单表 + CHECKSUM 基线，恢复只进隔离库、只重放清单表、遇资金表拒绝、按账号清理并按本轮 Redis 前缀（`STRESS_<stamp>`）；写压测要求隔离基址、备份失败即刻中止
- 压测凭据：mint 只读隔离环境短信配置、号码限 `stress-accounts.txt`、token 移出证据目录（`server-handoff/stress/tokens/` 已 gitignore），证据只记 sha256 前 12 位/长度
- Android：5 个 Live 类 + 视频 3 例 + 安全远程用例改读 `-e ugbApiBaseUrl`（拒绝生产域名、校验包基址）；新增每夜 `pipeline-android-nightly.yml`（只组装 staging + 测试 APK，用 am instrument 跑 25 个只读用例）；staging 变体加 `matchingFallbacks=debug`（AGP 9 下库模块无 staging 变体）
- 后台：分类 `visible/name/sort` 与服务端 `enabled/label/sortOrder` 双向对齐；登录 `from` 兼容 basename 有/无两种写法；客服 Ctrl+Enter 发送中早退；弹窗提交失败保持打开并保留输入（`ctx.run` 返回 bool）
- 运维：`prune_disk.sh` 保护 `.last-good-image`/最近 release/最近 3 个标签；新增 `drill-dual-replica.sh`（默认 dry-run，拒绝生产，四场景 A/B/C/D，C 未给命令则 SKIP）+ `docs/ops/dual-replica-drill.md`
- 验证：`verify-server.sh` 通过（真实 MySQL 3307，含新增 `TestMySQLOfficeContactDedupe`）；官网/后台未构建（本机无 node_modules、npm 离线被策略禁用 remote 包）；PowerShell 未执行（无 pwsh，仅内嵌 Python 编译 + `bash -n`）；未部署（B5，待 main CD）

### 2. 2026-12-05 · 支付日键/事务化 + 后台审计收口（PR #66，已部署）
- release `20261205-174529-15812fff`：滚动部署到生产，`/ugb-api/ready` 200（mysql/redis connected），冒烟 12/12 200
- `wallet.Spend/spendLegacy` 全链路事务化（持锁/扣减/日计数/池划转/流水同提交）；`fate` 改用 `wallet.DayKey` 与 `WELFARE_DAILY_LIMITED`
- `cs` 上游 TLS 默认校验；限流 `ExpireNX` 只在窗口首计数；评论取最新 50 条
- `admin` 审计 IP 走可信代理链、CSV 公式转义；`imcleanup` 归属校验；compose 加 `mem_limit`/`GOMEMLIMIT` 与 tmpfs 256m
- `pay` 已关单收到成功回调改 `ReconcileRequiredError`（回 SUCCESS 停止重发、留对账痕迹）

### 3. 2026-12-05 · 自动回复改走有界执行器（#38）（PR #65，待合并）
- 新增 `internal/async`：4 worker + 512 队列 + 单任务 5s 超时 + worker 内 panic 恢复；队满丢弃并计数，`Close` 宽限超时返回
- `im/callback.go`、`im/outbound_http.go`：两处裸 `go h.autoReply.MaybeAutoReply` 改为 `async.SubmitAutoReply`，任务继承可取消根 context
- `server/metrics.go`：注册 `ugb_async_*`（队列深度/在途/提交/丢弃/panic/耗时）
- 验证：`verify-server.sh` 通过（迁移一致性 113）；`internal/async` 4 条单测通过；压测与生产部署待 CD（B5 无本机 SSH）

### 4. 2026-12-05 · 扫雷网络失败不崩溃 + Android 媒体上传管线（PR #64 / #67，待合并）
- 扫雷（PR #64，#45）：揭格/联动揭格/插旗请求包进 `runCatchingCancellable`，网络失败回到提示而不是逃出页面协程；`finally` 复位 `poller.acting`，取消后棋盘不再锁死
- `common/util/CancellationSafe.runCatchingCancellable`：取消继续抛出，其余失败交给调用方；#64 与 #67 的这份文件字节一致；`CancellationSafeTest`（JVM 3 条）+ `CancellationSafeDeviceTest`（真机 2/2）
- 真机（23113RKC6C · Android 16）：断网 8s 后棋盘与「认输」可用、点击格子不崩溃、恢复网络正常；单台设备进不了 PLAYING 局面，揭格失败路径由单测覆盖
- 媒体管线（PR #67，#34 #35 #36 #42 #53 #54 #56）：`MediaUploader` 统一上传（IO 线程、大小预检、HEIC→JPEG）；内置表情缓存、客服图片/收藏表情先等审核；30 处 `launch` 内 `runCatching` 改可取消版本；私聊视频元数据/封面改为尽力而为（读不到或封面上传失败照样发视频）
- 服务端（PR #67）：`sticker.Add` 只收本站已审核媒体；`cs` 图片/语音走 `upload.Reference`；HEIC 返回 `MEDIA_HEIC_UNSUPPORTED`；Discover 头像只取 `NORMAL`
- 未做：#67 真机回归（HEIC 上传、客服违禁图、内置表情、语聊房建房）；生产部署待合入 main 后 CD

### 5. 2026-12-04 · 动态评论图片审核提示 + 视频封面卡死修复（PR #33，待合并 · 工单 #30 #31 #32）
- Go `trend/comment_media.go`：评论附件审核中、驳回、无效分别返回 `MEDIA_AUDIT_PENDING` / `MEDIA_AUDIT_BLOCKED` / `MEDIA_INVALID`，不再回落成「200 字」；发布动态的媒体错误改为 `MEDIA_INVALID`（原来报「2000 字」）；`upload.Reference` 在审核行已有结论时以它为准，与 `/media/:id/audit` 一致
- Android：评论图等审核通过后才能发送；新增 `common/media/VideoPoster`（多数据源、多取帧策略、系统缩略图兜底、12 秒超时）；视频封面改为可选，删除 `#poster` 假 key 和 `retryPoster`；Activity 重建后继续轮询审核；长按可清除被驳回的媒体；私聊视频抽帧失败或审核超时不再中断发送
- 验证：`go test ./...` 全部通过；MySQL 集成测试新增审核用例（旧代码上能复现「200 字」报错）；`compileDebugKotlin` 通过；trend 单测 28/28 通过
- 未做：真机截图（本机没有 adb 设备）；生产部署（本机没有生产密钥，合入 main 后由 CD 部署）
