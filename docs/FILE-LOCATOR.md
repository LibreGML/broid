# 全仓文件精确定位表（AI 用）

> **用途**: 按**关键词 / 文件名 / 域**一秒跳到真实路径；补齐 INDEX §F 的细粒度  
> **权威任务路由仍是**: `docs/00-INDEX.md`（本文件**不是**第二份全局导航，是 §F 精度层）  
> **最后更新**: 2026-11-02  
> **状态**: 最新 · 对照现仓实测  
> **可信度**: 高

---

## 0. 任何 AI 的定位算法（MUST）

```
1. 先打开 docs/00-INDEX.md §B（意图）→ 得到文档/脚本/域
2. 再打开本文 §1 关键词表 或 §2–§7 细表 → 得到精确相对路径
3. 排障现象 → docs/ops/code-map.md；仍不够 → 本文 Activity/接口表
4. iOS 复刻 → ugb-ios/FILE_INDEX.md（与仓根进度隔离）
5. 禁止 Glob 扫已删目录（AGENTS NEVER）；禁止臆造路径
6. 字段/HTTP 真相 → ugb-android/.../ApiService.kt + ugb-server/internal/<域>
```

**路径约定**: 下文路径均相对仓根 `Test/`（即含 `ugb-android/` 的那一层）。

---

## 1. 关键词 → 路径（高频）

| 关键词 | 精确打开 |
|---|---|
| 全局规则 / NEVER / 闭环 | `AGENTS.md` |
| 任务导航 | `docs/00-INDEX.md` |
| **任意文件精定位** | **本文** `docs/FILE-LOCATOR.md` |
| 产品进度（禁文档） | `PROGRESS.md` |
| 目录宪法 | `docs/conventions/vibe-layout.md` |
| 工程坐标摘要 | `docs/conventions/project-map.md` |
| 质量杠 / 圆角 / 返回 / 顶栏 | `docs/conventions/ai-quality-bar.md` |
| 零干预 | `docs/workflow/ai-full-automation.md` |
| Android 真机闭环 | `docs/workflow/android-autonomous-loop.md` · `scripts/android/` |
| 服务端自部署 | `docs/workflow/server-autodeploy.md` · `scripts/deploy/deploy-server.ps1` |
| 高并发门槛 | `docs/specs/high-concurrency.md` |
| 并发报告 | `docs/ops/concurrency-report-2026-11-02.md` |
| 压测脚本 | `scripts/stress/` |
| HTTP 接口表（Android） | `ugb-android/app/src/main/java/ge/mo/lin/common/network/ApiService.kt` |
| API Base | `.../common/config/ApiConfig.kt`（及 BuildConfig） |
| 迁移版本号 | `ugb-server/migrations/embed.go` → `LatestVersion`（现网 **95**） |
| Ready | `https://minip.jsxzygb.com/ugb-api/ready` · `scripts/diagnose/ready-check.ps1` |
| **iOS 复刻规范** | `ugb-ios/REPLICA_SPEC.md` |
| iOS 进度（隔离） | `ugb-ios/PROGRESS.md`（**禁止**写仓根 PROGRESS） |
| iOS API 附录 | `ugb-ios/APPENDIX_API.md` |
| iOS MCP/Xcode | `ugb-ios/MCP_XCODE.md` · `ugb-ios/.cursor/mcp.json` |
| iOS skills | `ugb-ios/SKILLS_INDEX.md` · `ugb-ios/.agents/skills/` |
| 微信回调 Activity | `ugb-android/.../wxapi/WXPayEntryActivity.kt` |
| 五 Tab 底栏 | `.../common/ui` / Main · 搜 `UgbBottomTabBar` |
| TLS Pin | `ugb-android/app/security/tls-pins.properties` |
| 正式签名 | `ugb-android/keystore.properties` · `ugb-android/app/ugb-release.jks` |
| H5 | `ugb-android/app/src/main/assets/h5/` |
| 布局 XML | `ugb-android/app/src/main/res/layout/`（**186**） |
| 字符串/色 | `res/values/strings.xml` · `colors.xml` |
| 玩法总表 | `docs/specs/games.md` |
| **掼蛋 2v2 / 匹配交接** | `docs/specs/guandan-2v2.md` · `docs/adr/0007-guandan-2v2-matchmaking.md` |
| 标枪对决 | `ugb-android/.../feature/game/fight/` · `ugb-server/internal/fight/` |
| 掼蛋 2v2（大厅 / 四座桌） | `feature/game/guandan/` · `ugb-server/internal/guandan/`（`engine/` 规则） |
| 匹配（单排 / 组队 / 私人房） | `ugb-server/internal/matchmaking/` · migration `000096` |
| 旧掼蛋（冻结，仅重定向） | `feature/game/cards/CardsActivity.kt` · `ugb-server/internal/cards/` |

---

## 2. 仓根树（现仓）

```
Test/
├── AGENTS.md · CLAUDE.md · PROGRESS.md · README.md
├── docs/          ← 契约与导航（含本文 FILE-LOCATOR）
├── memory/ · reference/ · scripts/ · evidence/
├── ugb-android/   ← Android 客户端 ge.mo.lin
├── ugb-server/    ← Go API
├── ugb-admin/     ← Web 管理后台
├── ugb-ios/       ← iOS 复刻（只写此树；规范/进度/MCP/skills）
├── server-handoff/ · tools/
└── .agents/ · .cursor/ · .claude/ · .codex/
```

**勿恢复**: `cucu_*` · `yougeban` · `TUIKit_Android` · `info` · `wepay`

---

## 3. Android 源码根

**Java/Kotlin 根**:  
`ugb-android/app/src/main/java/ge/mo/lin/`

**资源根**:  
`ugb-android/app/src/main/res/`  
**Assets**:  
`ugb-android/app/src/main/assets/`  
**Manifest**:  
`ugb-android/app/src/main/AndroidManifest.xml`

### 3.1 Feature / Common 目录

| 域 | 路径 |
|---|---|
| login | `.../feature/login/` |
| friend | `.../feature/friend/` |
| trend | `.../feature/trend/` |
| main | `.../feature/main/` |
| message | `.../feature/message/` |
| mine | `.../feature/mine/` |
| voiceroom | `.../feature/voiceroom/` |
| game | `.../feature/game/`（含 `guandan` `cards` `drawguess` `fight` `littlego` `mines` …） |
| 掼蛋 2v2 | `feature/game/guandan/` · `ugb-server/internal/guandan/` |
| 掼蛋（旧 1v1，冻结） | `feature/game/cards/`（仅重定向）· `ugb-server/internal/cards/` |
| 标枪 | `feature/game/fight/` · `ugb-server/internal/fight/` |
| 匹配/新掼蛋 | `ugb-server/internal/matchmaking/` · `internal/guandan/` |
| mall | `.../feature/mall/` |
| gift | `.../feature/gift/` |
| web | `.../feature/web/` |
| common.* | `.../common/{auth,base,config,data,location,media,model,navigation,network,prefs,realtime,security,storage,ui,util,widget}/` |
| 壳 | `SplashActivity.kt` · `MainActivity.kt`（在 `ge/mo/lin/` 根包） |
| 微信 | `.../wxapi/WXPayEntryActivity.kt` |

### 3.2 Activity 全表（62 · 相对 `ge/mo/lin/`）

| 相对路径 |
|---|
| `SplashActivity.kt` |
| `MainActivity.kt` |
| `wxapi/WXPayEntryActivity.kt` |
| `common/base/BaseActivity.kt` |
| `feature/login/LoginMainActivity.kt` |
| `feature/login/LoginByPhoneActivity.kt` |
| `feature/login/LoginResourceProbeActivity.kt` |
| `feature/mine/ChatActivity.kt` |
| `feature/mine/ChatSettingActivity.kt` |
| `feature/mine/ChatPrefsActivity.kt` |
| `feature/mine/ChatHistorySearchActivity.kt` |
| `feature/mine/FlashImageActivity.kt` |
| `feature/mine/WalletActivity.kt` |
| `feature/mine/RechargeActivity.kt` |
| `feature/mine/DiamondRecordActivity.kt` |
| `feature/mine/SettingsActivity.kt` |
| `feature/mine/AboutActivity.kt` |
| `feature/mine/AccountManagerActivity.kt` |
| `feature/mine/AccountSecurityActivity.kt` |
| `feature/mine/BlacklistActivity.kt` |
| `feature/mine/CancelAccountActivity.kt` |
| `feature/mine/CardCodeActivity.kt` |
| `feature/mine/ChangePasswordActivity.kt` |
| `feature/mine/CustomerServiceActivity.kt` |
| `feature/mine/EditUserInfoActivity.kt` |
| `feature/mine/FaceVerifyActivity.kt` |
| `feature/mine/FansAttentionActivity.kt` |
| `feature/mine/LoginDevicesActivity.kt` |
| `feature/mine/NameVerifyActivity.kt` |
| `feature/mine/PrivacySettingsActivity.kt` |
| `feature/mine/ProfileOnboardingActivity.kt` |
| `feature/mine/UserProfileActivity.kt` |
| `feature/mine/VisitorsActivity.kt` |
| `feature/message/NoticeActivity.kt` |
| `feature/message/NoticeDetailActivity.kt` |
| `feature/message/FateMatchActivity.kt` |
| `feature/message/MatchRecordActivity.kt` |
| `feature/trend/TrendDetailActivity.kt` |
| `feature/trend/TrendPostActivity.kt` |
| `feature/trend/TrendVideoPlayerActivity.kt` |
| `feature/trend/TopicActivity.kt` |
| `feature/trend/TopicDetailActivity.kt` |
| `feature/trend/ImageViewerActivity.kt` |
| `feature/trend/SelectTextTemplateActivity.kt` |
| `feature/trend/SelectVideoAndPhotoActivity.kt` |
| `feature/trend/WriteTextActivity.kt` |
| `feature/voiceroom/VoiceRoomSessionActivity.kt` |
| `feature/voiceroom/VoiceRoomSetActivity.kt` |
| `feature/voiceroom/VoiceRoomSettingsActivity.kt` |
| `feature/voiceroom/RoomSearchActivity.kt` |
| `feature/mall/MallHubActivity.kt` |
| `feature/mall/UgbMallActivity.kt` |
| `feature/mall/ShopShellActivity.kt` |
| `feature/mall/MallApplyActivity.kt` |
| `feature/web/WebViewActivity.kt` |
| `feature/game/GomokuActivity.kt` |
| `feature/game/cards/CardsActivity.kt`（重定向大厅） |
| `feature/game/guandan/GuandanLobbyActivity.kt` |
| `feature/game/guandan/GuandanTableActivity.kt` |
| `feature/game/drawguess/DrawGuessActivity.kt` |
| `feature/game/fight/FightActivity.kt` |
| `feature/game/littlego/LittleGoActivity.kt` |
| `feature/game/littlego/LittleGoTutorialActivity.kt` |
| `feature/game/mines/MinesActivity.kt` |

前缀补全：`ugb-android/app/src/main/java/ge/mo/lin/` + 上表。

### 3.3 主 Tab Fragment（入口）

| Tab | 典型文件 |
|---|---|
| 交友 | `feature/friend/FriendFragment.kt` · `res/layout/fragment_friend_tab.xml` |
| 广场 | `feature/trend/`（Trend Fragment/Adapter） |
| 首页 | `feature/main/` · 语聊推荐 Fragment |
| 消息 | `feature/message/MessageFragment.kt`（或同包会话列表） |
| 我的 | `feature/mine/NewMineFragment.kt` · `res/layout/fragment_mine.xml` |

### 3.4 网络 / 存储 / 实时

| 要找 | 路径 |
|---|---|
| 全部 Retrofit 路径 | `common/network/ApiService.kt` |
| OkHttp/鉴权刷新 | `common/network/`（`TokenAuthenticator` 等） |
| Session/MMKV | `common/storage/` · `common/prefs/` |
| TIM / 通话 | `common/realtime/` |
| 安全 | `common/security/` |

---

## 4. Server（`ugb-server/`）

| 要找 | 路径 |
|---|---|
| 入口 | `cmd/server` · `cmd/migrate` |
| 路由组装 | `internal/server/` |
| 配置/池 | `internal/config/config.go` |
| MySQL/Redis | `internal/store/mysql` · `internal/store/redis` · `internal/store/mysql/ugb` |
| 迁移 | `migrations/` · `migrations/embed.go` |
| 部署 | `deploy/`（`deploy.ps1` `docker-compose.yml` `lb.conf` `nginx-main.conf` …） |
| 环境模板 | `.env.example` |

### 4.1 `internal/` 包全表（现仓）

`abuse` · `admin` · `auth` · `cards` · `chat` · `config` · `cs` · `drawguess` · `fate` · `fight` · `geo` · `gift` · `gomoku` · `guandan` · `home` · `im` · `level` · `littlego` · `mall` · `matchmaking` · `mine` · `mines` · `minigame` · `notice` · `party` · `pay` · `post` · `relation` · `risk` · `schema_guard` · `securejson` · `securityops` · `sensitive` · `server` · `social` · `sticker` · `store` · `trend` · `upload` · `user` · `vip` · `wallet` · `zodiac`

域 → 包对照（常用）：

| 业务 | 包 |
|---|---|
| 登录鉴权 | `internal/auth` |
| 用户资料 | `internal/user` |
| 语聊/派对 | `internal/party` |
| IM | `internal/im` · `internal/chat` |
| 广场 | `internal/trend` · `internal/post` |
| 钱包支付 | `internal/wallet` · `internal/pay` |
| 商城 | `internal/mall` |
| 管理端 API | `internal/admin` |
| 客服 | `internal/cs` |

---

## 5. Admin（`ugb-admin/`）

| 要找 | 路径 |
|---|---|
| 说明 | `ugb-admin/README.md` |
| 源码根 | `ugb-admin/src/` |
| 顶层 | `api` `app` `components` `hooks` `pages` `shell` `stores` `styles` `theme` |
| 页面 | `src/pages/`（`LoginPage.tsx` `DashboardPage.tsx` `forms.tsx` `resources.tsx` + `cs/` `finance/` `system/` `users/`） |
| 规格 | `docs/specs/web-admin-console.md` |
| 部署 | `scripts/deploy/deploy-admin.ps1` |

---

## 6. ugb-ios（复刻工程 · 只写此树）

| 文件/目录 | 职责 |
|---|---|
| `ugb-ios/README.md` | 入口 |
| `ugb-ios/REPLICA_SPEC.md` | **复刻规范正文** |
| `ugb-ios/AUTOMATION.md` | 全自动边界 / 命令行 / BLOCKED |
| `ugb-ios/MCP_XCODE.md` | MobileBuildMCP / Xcode 操控 |
| `ugb-ios/FILE_INDEX.md` | **iOS 目录内精定位** |
| `ugb-ios/APPENDIX_API.md` | 187 API 路径 |
| `ugb-ios/RESOURCE_MAP.md` | 资源复制勾选 |
| `ugb-ios/SKILLS_INDEX.md` | skills 分类 |
| `ugb-ios/PROGRESS.md` | **仅 iOS** 进度 |
| `ugb-ios/scripts/` | env-check / build-install / capture / verify-loop |
| `ugb-ios/.cursor/mcp.json` | Cursor MCP |
| `ugb-ios/.mcp.json` | MCP 备份 |
| `ugb-ios/.mobilebuildmcp/config.yaml` | MCP workflow |
| `ugb-ios/.agents/skills/` | 已装 skills（50+） |

**MUST NOT**: 改 `ugb-android/` / 后端 / 仓根 `PROGRESS.md` 来记 iOS。

---

## 7. docs / scripts / 证据

### 7.1 docs 关键文件

| 路径 | 职责 |
|---|---|
| `docs/00-INDEX.md` | 唯一任务导航 |
| `docs/FILE-LOCATOR.md` | **本文** |
| `docs/product-overview.md` | 产品 |
| `docs/conventions/*` | 质量/目录/进度写法 |
| `docs/workflow/*` | 零干预·闭环·自部署 |
| `docs/ops/*` | 排障·code-map·容灾·凭证·并发报告 |
| `docs/specs/*` | 12 个功能规格 |
| `docs/adr/*` | ADR 0001–0006 |
| `docs/05` `07` `08` `12` `13` `13a` `14` | 领域长文 |
| `docs/reference-index.md` | → `reference/` |

### 7.2 scripts/

| 目录 | 用途 |
|---|---|
| `scripts/bootstrap/` | 环境 |
| `scripts/build/` | verify-android / verify-server / build-all |
| `scripts/android/` | 闭环（build-install · verify-loop · capture · ui-dump · env-check · diag） |
| `scripts/deploy/` | deploy-server · deploy-admin |
| `scripts/diagnose/` | diagnose · ready · metrics |
| `scripts/stress/` | 长连接 / 写满载 |
| `scripts/ops/` | 对账等 |
| `scripts/security/` | 安全冒烟 |
| `scripts/device/` | 旧真机辅助 |
| `scripts/admin/` | 管理端辅助 |
| 台账 | `scripts/README.md` |

### 7.3 证据 / 灾备

| 要找 | 路径 |
|---|---|
| 真机证据 | `evidence/<yyyy-MM-dd>/<需求>/` |
| 并发证据 | `evidence/2026-11-02/concurrency/` |
| 压测 stamp | `server-handoff/stress/<stamp>/` |
| 换机 | `server-handoff/MANIFEST.txt` · `docs/ops/disaster-recovery.md` |
| iOS 证据 | `ugb-ios/evidence/`（执行时创建） |

---

## 8. Agent 工具薄包装

| 要找 | 路径 |
|---|---|
| Android 闭环技能 | `.agents/skills/android-verify/SKILL.md` |
| 自部署技能 | `.agents/skills/server-deploy/SKILL.md` |
| ugb-dev | `.agents/skills/ugb-dev/SKILL.md` |
| **生产运维总入口** | `.agents/skills/ugb-ops/SKILL.md` |
| 运维 skills 索引 | `.agents/OPS_SKILLS_INDEX.md`（SRE/Nginx/MySQL/Redis/Go…） |
| Cursor 核心规则 | `.cursor/rules/000-core.mdc` |
| 仓根 MCP 占位 | `.mcp.json`（业务 MCP 以 `ugb-ios/.cursor/mcp.json` 为准） |

---

## 9. 维护

1. 增删模块/Activity/internal 包 → **同步本文 §3/§4** 与 `00-INDEX` §F。  
2. 纯文档优化**不**写仓根 `PROGRESS.md`。  
3. iOS 独有文件只登 `ugb-ios/FILE_INDEX.md` + 本文 §6 + INDEX 一行指针。
