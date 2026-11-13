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
| 阶段 | 登录 UGB 透明字标 |
| 本次 | 高清透明底 `ic_login_logo.png`；slogan「同频的人，同路的伴」；黑蒙版保留 |
| 未完成 | 双号对打跟杆；Nest java；§BLOCKED |
| 下一步 | 双设备隐身/悄悄看对验 |
| 坑 | 人气 Lv≥10 起显；Sheet 禁透明壳下另垫填色；底栏 scrub 松手前禁切 Fragment |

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

### 1. 2026-11-13 · 登录底视频换男主面容 + 全屏铺满
- 男主按用户参考图重生成；`login_bg_video.mp4` 仍为 **720×1280**；`LoginMainActivity` VideoView centerCrop 铺满
- 证据 `evidence/2026-11-13/login-bg-video-v3/iter-01/`

### 2. 2026-11-13 · 登录页取消默认手机号
- `LoginByPhoneActivity`：去掉 DEBUG 预填 `18952131770`；输入框默认空

### 3. 2026-11-13 · 聊天内容搜索 MD3 重构
- `ChatHistorySearchActivity`：主题搜索栏/结果卡/关键词高亮；跳转定位闪
- 证据 `evidence/2026-11-13/chat-history-search-md3/final/`

### 4. 2026-11-13 · 全站输入光标/拖拽柄跟主题
- `ChatThemeUi.applyEditorChromeToTree` + 生命周期刷树
- 证据 `evidence/2026-11-13/theme-editor-chrome/final/`

### 5. 2026-11-13 · 首页开发者面板改连按 4 次
- 首页 Tab 连按 4 次弹出；间隔 `getDoubleTapTimeout()`
