# ugb-ios 复刻规范与实施文档

> **读者**: 下一个接手执行的 AI（唯一读者）  
> **目标**: 将 `ugb-android` **100%** 复刻为 `ugb-ios`，功能/界面/交互/真实接口一致  
> **写成日**: 2026-11-02  
> **权威源码**: 仓内 `ugb-android/`（只读）；本规范与进度仅存在于 `ugb-ios/`  
> **配套**: `APPENDIX_API.md` · `PROGRESS.md` · `AUTOMATION.md`（**能否全自动、命令行/真机边界**）· `scripts/` · `.agents/skills/`

---

## 仓库事实摘要（动笔前实测）

| 项 | 事实 |
|---|---|
| 产品 | Gemorin IM；包名 `ge.mo.lin`；API `https://minip.jsxzygb.com/ugb-api` |
| 技术栈（Android） | Kotlin · minSdk 24 · target/compile 37 · Retrofit/OkHttp · MMKV · Coil · TIM/TUICallKit · VoiceRoom TRTC UIKit |
| Activity | **61**（Manifest；2 exported：`SplashActivity` LAUNCHER、`WXPayEntryActivity`） |
| 主 Tab Fragment | **5**：交友 / 广场 / 首页 / 消息 / 我的（顺序强制） |
| HTTP 接口 | **187**（GET71 / POST97 / PUT2 / DELETE13 / PATCH4）→ `ApiService.kt` / `APPENDIX_API.md` |
| layout XML | **185** |
| drawable 文件 | **718**（含各密度） |
| Feature 包 | `login friend trend main message mine voiceroom game mall gift web` |
| 本地存储 | **MMKV**（会话/偏好）+ **SharedPreferences**（部分 UI）；无 Room/DataStore |
| 鉴权 | `Authorization: Bearer <access>` + 401 刷新（`TokenAuthenticator`） |
| H5 assets | `app/src/main/assets/h5/*.html` 等 18+ 文件 |
| TLS | `app/security/tls-pins.properties` + OkHttp pin + NSC |
| 正式签名 | `ugb-android/keystore.properties` + `app/ugb-release.jks`（iOS 用 Keychain/配置复制，不改 Android） |

---

## 0. 执行 AI 开工自检（全部勾选前禁止写业务代码）

- [ ] 当前工作区含 `ugb-android/` 与空/半成品 `ugb-ios/`
- [ ] 已通读本规范 §1–§硬约束、§页面清单、§接口、§流水线、§DoD
- [ ] 已加载 `ugb-ios/.agents/skills/` 下 SwiftUI/Xcode skills（见 §Skills）
- [ ] 执行环境为 **macOS + Xcode + 真机 iPhone**（Windows 仅可读规范，**不得**宣称 iOS 完成）
- [ ] 已读 **`AUTOMATION.md`**，并完成其中 §2 仓外前置勾选（缺则标 BLOCKED，禁止假装全自动）
- [ ] 确认 **MUST NOT**：不改 `ugb-android/`、后端、仓根既有文件；不写仓根 `PROGRESS.md`
- [ ] 已打开 `ugb-ios/PROGRESS.md` 作为唯一进度面

**验证方式**: 在 `ugb-ios/PROGRESS.md` 交接区勾选「开工自检 PASS」并记下设备 UDID；前置表见 `AUTOMATION.md` §2。

---

## 1. 硬约束（MUST / MUST NOT）

| ID | 强度 | 条文 | 验证方式 |
|---|---|---|---|
| H1 | **MUST** | 仓库根**仅新增** `ugb-ios/`；其它既有路径禁止创建/修改/删除 | `git status`：变更路径全部以 `ugb-ios/` 为前缀 |
| H2 | **MUST** | **100% 复刻** Android：功能、布局、控件、配色、文案、动效、空/错/加载态、交互与状态一致；禁止「差不多/简化/重设计/后续再补」 | 每页对照 Android 真机截图像素级自检清单全部 PASS |
| H3 | **MUST** | 静态资源、密钥、`.env`/配置**允许且要求直接复制**；建立「安卓来源→iOS 落点」映射；禁止重写/改名/重生成/擅自脱敏 | §资源映射表逐行勾选 + 文件哈希或字节比对抽检 |
| H4 | **MUST** | **实时真机**调试；模拟真实用户路径；验收线「用户体验好、零 bug」 | 每模块/每页 `evidence/` 含录屏或截图序列 + 操作脚本日志；无真机证据 = 未完成 |
| H5 | **MUST NOT** | 禁止修改后端、`ugb-android`、仓根既有文件；iOS 进度**仅** `ugb-ios/PROGRESS.md`；禁止向仓根进度追加 iOS | `git diff --name-only` 无 ugb-ios 外改动；仓根 PROGRESS 无 iOS 字样 |
| H6 | **MUST** | 全部功能、全部接口**真实调用**；禁止 mock/桩/硬编码假数据冒充通过 | Charles/Proxyman 或服务端 access log + 客户端网络日志证明 187 路径中本页相关项均有实呼 |
| H7 | **MUST** | 流水线：**模块完成→真机验→整页联调→下一页**；状态机强制；未过当前态不得跳级 | `PROGRESS.md` 页进度板状态合法迁移；证据目录存在 |
| H8 | **MUST** | **每一阶段**（模块已验 / 整页已验 / 里程碑）验证通过后 **git commit + push** 远程 | 远程可见对应 commit；tag 可选 |
| H9 | **MUST** | 开工前已装 skills；过程中缺 API/框架知识则 `npx skills find/add` 装到 **`ugb-ios/.agents/skills/`** | skills 目录存在且 README/本规范 §Skills 已登记 |
| H10 | **MUST** | Bundle ID / 显示名 / 主色文案与 Android 产品一致（Gemorin IM / 游个伴业务语义以 App 内中文文案为准） | 对照 `strings.xml` 与界面 |

---

## 2. 技术栈与工程结构（选型）

### 2.1 选型（**现代化默认 · MUST**；界面/行为仍 100% 对齐 Android）

> **产品决策（2026-11-02）**: ugb-ios **MUST** 用当代 Apple 原生栈实现，禁止过时 UIKit-Storyboard 主路径、禁止 RxSwift/MVC 大杂烩当默认架构。  
> **不变硬约束**: 现代化 ≠ 重设计 UI；像素/交互/接口仍按 H2/H6 复刻 Android。  
> **版本策略（MUST）**: **本规范不锁死** Swift / iOS 部署目标 / Xcode / 第三方 SDK 的具体版本号。执行 AI 在开工时自行选取**当时最新且稳定**的版本（App Store 正式通道 / 官方 GA，不用 beta 当默认），写入 `ugb-ios/PROGRESS.md`「工具链快照」后开干；中途仅因兼容性故障才允许降一档稳定版，并登记差异。

| 层 | 选择（能力锁定，版本不锁） | 理由 / 选型指引 |
|---|---|---|
| 语言 | **Swift（最新稳定）**，开启当前工具链推荐的并发安全选项 | 对标 Kotlin；版本号开工时自填 |
| UI | **SwiftUI 优先**；仅 TIM/TRTC/微信/相机等 SDK 强制处用 `UIViewControllerRepresentable` | skills：`swiftui-pro` / `uikit-interop` |
| 状态 | **Observation 现代路径**（如 `@Observable` + `@Environment`）；禁止新建 Combine `ObservableObject`/`@Published` 主路径 | 跟当前 Apple 默认；若 API 更名则以当时文档为准 |
| 并发 | **`async/await` + `Task` / `actor`**；禁止新建回调地狱 / 裸 DispatchQueue 业务流 | 对标 Kotlin coroutines |
| 导航 | **`NavigationStack` + 类型化 path**；Tab 自定义底栏复刻 `UgbBottomTabBar` | 不用已弃用的 `NavigationView` 主路径 |
| 部署目标 | **能支撑上述现代 API 的最低合理 iOS**；在「覆盖常用真机」与「用上现代 API」间由 AI 自决 | 不写死大版本；快照进 PROGRESS |
| Xcode | **当时最新稳定 Xcode**（Mac App Store / 正式 release） | 不用 beta 作默认交付工具链 |
| 网络 | **URLSession + async/await** 自研 thin client（Auth / 401 Refresh / TLS Pin）；禁假数据层 | 对标 Retrofit/OkHttp；不默认 Alamofire |
| 序列化 | **`Codable` + `JSONDecoder`**（字段对齐 Android） | 对标 kotlinx.serialization |
| 本地存储 | **MMKV iOS**（会话/偏好）+ **Keychain**（token） | 对齐 `SessionStore`；禁明文 UserDefaults 存 refreshToken |
| 图 | **Nuke 或 Kingfisher**（取当时维护活跃、API 稳定的一方） | 对标 Coil |
| IM / 通话 | **腾讯云 IM iOS + TUICallKit iOS**（官方最新稳定） | 对标 `TimChatClient` / `TimCallClient` |
| 语聊 | **TUILiveKit / TRTC VoiceRoom iOS**（官方最新稳定） | 对标 `VoiceRoomSessionCoordinator` |
| 支付 / 分享 | **微信 OpenSDK iOS**（官方最新稳定） | 对标 `WXPayEntryActivity` |
| 依赖 | **SPM 优先**；仅腾讯等 SDK 强制时允许 CocoaPods（仅限 `ugb-ios/`） | 依赖版本：最新稳定 + 可编译；PIN 到已验证 commit/tag |
| 工程 | **XcodeGen 或 Tuist 或手工工程**（择一，skill：`xcode-project-setup`） | 目录清晰即可 |
| 测试辅助 | XCTest / UI 自动化可选；**不得替代** H4 真机验收 | 真机门禁不可降级 |

**MUST NOT（技术选型禁区）**: Storyboard/XIB 作主 UI；Objective-C 新业务代码；UIKit 手写整 App 代替 SwiftUI；mock 冒充接口；把本规范未写的版本号当成硬性失败条件。

**验证方式**: `PROGRESS.md`「工具链快照」含 Swift / 部署目标 / Xcode / 关键 SDK 实际版本；工程可编译；业务状态用 Observation 现代路径（SDK 桥接除外）；入口为 SwiftUI `App`。

### 2.2 目标目录树（全部在 `ugb-ios/`）

```
ugb-ios/
├── README.md
├── REPLICA_SPEC.md          ← 本文件
├── APPENDIX_API.md
├── PROGRESS.md              ← 唯一进度
├── evidence/                ← 真机证据（本目录）
├── .agents/skills/          ← 已装 skills
├── Config/
│   ├── Api.xcconfig         ← 从 Android BuildConfig/ApiConfig 复制常量
│   ├── tls-pins.properties  ← 复制自 ugb-android/app/security/
│   └── Secrets/             ← 复制密钥材料（gitignore 规则自建于 ugb-ios）
├── App/
│   ├── GemorinApp.swift
│   ├── AppDelegate.swift    ← 推送/微信回调
│   └── Info.plist
├── Sources/
│   ├── Common/{Network,Storage,Config,UI,Realtime,Security}/
│   ├── Feature/{Login,Friend,Trend,Main,Message,Mine,VoiceRoom,Game,Mall,Gift,Web}/
│   └── Resources/{Assets.xcassets,H5,Geo,Sensitive,Raw}/
└── Tests/                   ← 可选；真机验收不可用单测替代
```

**验证方式**: 目录存在且无越界写入仓根。

---

## 3. 导航 / 生命周期映射

| Android | iOS 等价 | 来源 |
|---|---|---|
| `SplashActivity` → 已登录 `MainActivity` / 未登录 `LoginMainActivity` | `SplashView` → 同路由 | `SplashActivity.kt` |
| `MainActivity` + 五 Tab | `TabView` 或自定义 TabBar（**必须**复刻 `UgbBottomTabBar` 视觉） | `MainActivity.kt` · `UgbBottomTabBar.kt` |
| Tab 顺序 | **交友 → 广场 → 首页 → 消息 → 我的**；默认选中**首页** | `TAB_FRIEND..TAB_MINE`；默认 `TAB_VOICE` |
| `startActivity` | `NavigationStack` path / `fullScreenCover` / `sheet` | 各 Activity |
| 系统返回键 | 导航栏返回 + 侧滑返回；行为对齐 Android `ic_about_back` 无圆底 | 质量杠 §5.5 |
| 深链 / 微信回调 | `onOpenURL` + `WXApi` delegate | `WXPayEntryActivity` |
| 前后台 | `scenePhase`；TIM 前后台切换对齐 `TimChatClient` | realtime 包 |
| 权限 | Info.plist 用途串 + 运行时请求；文案对齐 Android 拒绝态 | Manifest permissions |

---

## 4. 全量页面清单 + 模块拆分

> 状态机见 §7。页面 ID 稳定，禁止改名。

### 4.1 启动 / 登录

| 页面 ID | Android 来源 | 模块（依赖序） | 真机验证要点 |
|---|---|---|---|
| P-SPLASH | `SplashActivity.kt` | M1 品牌动效 → M2 会话恢复 → M3 路由跳转 | 冷启到正确页；无闪白 |
| P-LOGIN-MAIN | `LoginMainActivity` | M1 主视觉 → M2 协议勾选 → M3 进短信/密码 | 文案/按钮与 Android 一致 |
| P-LOGIN-PHONE | `LoginByPhoneActivity` | M1 手机号 → M2 验证码（`api/auth/sms/*`）→ M3 登录成功写 Session | **真实**发码/登录；失败 Toast |
| P-LOGIN-PASSWORD | （同登录流密码） | `api/auth/password/login|register` | 真实调用 |
| P-ONBOARDING | `ProfileOnboardingActivity` | 资料补全 → `PATCH api/users/me` | 完成后进 Main |
| P-LOGIN-PROBE | `LoginResourceProbeActivity` | 资源探测（若发布构建启用） | 与 Android 同条件显示 |

### 4.2 主壳 Tab

| 页面 ID | 来源 | 模块 | 真机验证 |
|---|---|---|---|
| P-TAB-FRIEND | `FriendFragment` · `fragment_friend_tab.xml` | 搜索 → 筛选面板 → 列表/卡片 → 关注 → 分页 | 滚动不穿过滤面板；筛选可用 |
| P-TAB-TREND | `TrendFragment` | Feed → 话题 → 点赞评论 → 发帖入口 | `api/ugb/trends*` 实呼 |
| P-TAB-HOME | `VoiceRoomRecommendFragment` | Banner → 房间列表 → 进房 | `api/party/rooms` / home |
| P-TAB-MESSAGE | `MessageFragment` | 会话列表 → 通知入口 → 缘分 | 会话与未读对齐 |
| P-TAB-MINE | `NewMineFragment` · `fragment_mine.xml` | 头图资料 → 关注粉丝访客 → 钱包入口 → 设置列表 | stats 间距与 Android 一致 |

### 4.3 消息 / 资料 / 关系

| 页面 ID | 来源 |
|---|---|
| P-CHAT | `feature/mine/ChatActivity.kt` |
| P-CHAT-SETTING | `ChatSettingActivity` |
| P-CHAT-PREFS | `ChatPrefsActivity` |
| P-CHAT-HISTORY-SEARCH | `ChatHistorySearchActivity` |
| P-FLASH-IMAGE | `FlashImageActivity` |
| P-NOTICE | `NoticeActivity` |
| P-NOTICE-DETAIL | `NoticeDetailActivity` |
| P-FATE | `FateMatchActivity` |
| P-FATE-RECORD | `MatchRecordActivity` |
| P-USER-PROFILE | `UserProfileActivity` |
| P-VISITORS | `VisitorsActivity` |
| P-FANS-ATTENTION | `FansAttentionActivity` |
| P-BLACKLIST | `BlacklistActivity` |

**P-CHAT 模块序（示例强制）**: M1 会话头 → M2 TIM 消息列表 → M3 输入/表情/贴纸 → M4 闪图 → M5 游戏邀请入口 → M6 通话入口。每模块真机验后再下一步。

### 4.4 我的 / 钱包 / 设置

| 页面 ID | 来源 |
|---|---|
| P-WALLET | `WalletActivity` |
| P-RECHARGE | `RechargeActivity` |
| P-DIAMOND-RECORD | `DiamondRecordActivity` |
| P-CARD-CODE | `CardCodeActivity` |
| P-EDIT-USER | `EditUserInfoActivity` |
| P-SETTINGS | `SettingsActivity` |
| P-ABOUT | `AboutActivity` |
| P-ACCOUNT-SECURITY | `AccountSecurityActivity` |
| P-LOGIN-DEVICES | `LoginDevicesActivity` |
| P-ACCOUNT-MANAGER | `AccountManagerActivity` |
| P-NAME-VERIFY | `NameVerifyActivity` |
| P-FACE-VERIFY | `FaceVerifyActivity` |
| P-PRIVACY | `PrivacySettingsActivity` |
| P-CANCEL | `CancelAccountActivity` |
| P-CHANGE-PASSWORD | `ChangePasswordActivity` |
| P-CS | `CustomerServiceActivity` |

### 4.5 广场扩展

| 页面 ID | 来源 |
|---|---|
| P-TREND-POST | `TrendPostActivity` |
| P-TREND-DETAIL | `TrendDetailActivity` |
| P-TREND-VIDEO | `TrendVideoPlayerActivity` |
| P-TOPIC | `TopicActivity` |
| P-TOPIC-DETAIL | `TopicDetailActivity` |
| P-IMAGE-VIEWER | `ImageViewerActivity` |
| P-SELECT-MEDIA | `SelectVideoAndPhotoActivity` |
| P-WRITE-TEXT | `WriteTextActivity` |
| P-TEXT-TEMPLATE | `SelectTextTemplateActivity` |

### 4.6 语聊

| 页面 ID | 来源 |
|---|---|
| P-ROOM-SESSION | `VoiceRoomSessionActivity` + `VoiceRoomSessionCoordinator` |
| P-ROOM-SET | `VoiceRoomSetActivity` |
| P-ROOM-SETTINGS | `VoiceRoomSettingsActivity` |
| P-ROOM-SEARCH | `RoomSearchActivity` |

### 4.7 商城 / Web

| 页面 ID | 来源 |
|---|---|
| P-MALL-HUB | `MallHubActivity` |
| P-MALL-UGB | `UgbMallActivity` |
| P-MALL-APPLY | `MallApplyActivity` |
| P-SHOP-SHELL | `ShopShellActivity` |
| P-WEB | `WebViewActivity` |

### 4.8 游戏

| 页面 ID | 来源 | 主接口前缀 |
|---|---|---|
| P-GOMOKU | `GomokuActivity` | `api/ugb/gomoku/*` |
| P-LITTLEGO | `LittleGoActivity` | `api/ugb/littlego/*` |
| P-LITTLEGO-TUT | `LittleGoTutorialActivity` | H5/本地 |
| P-MINES | `MinesActivity` | `api/ugb/mines/*` |
| P-CARDS | `CardsActivity` | `api/ugb/cards/*` |
| P-FIGHT | `FightActivity` | `api/ugb/fight/*` |
| P-DRAWGUESS | `DrawGuessActivity` | `api/ugb/drawguess/*` |

### 4.9 支付回调

| 页面 ID | 来源 | 说明 |
|---|---|---|
| P-WX-PAY | `wxapi/WXPayEntryActivity` | iOS：`WXApiDelegate`；**真实**微信回调 |

每页模块拆分执行时：对照该页 layout XML + Activity/Fragment 源码列出控件树，写入 `ugb-ios/PROGRESS.md` 该页小节；**禁止跳过未列出的控件**。

---

## 5. 接口契约（全量）

### 5.1 公共约定

| 项 | MUST |
|---|---|
| Base URL | `https://minip.jsxzygb.com/ugb-api/`（与 `ApiConfig.baseUrl` 一致；末尾 `/`） |
| 路径 | **无**前导 `/ugb-api`；Retrofit 相对路径原样（见附录） |
| Header | `Authorization: Bearer <accessToken>`（需登录接口） |
| 刷新 | 401 → `POST api/auth/refresh`（body: refreshToken, requestId）→ 替换 Session → 重试；对齐 `TokenAuthenticator.kt` |
| 错误态 UI | 对齐 Android：`UgbTip`/Toast/Dialog 文案；禁止静默失败 |
| 列表空态 | 对齐各页 empty view |
| TLS | 复制 `tls-pins.properties`；iOS 用 TrustKit 或自定义 `URLSession` pin；**禁止**关校验糊弄 |

**全量路径表**: [`APPENDIX_API.md`](./APPENDIX_API.md)（187 条，自 `ApiService.kt` 抽取）。

### 5.2 验收方式（每接口）

1. 在调用模块真机操作触发。  
2. 抓包确认 method/path/status/body。  
3. 成功态 UI 与 Android 同路径对比。  
4. 人为断网/401/4xx/5xx 各至少一次，确认失败态。  
5. 在页进度留痕写：`接口 <METHOD path> 实呼 PASS`。

### 5.3 鉴权相关（优先打通）

| Method | Path | 调用页 |
|---|---|---|
| POST | `api/auth/sms/send` | P-LOGIN-PHONE |
| POST | `api/auth/sms/login` | P-LOGIN-PHONE |
| POST | `api/auth/password/login` | 密码登录 |
| POST | `api/auth/password/register` | 注册 |
| POST | `api/auth/refresh` | 全局 |
| POST | `api/auth/logout` | 设置 |
| GET | `api/users/me` | 启动/我的 |
| GET | `api/integrations/im/usersig` | TIM 登录 |

其余 179 条：按页面模块挂载时从附录勾选，**全部**必须在整 App 回归前实呼过至少一次（未用到的死接口：若 Android 亦无入口则登记差异；有入口则 MUST 接通）。

---

## 6. 数据模型 · 存储 · 状态

| Android | iOS MUST |
|---|---|
| `SessionStore` / `TokenPair` / MMKV JSON | 同字段：`accessToken refreshToken userId nickname onboardingCompleted generation` |
| `ChatPrefs` / `NoticeReadStore` / `ChatBackgroundStore` | 同 key 语义复制（MMKV id 对齐或映射表登记） |
| ViewModel + StateFlow | **`@Observable`**（MUST）；生命周期对齐 `viewDidAppear`≈`onAppear` |
| 列表 DiffUtil | `Identifiable` + 稳定 id |
| 禁止 | 用 UserDefaults 明文存 refreshToken 而不加密；可用 Keychain 存 token，MMKV 存非敏感 |

**验证方式**: 杀进程冷启仍登录；logout 清会话。

---

## 7. 流水线状态机（强制门禁）

```
待开发 → 模块已验 → （页内模块全过）→ 整页已验 → 已完成
```

| 状态 | 进入条件 | 禁止 |
|---|---|---|
| 待开发 | 页已列入进度板 | 跳级标完成 |
| 模块已验 | 该模块真机证据 + 相关接口实呼 + UI 对照 PASS | 未截图宣称 PASS |
| 整页已验 | 页内**全部**模块已验 + 整页用户路径走通 | 缺模块 |
| 已完成 | 整页已验 + **commit&push** + 回归清单该页勾选 | 未 push |

**留痕**: `ugb-ios/evidence/<yyyy-MM-dd>/<PAGE_ID>/<MODULE_ID>/` 含：`shots/`、`network.log`、`verdict.md`（PASS/FAIL）。

**阶段 push（H8）**: 每达到「模块已验」可 commit；每「整页已验」**必须** push；里程碑（登录通、五 Tab 通、IM 通、语聊通、支付通）必须 push。

---

## 8. 资源与配置映射（复制优先）

| 安卓来源 | iOS 落点 | 动作 |
|---|---|---|
| `app/src/main/res/drawable*` | `Sources/Resources/Assets.xcassets` 或原文件目录 | **复制**；保留文件名便于对照 |
| `res/layout/*.xml` | 不运行；作视觉真源对照 | 只读参考 |
| `res/values/strings.xml` | `Localizable.xcstrings` / `strings` | **复制文案**；中文为主 |
| `res/values/colors.xml` + theme | Asset Color + SwiftUI Color 扩展 | 色值一致 |
| `assets/h5/*` | `Sources/Resources/H5/` | **原样复制** |
| `assets/geo/cities.json` | `Resources/Geo/` | 复制 |
| `assets/sensitive/words.txt` | `Resources/Sensitive/` | 复制 |
| `res/raw/*` | `Resources/Raw/` | 复制 |
| `app/security/tls-pins.properties` | `Config/tls-pins.properties` | 复制 |
| `BuildConfig.UGB_API_BASE_URL` 等 | `Api.xcconfig` / `Info.plist` | 同值 |
| `BuildConfig.WECHAT_APP_ID` | iOS 微信配置 | 同值 |
| TIM/TRTC AppId/密钥 | 与 Android 同套（从 `server-handoff` / 运行配置读取，**不改后端**） | 复制到 `ugb-ios/Config/Secrets/`（ugb-ios 内 gitignore） |
| `keystore.properties` / jks | **不用于 iOS**；iOS 用 Apple 证书；登记差异 D-SIGN | — |

执行时维护可勾选总表：`ugb-ios/RESOURCE_MAP.md`（允许新建于 ugb-ios）。

---

## 9. Android 特有能力 → iOS

| 能力 | Android | iOS 等价 | 差异登记 |
|---|---|---|---|
| 返回键 | 系统 Back | 导航返回 + 侧滑 | 无功能降级 |
| 权限 | Manifest + runtime | Info.plist + request | 文案对齐 |
| 通知 | POST_NOTIFICATIONS | APNs + 授权弹窗 | 需 Apple 证书；见 D-PUSH |
| 相机/相册 | CAMERA / READ_MEDIA_* | NSCamera/Photo 用法说明 | — |
| 悬浮窗 | SYSTEM_ALERT_WINDOW | 无 1:1；语聊最小化用 PictureInPicture 或 App 内悬浮窗等效 | **D-OVERLAY** |
| 蓝牙 | BLUETOOTH_* | CoreBluetooth 用途串 | 仅语聊需要时 |
| 后台 | 部分前台服务语义 | Audio/VoIP background modes | **D-BG** |
| 微信付款 | `WXPayEntryActivity` exported | URL Scheme / Universal Link | **D-WX** 需配置 bundle |
| 文件共享 | FileProvider | ShareLink / UIDocument | — |
| 屏幕适配 | dp | SwiftUI 布局 + 安全区；对照同逻辑分辨率截图 | — |

无法 1:1 的项必须入 §差异表并给出等效 UX，**禁止静默砍功能**。

---

## 10. 真机调试与验收 SOP

> **命令行细节、与 adb 对照、全自动边界**: 以 [`AUTOMATION.md`](./AUTOMATION.md) 为准（MUST）。  
> **MUST**: 优先 `ugb-ios/scripts/*.sh`（`xcodebuild` / `devicectl`），不必依赖 Xcode GUI「新建工程」；GUI 仅作签名/Instruments 辅助。

### 10.1 环境

| 项 | MUST |
|---|---|
| 硬件 | 实体 iPhone（系统版本 ≥ 工程部署目标；优先较新机型） |
| 软件 | macOS + 最新稳定 Xcode + 本目录 `scripts/` 已落地可跑 |
| 网络 | 可访问 `minip.jsxzygb.com` |
| 对照机 | Android 真机跑同账号 `ge.mo.lin`（只读对照，不改包） |
| 代理 | Proxyman/Charles 可选但推荐 |
| 签名 | Automatic Signing 或有效 Development 描述文件（见 AUTOMATION P-TEAM/P-PROV） |

### 10.2 「零 bug」定义

- 该验收范围内：无崩溃、无错误态死循环、无数据错乱、无与 Android 对照可感知的 UI/文案/流程偏差。  
- 已知平台差异仅允许 §差异表已登记项。  
- 有 FAIL 证据未关闭 → 不得标「整页已验」。

### 10.3 标准用户路径（回归必跑）

1. 冷启 → 登录（短信或密码）→ 资料完善（若需要）→ 五 Tab 各点一次  
2. 交友：搜索/筛选/关注/进主页  
3. 广场：刷 feed/点赞/评论/发帖（可测环境）  
4. 首页：进语聊房 → 上麦/礼物（权限内）→ 退房  
5. 消息：开会话 → 发文本/表情 → 通知已读  
6. 我的：钱包页浏览 → 设置 → 关于  
7. 商城 Hub 打开  
8. 从聊天发起一局小游戏邀请（可取消）  
9. 杀进程冷启仍登录  

每步截图/录屏落入 `evidence/`。

### 10.4 Bug 归零

看板：`ugb-ios/BUGS.md`（仅 ugb-ios）。状态：Open → Fixed-待验 → Closed。Open>0 时禁止宣称全局完成。

---

## 11. 进度文档规则（隔离）

| 规则 | MUST |
|---|---|
| 文件 | 仅 `ugb-ios/PROGRESS.md`（可增 `ugb-ios/BUGS.md` / `RESOURCE_MAP.md`） |
| 禁止 | 编辑仓根 `PROGRESS.md`、`docs/**`、`ugb-android/**` |
| 校验 | PR/提交前：`git diff --name-only` 全部 `ugb-ios/`；`Select-String` 仓根 PROGRESS 无「ugb-ios/Swift/iOS复刻」新增句 |

字段与模板见现有 `ugb-ios/PROGRESS.md`。

---

## 12. DoD · 怎样算 100% 完成

全部勾选且可复验：

- [ ] H1–H10 持续满足  
- [ ] §4 全部页面 ID 状态 = **已完成**  
- [ ] §10.3 回归路径全 PASS（最新 evidence）  
- [ ] `APPENDIX_API.md` 中凡 Android 有入口的接口均有实呼记录  
- [ ] 资源映射表 100% 勾选；密钥/TLS/微信/TIM 配置可用  
- [ ] `BUGS.md` Open = 0  
- [ ] 与 Android 同账号对照：五 Tab + 聊天 + 语聊 + 钱包入口无功能性差异（差异表除外）  
- [ ] 远程 git 含最终 push；`ugb-ios/PROGRESS.md` 交接区写明「复刻完成」与证据根路径  

**未全部勾选 = 未完成。禁止用模拟器替代真机门禁。**

---

## 13. 差异与风险登记

| ID | 差异 | 原因 | 等效方案 | 对 100% 影响 | 确认 |
|---|---|---|---|---|---|
| D-HOST | 规范撰写/索引可在 Windows；**实现必须在 macOS** | iOS 工具链 | 执行 AI 换 Mac | 阻塞实现 | 开工自检 |
| D-OVERLAY | 系统级悬浮窗无 1:1 | iOS 限制 | App 内悬浮 + PiP | UX 近似 | 整页语聊验收 |
| D-PUSH | APNs 证书/描述文件 | Apple 体系 | 配置推送；无证书则登记阻塞 | 可能 BLOCKED | 产品 |
| D-WX | 微信 iOS 需 Universal Link/Bundle 白名单 | 开放平台 | 复制 AppId；补 Link | 支付 | 支付里程碑 |
| D-SIGN | 无 jks；用 Apple 分发证书 | 平台 | 独立签名 | 无 | — |
| D-SMS | 生产短信可能仍为 dev | 后端现状**不改** | 与 Android 相同方式登录 | 无 | — |
| D-FIND-SKILLS | npm `find-skills` 404 | 包名实为 `skills` | 已用 `npx skills` | 无 | 已处理 |

冲突处理原则：硬约束 > 平台限制登记差异 > 禁止静默降级。

---

## 14. Skills / MCP（已装 · 仅 ugb-ios）

> 注：`npx find-skills` 不存在（404）；等价 CLI 为 **`npx skills`**。  
> **完整分类索引（41 个）**: [`SKILLS_INDEX.md`](./SKILLS_INDEX.md) — 执行 AI 按任务加载，禁止一次全塞。

| 类别 | 代表 Skill（详见索引） |
|---|---|
| SwiftUI / UI | `swiftui-pro` `swiftui-expert-skill` `swiftui-patterns` `swiftui-navigation` `swiftui-animation` `swiftui-uikit-interop` `swiftui-performance-audit` `mobile-ios-design` `write-swift` |
| 并发 / 测试 | `swift-concurrency-pro` `swift-concurrency` `swift-testing-pro` `swift-protocol-di-testing` |
| IM 平台能力 | `ios-networking` `swift-security` `callkit` `push-notifications` `background-processing` `permissionkit` `photokit` `authentication` `swiftui-webkit` |
| Xcode | `xcode-project-setup` `xcode-build-fixer` `xcode-build-orchestrator` `xcode-project-analyzer` `asc-xcode-build` `app-store-review` |

过程中缺知识：`npx skills find <query>` → `npx skills add <owner/repo@skill> -a cursor -y --copy` → 更新 `SKILLS_INDEX.md`。  
**无公开 skill**：TIM / TUICallKit / TRTC / 微信 OpenSDK → 读各官方文档，禁止臆造 API。

MCP：真机操控优先 Xcode + `devicectl`/Instruments；业务与证据仍只写 `ugb-ios/`。  
**诚实边界**: Skills 降低 API 用错概率，**不能**替代 H4 真机与 H6 实呼。

---

## 15. 给执行 AI 的工作循环（伪代码）

```
assert working_tree_writes_only_under("ugb-ios/")
assert host_is_macos()            # else BLOCKED:D-HOST — 可读规范但不得宣称完成
load_skills("ugb-ios/.agents/skills")
read("ugb-ios/AUTOMATION.md")
assert automation_prereqs_P_star() # 证书/真机/网络；缺则 BLOCKED，禁止提问代替登记
fill_toolchain_snapshot_latest_stable()
implement_or_fix_scripts("ugb-ios/scripts/")  # 占位 exit2 必须先落地
open("ugb-ios/PROGRESS.md")
for page in PAGE_LIST_IN_ORDER:  # Splash→Login→MainTabs→Chat→Room→Mine→Mall→Games
    set_status(page, "待开发")
    modules = derive_modules_from_android_sources(page)  # 读 layout+kt，禁止臆造
    write_module_checklist_into_PROGRESS(page, modules)
    for m in modules:
        implement_only_in_ugb_ios(m)
        wire_real_apis(m)  # APPENDIX_API / ApiService + 模型源码
        run("./scripts/verify-loop.sh --page page --module m") -> evidence
        if fail: fix until pass (max 3 same-defect rounds)
        set_module(page, m, "模块已验")
        git_commit_push_allowed_stage()
    run_verify_loop_full_page(page)
    set_status(page, "整页已验")
    git_commit_and_push()  # H8 MUST
    set_status(page, "已完成")
run_regression_10_3()
assert DoD_all_checked()
final_push()
```

**禁止**: 先搭空壳再「统一接接口」冒充完成；禁止模拟器替代 H4；禁止在前置 BLOCKED 时勾选 DoD。

---

## 16. 输出前自检（规范作者 · 诚实版）

| 问题 | 答案 |
|---|---|
| 全新 AI 只读本规范能否不问人**开工写代码**？ | **能**，但前提是 Mac+Xcode+真机+签名（见 `AUTOMATION.md` §2）；Windows **不能**完成 |
| 能否保证「零人工、全自动」做到 DoD 100%？ | **不能保证**：缺 Apple 证书/真机/微信 iOS 配置/git push 凭据时必须 BLOCKED；有前置时 **MUST 自驱跑通**，禁止用提问代替执行 |
| 文档是否已等同 Android `verify-loop` 成熟度？ | **门禁与步骤已写清**；`scripts/*.sh` 初始为占位，**执行 AI MUST 落地后**才具备同级自动化 |
| 页面/接口是否均有仓库路径？ | **路径级是**（§4、附录）；控件级模块表执行时从 Android 源码展开 |
| 真机与流水线是否仍为强制门禁？ | **是**（H4/H7/§7/§12） |
| 是否越界改 Android/后端？ | **否**（仅 ugb-ios） |
| mock 是否允许？ | **否**（H6） |

---

## 17. 建议实施顺序（里程碑）

1. Xcode 工程骨架 + 复制资源/配置 + 网络层（Auth/Refresh/TLS）  
2. Splash + Login 真实打通  
3. Main 五 Tab UI + 各 Tab 只读接口  
4. Chat + TIM  
5. VoiceRoom + TRTC  
6. 钱包/设置/商城/游戏  
7. 微信支付回调  
8. 全量回归 + DoD  

每里程碑：**真机验 → commit → push**。
