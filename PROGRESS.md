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
| 阶段 | feat/pool-polish 最新已并入本地 main |
| 本次 | 合并 `52d6a50`（去 SurfaceView 背景盖桌）；deploy `20261111-103940-dca343dc` ready；APK→`192.168.0.167:41033` |
| 未完成 | 双号对打跟杆跟帧肉眼验收；Nest java 镜像；§BLOCKED |
| 下一步 | 双设备跟杆/滚动帧对验 |
| 坑 | `::binding.isInitialized` 拆 dex 会 IllegalAccessError 杀进程；Pool 勿用 |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261111-103940-dca343dc`（Go · `/opt/200gb-ssd/ugb-server` · ready） |
| schema | 生产 **103**（`ugb_pool_game` · aim/strike/frame/shot） |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261106-143203` |
| 官网 | `https://minip.jsxzygb.com/` · `ugb-office` static `20261108-143931` |
| 正式包 | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（`1.0-20261108-1438` · ~88MB · 非 GitHub） |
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

安全余项：`docs/13` R01–R15。

---

## REMOVED（禁恢复）

圈子/Family · 签到/任务中心 · 公会 · 宠物家园 · 靓号/装扮中心入口等（完整名单见历史 ADR/产品决策；勿私自加回）。

---

## DELTA（近 5 条 · 仅代码/功能）

### 1. 2026-11-11 · 合并 feat/pool-polish 最新 + 再部署装包
- 合入 `52d6a50` 去 SurfaceView 背景盖桌；release `20261111-103940-dca343dc` · ready 200
- debug APK → `192.168.0.167:41033` 冷启

### 2. 2026-11-11 · lan/main 台球打磨上线 + 真机装包
- 后端 release `20261111-100832-9084fa85` · `/ready` 200
- debug APK → `192.168.0.167:41033` 冷启 Splash

### 3. 2026-11-10 · 台球紧凑浮层 + 进局黑屏修复
- 顶/底栏浮层精简；球桌全屏+chromeInsets；桌布预加载（禁同步解码卡死/黑屏）
- 证据：`evidence/2026-11-10/pool-compact-ui/`

### 4. 2026-11-10 · 台球恢复横屏 + 桌框加载
- `sensorLandscape` + 独立 task；证据 `evidence/2026-11-10/pool-landscape-table/`

### 5. 2026-11-10 · 台球杆尾手感 + 滚动帧 + 退出不重载
- 杆尾瞄准；`/pool/{id}/frame` · release `20261110-111859-8254be2a`
