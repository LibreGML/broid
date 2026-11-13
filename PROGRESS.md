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
| 阶段 | 主壳悬浮底栏 |
| 本次 | 「我的」滑到底底栏下方发黑：mine 滚动根+tabContent 铺白；真机 192.168.0.167:41235 PASS |
| 未完成 | 双号对打跟杆；Nest java；§BLOCKED；粉丝≥10 人气徽章真机补图 |
| 下一步 | 双设备隐身/悄悄看对验 |
| 坑 | 人气 Lv≥10 起显；查库失败时对外显示离线/不记访客/不写已读 |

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

### 1. 2026-11-13 · 我的页底栏下发黑
- mine 滚动根与 tabContent 铺白，滑到底不再透黑；真机 `192.168.0.167:41235`
- 证据 `evidence/2026-11-13/mine-tabbar-black/final/`

### 2. 2026-11-12 · 底栏选中横向宽胶囊
- 选中高亮改为 Telegram 式横向 stadium（左右加宽、宽>高），完整包住图标+文案
- 证据 `evidence/2026-11-12/floating-tabbar/iter-04`

### 3. 2026-11-12 · 悬浮大圆角底栏
- 主壳底栏改为悬浮胶囊（半高圆角裁切亚克力）；左右 18dp、底边导航安全区+10dp；选中淡粉紫胶囊
- 证据 `evidence/2026-11-12/floating-tabbar/iter-01`

### 4. 2026-11-12 · 会员审计收口
- 粉丝列表加载前默认不可进；匿名/隐身/悄悄看查库失败不泄；聊天背景需有效会员；admin 隐私走 SetPrivacy；presence 本人不过滤隐身
- release `20261112-150603-ca1e6311` · ready

### 5. 2026-11-12 · 会员体系全面加固
- 隐私部分 upsert；闪照 fail-closed；TIM 仅明确非 quietly 才 markC2C；隐私开关 Mutex
- release `20261112-145958-6d468ece`；证据 `evidence/2026-11-12/vip-harden/final/`
