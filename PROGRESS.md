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
| 阶段 | 私聊对局：邀请 tip 文案 + 新邀即时失效旧卡 |
| 本次 | 发起 tip 按玩法名（台球不再显示五子棋）；同玩法新邀请立刻把旧卡标「已失效」；WAITING leave 保留 10m；release `20261112-103121-42e42e70` |
| 未完成 | 双号对打跟杆跟帧肉眼验收；Nest java 镜像；§BLOCKED |
| 下一步 | 双设备跟杆/滚动帧对验 |
| 坑 | Invite 无对锁会与 Accept 竞态；IdleTTL 以代码 30m 为准（非旧文档 45m） |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261112-103121-42e42e70`（Go · `/opt/200gb-ssd/ugb-server` · ready） |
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

### 1. 2026-11-12 · 台球邀请 tip + 新邀旧卡即时失效
- tip：`正在发起%玩法%…`（不再误用五子棋文案）
- 同玩法新 invite 成功后立刻 `markOthersOfTypeExpired` 刷新旧卡
- 证据：`evidence/2026-11-12/pool-invite-tip/iter-01/`

### 2. 2026-11-12 · WAITING leave 保留邀请
- WAITING leave 不立刻 EXPIRED；InviteTTL 10m；release `20261112-103121-42e42e70`

### 3. 2026-11-12 · 对局体系全面加固（过期/竞态）
- schema **107**；pair 锁 / Resign / Rematch；客户端门闩；证据 `dual-game-hardening/final/`

### 4. 2026-11-12 · 失效对局预检禁闪 + 失效卡样式
- 聊天 GET 预检；证据 `dual-invite-expired/final/`

### 5. 2026-11-12 · 旧对局不可进 + 标枪下线
- schema **106**；fight `GAME_REMOVED`
