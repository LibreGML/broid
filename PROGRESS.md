# PROGRESS — 当前 App 状态账本

> **ROLE**: 跨会话唯一**产品/代码**状态源（`AGENTS.md` §9）  
> **READ_WHEN**: 每会话必读 **交接区** + §1 §8 §9  
> **FACT_CHECK**: 2026-10-23  
> **规则**: 交接区/DELTA **只记代码与功能**；**禁止**写入纯文档/规范/索引改动（见 `docs/conventions/progress-ledger.md`）  
> **DELTA**: 最多保留最近 5 条功能/代码条目

---

## 交接区

| 字段 | 内容 |
|---|---|
| 当前阶段 | **N 系列收官维护**（M0–M9 基线完成） |
| 本次会话 | 高并发收口：FD/LB/池抬升并部署 `20261102-173521-be0b0656`；vegeta/k6 1k/5k/10k 长连接 PASS；写满载+restore L3 PASS |
| 未完成 | §8 BLOCKED；商城真实货架未上线 |
| 下一步 | 商城/RTC；正式短信/支付资质；可选公网多源 1k 对照 |
| 已知问题 | 首页 RTC PARTIAL；商城 Hub API PARTIAL；管理端 IMS 凭据未注入；§8 全表 |

---

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| 交接区 | 五字段摘要（仅产品/代码） |
| §1 | SNAPSHOT |
| §2–§3 | 客户端能力 |
| §4–§5 | 工程与后端 |
| §6 | 运行时开关 |
| §7 | REMOVED |
| §8 | BLOCKED |
| §9 | NEXT |
| §10 | DELTA（近 5 条 · 仅代码/功能） |

---

## 1. SNAPSHOT（2026-10-23）

| 键 | 值 |
|---|---|
| 产品阶段 | N 系列收官维护（M0–M9 基线完成） |
| 客户端 | `ugb-android` / `ge.mo.lin` / API `https://minip.jsxzygb.com/ugb-api` |
| 后端 | 生产 `20261102-173521-be0b0656`；`LatestVersion=95`；双实例 `ugb-api`+`ugb-api-2`+lb；池 MySQL16/12 Redis64；nofile 65535；lb keepalive2048；兼容 floor：schema≥76、auth≥2、asset≥1、client≥1、chat≥1；管理端 `/ugb-admin/` static `20261102-145049` |
| 部署 | `root@124.220.198.219`；公网 `/ugb-api/` |
| 灾备 | `server-handoff/` + `ugb-server/.env` + `certs/wechat` |
| 安全 | 独立范围已收口；剩余 R01–R15 见 `docs/13-security-hardening.md` |
| 启动 | 字标走 RenderThread/`AnimatedVectorDrawable`；详见 `docs/14-ui-motion.md` |

---

## 2. 客户端：五 Tab

| Tab | Fragment | 状态 |
|---|---|---|
| 交友 | `FriendFragment` | DONE |
| 广场 | `TrendFragment` | DONE |
| 首页 | `VoiceRoomRecommendFragment` | PARTIAL（真实 RTC 待验） |
| 消息 | `MessageFragment` | DONE |
| 我的 | `NewMineFragment` | DONE |

壳：`SplashActivity` → `MainActivity`；未登录 `LoginMainActivity`。

---

## 3. 客户端：页面 / 玩法 / 商城

| 域 | 状态摘要 |
|---|---|
| 登录 | 短信 PARTIAL（dev 固定码）；密码登录/注册 DONE；资料引导 DONE |
| 语音房 | 建房/麦位/礼物/搜索 DONE（主体） |
| 私聊/IM | `ChatActivity` DONE（主题/引用/贴表情/沙粒删除）；CallKit PARTIAL；圈子群聊已下线 |
| 广场/关系 | 动态/同城 DONE（发帖市级标签+同城筛）；圈子已下线；关注粉丝访客黑名单 DONE；随缘匹配 DONE |
| 玩法 | 五子棋/小围棋/掼蛋/标枪对决（拖拽弹道）/双人扫雷/你画我猜 DONE |
| 商城 | UGB商城占位页 DONE；真实货架/Hub API PARTIAL（权威 `docs/12`） |
| 支付 | 微信开关开；APP 支付资质 BLOCKED |
| 钱包/VIP | DONE（双池+四钻赠币；会员真钱 Sheet、充值页内支付；8 项权益硬门禁）；人脸 BLOCKED；实名 PARTIAL |

---

## 4. 客户端：工程坐标

`ugb-android/app` + vendored `tuicallkit` / `tuilivekit` / `atomic_x`。  
Feature：`login friend trend main message mine voiceroom game mall gift web`（family 已下线）。  
网络 `common/network`；TIM `common/realtime`；UI `UgbDialog`/`UgbTip`。  
验证：`scripts/build/verify-android.ps1`；可见改动另走 `scripts/android/*` 闭环。

---

## 5. 后端：模块与迁移

| 项 | 值 |
|---|---|
| 入口 | `ugb-server/cmd/server` |
| 业务 | `internal/{auth,user,party,chat,im,trend,gift,wallet,vip,mall,pay,minigame,...}`（family 已删） |
| LatestVersion | **95** |
| 健康检查 | `GET /ready` |
| 部署 | `ugb-server/deploy/deploy.ps1` |
| 验证 | `scripts/build/verify-server.ps1` |

mall/pay = PARTIAL；其余主体 DONE。新表仅 `ugb_*`。

---

## 6. 运行时与开关（无密钥）

| 键 | 事实 |
|---|---|
| `UGB_ENV` | production（以服务器 `.env` 为准） |
| `UGB_SMS_PROVIDER` | `dev` |
| `TENCENT_IM_PRODUCTION_VERIFIED` | `false` |
| `UGB_WECHAT_PAY_ENABLED` | `true` |
| 私聊 feature | 开（圈子/群聊已下线） |
| TIM wire | 默认 `legacy_u_<userId>` |

完整键名见 `ugb-server/.env`（值勿抄文档）。

---

## 7. REMOVED（禁止恢复）

宠物家园 / 贡献榜 / 贵族财富入口 / 装扮中心（改商城） / 铭牌 / 高光时刻 / 树洞黄皮 / 靓号商城 / 聊天「正在房间」顶栏 / 人气主播倒计时 / 消息运营横滑卡 / 青少年模式入口 / 公会 / 亲密关系备注入口 / 星座女友 / 消消乐 / 抖音支付 / 账号小号与添加账号 / 圈子（Family） / 签到 / 任务中心；文档 `info/`、`docs/02|03|04|06|11`。

---

## 8. BLOCKED

| ID | 项 |
|---|---|
| B1 | 正式短信通道 |
| B2 | TIM/TRTC 专业版与生产核实 |
| B3 | 微信移动应用 + APP 支付资质 |
| B4 | 人脸核身厂商 |

其余条件性安全项：`docs/13` §剩余限制 R01–R15。

---

## 9. NEXT

按交接区「下一步」。条件性验收与双机/RTC 见 `docs/13` R 表；商城按 `docs/12`。

---

## 10. DELTA LOG（仅近 5 条 · 仅代码/功能）

### 2026-11-02 · vegeta/k6 万级长连接+写满载（PASS）
- 容器 nofile65535；nginx worker_connections16384；lb keepalive2048；MySQL16/12 Redis64；vegeta/k6 1k/5k/10k 持有 100%；写满载 29VU checks100% p95≈19ms + restore；server `20261102-173521-be0b0656`

### 2026-11-02 · Android 体积与性能优化（PASS）
- ABI 仅 armeabi-v7a/arm64-v8a；移除未用 libpag+重复 login 视频；大图/H5 WebP；冷启延后 AboutPlanet/SensitiveWords；Coil size+RGB565+磁盘96MB；Tab 预热按邻接排序；真机五 Tab/语聊/R8 冒烟 PASS；debug≈107MB、releaseValidation≈79MB

### 2026-11-02 · 高并发真机收口+池抬升（PASS）
- 真机 40931 五 Tab+语聊 PASS；会话缓存 90s；MySQL12/8 Redis32；lb keepalive64；OkHttp Dispatcher/Pool；ladder burst200 err=0%；server `20261102-155944-7eee13c6`

### 2026-11-02 · 高并发热点与双实例（PASS）
- 鉴权 Redis 缓存；LikedBatch；migration 95；Redis IP 限流；双副本+lb；`/metrics`；server `20261102-154151-e04967c9`

### 2026-11-02 · 调账面板短屏适配（PASS）
- sheet≤560px/86dvh、Modal 居中限高；头脚固定 body 可滚；admin `20261102-145049`

