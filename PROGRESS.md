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
| 本次 | 掼蛋提示/理牌/托管 + 滑选/校验/牌型理牌/震动/服务端推进/长轮询（代码 DONE，未部署、未出包） |
| 未完成 | 掼蛋单排/组队/房号完整对局压测；SOLO 队列压测；标枪可选队列；商城货架；RTC 验收；§BLOCKED |
| 下一步 | SOLO 压测；练习局观察口诀出牌 |
| 坑 | 旧「掼蛋」=`internal/cards` 1v1 不可加座；短信仍 `dev`；`Widget.Ugb.Guandan*` 需显式 parent 才能 AAPT |

---

## SNAPSHOT

| 键 | 值 |
|---|---|
| 客户端 | `ugb-android` / `ge.mo.lin` → `https://minip.jsxzygb.com/ugb-api` |
| 后端 release | `20261104-140535-1368923e` |
| schema | 代码/生产均为 **96** |
| 拓扑 | `ugb-api` + `ugb-api-2` + lb `ugb-server` |
| 池 / FD | MySQL 16/12 · Redis 64 · nofile 65535 · lb keepalive 2048 |
| 管理端 | `/ugb-admin/` static `20261102-145049` |
| 正式包 | GitHub `LibreGML/broid` · tag `v1.0.1-20261102-1855` · ~79MB |
| 部署 | `scripts/deploy/deploy-server.ps1` · 主机见灾备（文档禁抄密钥） |

---

## 能力速查

| 面 | 状态 |
|---|---|
| 五 Tab | 交友/广场/消息/我的 **DONE**；首页语聊推荐 **PARTIAL**（RTC 待验） |
| 登录 | 密码 DONE；短信 **PARTIAL**（`UGB_SMS_PROVIDER=dev`） |
| IM / 语聊 / 广场 / 关系 / 玩法 / 钱包VIP | 主体 **DONE**；CallKit PARTIAL |
| 商城 / APP 支付 | 占位 DONE；货架与支付资质 **PARTIAL / BLOCKED** |
| Feature 包 | `login friend trend main message mine voiceroom game mall gift web`（family 已下线） |

运行时（无密钥）：`UGB_ENV=production` · 微信支付开 · TIM 生产核实 `false` · wire 默认 `legacy_u_<id>`。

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

### 1. 2026-11-04 · 掼蛋提示/理牌/托管（代码 DONE · 待部署+真机验收）
- 客户端：操作区居中「不出/提示/出牌」；本地提示 `GuandanHint`（与 combo.go 2 万例对拍一致）；发牌动画后按点数分组压紧一屏放下
- 服务端：`POST guandan/{id}/hosting` 一键托管；连续 2 次超时自动托管；`seats[].hosted/bot` → 头像 bot 角标；Go 单测 PASS
- 第二批：手牌横滑多选；选牌实时校验（牌型名/非法置灰）；理牌点数/牌型切换；倒计时本地刷新+≤5s 震动；服务端 `Service.Run` 定时推进超时/托管；`GET ?wait=` 长轮询（15s）

### 2. 2026-11-04 · 练习机器人八大口诀（PASS）
- 对子先行 / 逢五出二·逢六出三 / 七八出夯 / 九单十对；有鬼打单、没鬼打夯
- 枪打头一顺、炸五不炸四、打七不打八；轻易不主顺；生产 `20261104-140535-1368923e` ready 200

### 3. 2026-11-04 · hi8 规约对齐 + 机器人口诀（PASS）
- 双下同点进贡：头游下家给头游；机器人不压对家、不单甩逢人配、报单不出单
- 生产 `20261104-135908-2befba85` ready 200

### 4. 2026-11-04 · 机器人补齐顺子/三连对/钢板（PASS）
- `EnumeratePlays` 按淮安规约生成 5 连顺、3 连对、2 连三；先手评分优先结构牌
- 生产 `20261104-134741-ae730443` ready 200

### 5. 2026-11-04 · 手牌再放大 + 机器人三带二（PASS）
- 横屏手牌 48×68；先出优先三带二/对子/三张，枚举不再被单张挤掉
- 生产 `20261104-134058-5a5ad4ee` ready 200；`guandan-hand-bot/final/`
