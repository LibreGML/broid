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
| 阶段 | 会员中心：原版光晕 + 无分界线 |
| 本次 | 原版光晕保留；修横滑裁切硬边，品类/特权间隙无可见分界 |
| 未完成 | 双号对打跟杆；Nest java；§BLOCKED；他人主页预览真机补证 |
| 下一步 | 双设备跟杆/滚动帧对验 |
| 坑 | 闪照媒体 owner 可读至 DESTROYED；burn 仅接收方 |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261112-124948-3c0a80f3`（Go · `/opt/200gb-ssd/ugb-server` · ready） |
| schema | 生产 **107**（WAITING 10m 对齐 InviteTTL + dual 加固） |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261106-143203` |
| 官网 | `https://minip.jsxzygb.com/` · `ugb-office` static `20261108-143931` |
| 正式包 | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk`（`1.0-20261111-1123` · ~88MB · SHA256 `43909E0E…EE88BE1` · 非 GitHub） |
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

### 1. 2026-11-12 · 会员中心原版光晕 + 无分界线
- 保留远程 `.plan.on`；横滑底垫叠进特权区，去掉裁切硬边；页底单色 `--bg`
- 证据：`evidence/2026-11-12/vip-panel-unify/final/`

### 2. 2026-11-12 · 闪照发送方可预览不销毁
- 自己查看不 burn；对方查看后 DESTROYED，双方不可再看
- 证据：`evidence/2026-11-12/flash-sender-preview/iter-01/`

### 3. 2026-11-12 · 自贴隐藏 Hi/关注
- 自己的动态右上角整组 Hi/关注不展示
- 证据：`evidence/2026-11-12/trend-hide-self-actions/iter-01/`

### 4. 2026-11-12 · 动态列表卡关注/Hi/评论/分享
- 关注↔已关注；评论聚焦；系统分享；release `20261112-124948-3c0a80f3`
- 证据 `evidence/2026-11-12/trend-card-actions/final/`

### 5. 2026-11-12 · 他人主页头像/背景预览+保存
- 点头像/背景 → `ImageViewerActivity`；顶栏保存
- 证据：`evidence/2026-11-12/profile-avatar-bg-preview/iter-01/`（此前 adb 空，待补证）
