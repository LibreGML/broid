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
| 本次 | 资料编辑推荐头像 BottomSheet 头像组水平居中 |
| 未完成 | Nest java 镜像未备份；掼蛋压测；商城；RTC；§BLOCKED |
| 下一步 | 掼蛋压测；真机发违规图验聊天气泡 BLOCK tip |
| 坑 | `/opt/200gb-cvm`；SSH `shanghai_cvm_ugb.pem`；PASS 前不下发 CDN |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261106-152711-19100f94`（Go **1.26.10** · `/opt/200gb-cvm/ugb-server` · 软链 `200gb-ssd`） |
| schema | 代码/生产均为 **102** · users=21 |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261106-143203` |
| 正式包 | GitHub `LibreGML/broid` · tag `v1.0.1-20261102-1855` · ~79MB |
| 部署 | `scripts/deploy/deploy-server.ps1` · 主机见灾备（文档禁抄密钥） |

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

### 1. 2026-11-06 · 推荐头像 BottomSheet 头像组水平居中（PASS）
- `item_avatar_preset` 格宽 match_parent + gravity center；网格左右等宽 padding
- 证据 `evidence/2026-11-06/avatar-preset-center/`

### 2. 2026-11-06 · 掼蛋出牌区「不出」重叠 + 牌型角标统一（PASS）
- `guideMyPlayTop` 下移到队友区之下，己方出牌/不出贴手牌上方
- 取消王牌竖叠全宽红条；四座统一蓝底牌型角标贴牌面
- 证据 `evidence/2026-11-06/guandan-play-hint/`

### 3. 2026-11-06 · 私聊/闪照图片审后发送（PASS · ready）
- release `20261106-152711-19100f94`：`chat_image` 上传即 `AUDITING`；outbound 硬门禁
- App：发图/闪照本地气泡 + 审核蒙层/卡片态，PASS 才发送；失败 UgbTip
- 证据 `evidence/2026-11-06/chat-image-audit/`

### 4. 2026-11-06 · 我的页换背景共用审结 tip（PASS）
- `NewMineFragment` 与资料编辑同 `MediaAuditWait`

### 5. 2026-11-06 · 头像/背景审核失败立刻 UgbTip（PASS）
- 证据 `evidence/2026-11-06/avatar-bg-audit-tip/`
