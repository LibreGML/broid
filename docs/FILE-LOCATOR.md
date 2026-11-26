# 全仓文件精确定位表（AI 用）

> **用途**: 按**关键词 / 文件名 / 域**一秒跳到真实路径；补齐 INDEX §F 的细粒度  
> **权威任务路由仍是**: `docs/00-INDEX.md`（本文件**不是**第二份全局导航，是 §F 精度层）  
> **最后更新**: 2026-11-16  
> **状态**: 最新 · 对照 tip + schema **112** + Gitea Actions  
> **可信度**: 高

---

## 0. 任何 AI 的定位算法（MUST）

```
1. 先打开 docs/00-INDEX.md §B（意图）→ 得到文档/脚本/域
2. 再打开本文 §1 关键词表 或 §2–§8 细表 → 得到精确相对路径
3. 推代码 / CI/CD → INDEX §B4a + 本文 §8
4. 生产机目录/域名 → INDEX §F6 + 本文 §7.4
5. 排障现象 → docs/ops/code-map.md；仍不够 → 本文 Activity/接口表
6. iOS 复刻 → ugb-ios/FILE_INDEX.md（与仓根进度隔离）
7. 禁止 Glob 扫已删目录（AGENTS NEVER）；禁止臆造路径
8. 字段/HTTP 真相 → ugb-android/.../ApiService.kt + ugb-server/internal/<域>
```

**路径约定**: 无特别标注时，路径相对仓根 `Test/`（含 `ugb-android/` 的那一层）。  
**生产机绝对路径**以 ` /opt/200gb-cvm/...` 为准（见 §7.4）。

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
| BottomSheet / 预测返回 / 底黑条 / 手势导航 Sheet | `docs/ops/bottomsheet-predictive-back.md` · `common/ui/UgbSheets.kt` |
| 零干预 | `docs/workflow/ai-full-automation.md` |
| Android 真机闭环 | `docs/workflow/android-autonomous-loop.md` · `scripts/android/` |
| 服务端自部署 | `docs/workflow/server-autodeploy.md` · `deploy-server.ps1` / **`deploy-server.sh`** |
| **Gitea CI/CD / 工作流** | `docs/00-INDEX.md` §B4a · `docs/ops/gitea-actions.md` · 本文 **§8** |
| **密钥扫描** | `scripts/ci/secret-scan.sh` · `.gitea/workflows/ci-security.yml` |
| **workflow 契约校验** | `scripts/ci/validate-workflows.sh` |
| **国内 npm** | `scripts/ci/npm-cn.sh` |
| **Android CI SDK/Gradle** | `scripts/ci/setup-android-sdk.sh` · `setup-gradle-mirrors.sh` |
| **CD SSH / 冒烟** | `scripts/deploy/lib/ssh.sh` · `lib/smoke.sh` |
| 高并发门槛 | `docs/specs/high-concurrency.md` |
| 并发报告 | `docs/ops/concurrency-report-2026-11-02.md` |
| 压测脚本 | `scripts/stress/` |
| HTTP 接口表（Android） | `ugb-android/app/src/main/java/ge/mo/lin/common/network/ApiService.kt` |
| API Base | `.../common/config/ApiConfig.kt`（及 BuildConfig） |
| 迁移版本号 | `ugb-server/migrations/embed.go` → `LatestVersion`（现网 **112**） |
| Ready | `https://minip.jsxzygb.com/ugb-api/ready` · `scripts/diagnose/ready-check.ps1` |
| **Metrics / Prometheus** | `docs/ops/prometheus-metrics.md` · `ugb-server/internal/server/metrics.go` · `scripts/diagnose/metrics-fetch.ps1`（公网 403，经 SSH 取数） |
| **私聊 / IM** | `docs/specs/chat-im.md` · `feature/mine/ChatActivity.kt` · `common/realtime/` |
| **私聊 Markdown / 剧透 / 代码块 / 表格** | `docs/specs/chat-im.md` §3 · `feature/mine/ChatLimitedMarkdown.kt` · `ChatMarkdownTableView.kt` · `ChatSpoilerSpan.kt` |
| **私聊任务清单** | `feature/mine/ChatTaskList.kt` · `ChatTaskListView.kt` |
| **私聊引用 / 闪照 / 链接预览** | `ChatQuoteFormat.kt` · `ChatActivity`（FLASH_IMAGE）· `ChatLinkPreview.kt` |
| **在线 / presence** | `docs/specs/presence-online.md` · `common/presence/` · `internal/presence` |
| **产品官网源码** | `ugb-office/` · 文案/下载链 `ugb-office/src/data/site.ts` |
| **官网部署** | `deploy-office.ps1` / **`deploy-office.sh`** → `https://minip.jsxzygb.com/` |
| **APK 下载（非 GitHub）** | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk` · CD=`deploy-android-apk.sh` |
| **生产机 App 目录总表** | `docs/00-INDEX.md` §F6 · 本文 §7.4 |
| 站点反代灾备 | `server-handoff/site-minip/proxy/` |
| 管理端部署 | `deploy-admin.ps1` / **`deploy-admin.sh`** |
| Runner 主机 | `192.168.1.111` · `/www/docker/gitea-runner/` · `/etc/ugb-ci/prod_deploy_key` |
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
| 布局 XML | `ugb-android/app/src/main/res/layout/`（约 **169**） |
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
├── .gitea/workflows/   ← Gitea Actions（五条 pipeline · INDEX §B4a）
├── docs/               ← 契约与导航（含本文 FILE-LOCATOR）
├── memory/ · reference/ · scripts/ · evidence/
├── ugb-android/        ← Android 客户端 ge.mo.lin
├── ugb-server/         ← Go API
├── ugb-admin/          ← Web 管理后台
├── ugb-office/         ← 产品官网（域名根）
├── ugb-ios/            ← iOS 复刻（只写此树）
├── server-handoff/ · tools/
└── .agents/（skills · cursor · claude · codex）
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
| common.* | `.../common/{auth,base,config,data,location,media,model,navigation,network,prefs,presence,realtime,security,storage,ui,util,widget}/` |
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

`abuse` · `admin` · `auth` · `cards` · `chat` · `config` · `cos` · `cs` · `drawguess` · `fate` · `fight` · `geo` · `gift` · `gomoku` · `guandan` · `home` · `im` · `level` · `littlego` · `mall` · `matchmaking` · `mine` · `mines` · `minigame` · `notice` · `office` · `party` · `pay` · `pool` · `post` · `presence` · `relation` · `risk` · `schema_guard` · `securejson` · `securityops` · `sensitive` · `server` · `social` · `sticker` · `store` · `trend` · `upload` · `user` · `vip` · `wallet` · `zodiac`

域 → 包对照（常用）：

| 业务 | 包 |
|---|---|
| 登录鉴权 | `internal/auth` |
| 用户资料 | `internal/user` |
| 在线状态 | `internal/presence` |
| 语聊/派对 | `internal/party` |
| IM | `internal/im` · `internal/chat` |
| 广场 | `internal/trend` · `internal/post` |
| 钱包支付 | `internal/wallet` · `internal/pay` |
| 商城 | `internal/mall` |
| 管理端 API | `internal/admin` |
| 官网相关 API | `internal/office` |
| 客服 | `internal/cs` |
| 对象存储 | `internal/cos` · `internal/upload` |

---

## 5. Admin（`ugb-admin/`）

| 要找 | 路径 |
|---|---|
| 说明 | `ugb-admin/README.md` |
| 源码根 | `ugb-admin/src/` |
| 顶层 | `api` `app` `components` `hooks` `pages` `shell` `stores` `styles` `theme` |
| 页面 | `src/pages/`（`LoginPage.tsx` `DashboardPage.tsx` `forms.tsx` `resources.tsx` + `cs/` `finance/` `system/` `users/`） |
| 规格 | `docs/specs/web-admin-console.md` |
| 部署 | `deploy-admin.ps1` · `deploy-admin.sh` |
| CI | `scripts/build/verify-admin.sh` · `.gitea/workflows/pipeline-admin.yml` |

---

## 5b. ugb-office（产品官网）

| 文件/目录 | 职责 |
|---|---|
| `ugb-office/README.md` | 入口说明 |
| `ugb-office/src/main.tsx` · `App.tsx` | 启动 / 路由（单页） |
| **`ugb-office/src/data/site.ts`** | 品牌文案 · **`brand.downloadUrl`** |
| `ugb-office/src/components/` | Hero / DeviceShowcase / ContactFooter / Orb… |
| `ugb-office/src/pages/` | 首页组装 |
| `ugb-office/src/styles/` | 全局样式 |
| `scripts/deploy/deploy-office.ps1` / `.sh` | 构建并发布到域名根（exclude admin/download） |
| `scripts/build/verify-office.sh` | CI 门禁 |
| `.gitea/workflows/pipeline-office.yml` | CI→CD |
| `server-handoff/site-minip/proxy/ugb.conf` | 根路径 SPA |
| `server-handoff/site-minip/proxy/ugb-apk-download.conf` | `/download/` APK |
| 现网 | `https://minip.jsxzygb.com/` |
| APK | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk` · CD=`deploy-android-apk.sh` |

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
| `docs/workflow/*` | 零干预·闭环·自部署·**gitea-cicd** |
| `docs/ops/*` | 排障·code-map·容灾·凭证·并发报告·**gitea-actions** |
| `docs/specs/*` | 功能规格（含 `presence-online.md`） |
| `docs/adr/*` | ADR 0001–0009 |
| `docs/05` `07` `08` `12` `13` `13a` `14` | 领域长文 |
| `docs/reference-index.md` | → `reference/` |
| **docs 全文件清单** | `docs/00-INDEX.md` §C2–§C6 |

### 7.2 scripts/

| 目录 | 用途 |
|---|---|
| `scripts/bootstrap/` | `prepare-env.ps1` |
| `scripts/build/` | **`verify-{server,admin,office,android}.sh`**（CI 权威） |
| `scripts/ci/` | secret-scan · validate-workflows · install-* · npm-cn · android SDK/gradle · `_remote_*` |
| `scripts/android/` | 闭环（build-install · verify-loop · capture · ui-dump · env-check · diag） |
| `scripts/deploy/` | **deploy-{server,admin,office}.{ps1,sh}** · **deploy-android-apk.sh** · `lib/` |
| `scripts/diagnose/` | diagnose · ready · metrics-check · metrics-fetch |
| `scripts/stress/` | 长连接 / 写满载 |
| `scripts/ops/` | `reconcile-wallet.ps1` · `credit-paid-u.ps1` |
| `scripts/security/` | 安全冒烟 · metrics-exposure-smoke |
| `scripts/device/` | 旧真机辅助 |
| **脚本全表** | `docs/00-INDEX.md` §D3 |
| 台账 | `scripts/README.md` |

### 7.3 证据 / 灾备（仓内）

| 要找 | 路径 |
|---|---|
| 真机证据 | `evidence/<yyyy-MM-dd>/<需求>/` |
| 并发证据 | `evidence/2026-11-02/concurrency/` |
| 压测 stamp | `server-handoff/stress/<stamp>/` |
| 换机清单 | `server-handoff/MANIFEST.txt` · `FILELIST.txt` |
| 运行时灾备 | `server-handoff/ugb-server-runtime/` |
| 站点 conf 灾备 | `server-handoff/site-minip/` |
| 容灾步骤 | `docs/ops/disaster-recovery.md` |
| 腾讯云经典双机方案 | `docs/ops/tencent-cloud-deploy-plan.md` |
| iOS 证据 | `ugb-ios/evidence/`（执行时创建） |

### 7.4 生产机绝对路径（App 相关）

主机：`124.220.198.219` · 域名：`minip.jsxzygb.com`  
盘根：`/opt/200gb-cvm`（`/opt/200gb-ssd`、`/opt/1panel` 为软链）。完整表：`docs/00-INDEX.md` §F6。

| 关键词 | 绝对路径 |
|---|---|
| API 运行根 | `/opt/200gb-ssd/ugb-server/`（`.env` · `certs/wechat/` · `releases/` · compose） |
| 当前 release 文件 | `/opt/200gb-ssd/ugb-server/.current-release` |
| schema 文件 | `/opt/200gb-ssd/ugb-server/.schema-version`（现网 **112**） |
| 本机媒体 | `/opt/200gb-ssd/docker-volumes/ugb_ugb-media/_data/` |
| MySQL data | `/opt/200gb-cvm/1panel/apps/mysql/mysql/data/`（库 `yougeban`） |
| Redis data | `/opt/200gb-cvm/1panel/apps/redis/redis/data/`（App DB `1`） |
| 官网发布仓 | `/opt/200gb-ssd/ugb-office/` |
| 管理端发布仓 | `/opt/200gb-ssd/ugb-admin/` |
| 站点对外根 | `/opt/200gb-cvm/1panel/www/sites/minip.jsxzygb.com/index/` |
| APK 目录 | `.../index/download/` |
| proxy conf | `.../minip.jsxzygb.com/proxy/{ugb,ugb-api,ugb-admin,ugb-apk-download}.conf` |
| SSL | `.../minip.jsxzygb.com/ssl/` |
| vhost | `/opt/200gb-cvm/1panel/www/conf.d/minip.jsxzygb.com.conf` |
| OpenResty 容器 `/www` | = 宿主机 `/opt/200gb-cvm/1panel/www` |

公网路由：`/` 官网 · `/ugb-admin/` 管理端 · `/download/` APK · `/ugb-api/` → `127.0.0.1:8080`（`ugb-server` lb → `ugb-api`/`ugb-api-2`）。

---

## 8. Gitea Actions / CI·CD 文件全表

| 路径 | 职责 |
|---|---|
| `.gitea/workflows/ci-security.yml` | 密钥扫描 + workflow 契约 + 大二进制 |
| `.gitea/workflows/pipeline-server.yml` | 后端 CI→CD |
| `.gitea/workflows/pipeline-admin.yml` | 管理端 CI→CD |
| `.gitea/workflows/pipeline-office.yml` | 官网 CI→CD |
| `.gitea/workflows/pipeline-android.yml` | Android CI→APK CD |
| `docs/ops/gitea-actions.md` | Runner / Secrets / 镜像 / 运维 |
| `docs/workflow/gitea-cicd.md` | CI/CD 章程 |
| `scripts/ci/secret-scan.sh` | 密钥执法 |
| `scripts/ci/validate-workflows.sh` | 静态契约 |
| `scripts/ci/checkout.sh` | Runner checkout |
| `scripts/ci/install-go.sh` | Go 1.26.10（CN mirror） |
| `scripts/ci/install-node22.sh` | Node 22 tarball |
| `scripts/ci/npm-cn.sh` | npmmirror + npm ci 重试 |
| `scripts/ci/ensure-packages.sh` | apt 包装 |
| `scripts/ci/setup-android-sdk.sh` | JDK17 + cmdline-tools |
| `scripts/ci/setup-gradle-mirrors.sh` | wrapper 镜像 · daemon JDK17 |
| `scripts/build/verify-*.sh` | 各域 CI 门禁 |
| `scripts/deploy/deploy-*.sh` | 各域 CD |
| `scripts/deploy/lib/ssh.sh` | 生产 SSH（可叠加 EXIT hook） |
| `scripts/deploy/lib/smoke.sh` | ready / HTTP / APK 冒烟 |
| `ugb-android/gradle/gradle-daemon-jvm.properties` | CI 固定 toolchain 17 |
| `scripts/ci/_remote_*.{sh,py}` | **仅** Gitea 机运维（装 Runner/派发/看日志）；开发勿当日常入口 |

**推 main 后行为**：见 `docs/00-INDEX.md` §B4a（paths → 哪条 pipeline → 是否自动部署）。

---

## 9. Agent 工具薄包装

| 要找 | 路径 |
|---|---|
| Android 闭环技能 | `.agents/skills/android-verify/SKILL.md` |
| 自部署技能 | `.agents/skills/server-deploy/SKILL.md` |
| ugb-dev | `.agents/skills/ugb-dev/SKILL.md` |
| **生产运维总入口** | `.agents/skills/ugb-ops/SKILL.md` |
| 运维 skills 索引 | `.agents/OPS_SKILLS_INDEX.md`（SRE/Nginx/MySQL/Redis/Go…） |
| 工具目录总览 | `.agents/README.md` |
| Cursor 核心规则 | `.agents/cursor/rules/000-core.mdc` |
| Claude 命令 | `.agents/claude/commands/` |
| Codex 配置 | `.agents/codex/config.toml` |
| 仓根 MCP 占位 | `.mcp.json`（业务 MCP 以 `ugb-ios/.cursor/mcp.json` 为准） |

---

## 10. 维护

1. 增删模块/Activity/internal 包 → **同步本文 §3/§4** 与 `00-INDEX` §F。  
2. 纯文档优化**不**写仓根 `PROGRESS.md`。  
3. iOS 独有文件只登 `ugb-ios/FILE_INDEX.md` + 本文 §6 + INDEX 一行指针。  
4. 官网 / 部署脚本 / 生产机路径变更 → 同步本文 §1 · §5b · §7.4 与 `00-INDEX` §F3b/§F6。  
5. **新增/改名 workflow 或 CI 脚本** → 同步本文 **§8** + INDEX §B4a + `scripts/README.md`。  
6. **schema LatestVersion** → 同步本文关键词 · §7.4 · INDEX §B3/§F2/§F6 · `project-map.md`。
