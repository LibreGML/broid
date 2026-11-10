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
| 阶段 | 私聊一起玩换台球 + 1v1 联机（代码在 `feature/pool-game`，待部署） |
| 本次 | 入口迁私聊；migration **103** `ugb_pool_game` + `/api/ugb/pool/*`；客户端 `OnlinePoolGameRepository`（未 deploy / 未真机） |
| 未完成 | 生产 deploy schema 103；真机双人对局验收；Nest java 镜像；掼蛋压测；§BLOCKED |
| 下一步 | 合并 PR 后 deploy-server + ready；真机私聊邀台球联机 |
| 坑 | `/opt/200gb-cvm`；SSH `shanghai_cvm_ugb.pem`；PASS 前不下发 CDN |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261108-142029-5b0a728c`（Go **1.26.10** · `/opt/200gb-cvm/ugb-server` · 软链 `200gb-ssd` · ready） |
| schema | 代码 **103**（台球表）；生产仍 **102**（本会话未部署） |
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

### 1. 2026-11-10 · 台球迁入私聊一起玩 + 双人联机（CODE · 未部署）
- 我的页临时入口移除；一起玩标枪槽位改为台球（`ugb_pool:`）；旧 `ugb_fight:` 仍可进 Fight
- 服务端 migration **103** `ugb_pool_game` + invite/accept/get/shot/resign/rematch（客户端本地结算后上传 `stateJson`）
- `OnlinePoolGameRepository` + `PoolGameActivity` 联机接线；`go build ./...` / `:app:compileDebugKotlin` 通过

### 2. 2026-11-08 · 官网域名上线 + 服务器托管 APK（PASS · ready）
- 后端 release `20261108-142029-5b0a728c` · schema 102 · `/ugb-api/ready` ok
- `ugb-office` 发布站点根；下载改 `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（非 GitHub）
- 正式包 `assembleRelease` → `GemorinIM-android-1.0-20261108-1438.apk`（~88MB）

### 3. 2026-11-08 · ugb-office 单页官网（PASS · `:4183`）
- 新仓 `ugb-office`：墨金暗色 + R3F 背景 + 粒子球；无导航，仅首页
- 真机 PNG 轮播 + 四条功能详解 + FAQ/联系；粒子性能优化保留

### 4. 2026-11-06 · 推荐头像 BottomSheet 头像组水平居中（PASS）
- `item_avatar_preset` 格宽 match_parent + gravity center；网格左右等宽 padding
- 证据 `evidence/2026-11-06/avatar-preset-center/`

### 5. 2026-11-06 · 掼蛋出牌区「不出」重叠 + 牌型角标统一（PASS）
- `guideMyPlayTop` 下移到队友区之下；四座统一蓝底牌型角标
- 证据 `evidence/2026-11-06/guandan-play-hint/`
