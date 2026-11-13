# 代码定位地图

> **用途**: 从用户现象 / 功能名反到目录与关键文件，并标明影响面  
> **适用对象**: 排障、功能改动  
> **最后更新**: 2026-11-02  
> **状态**: 最新  
> **可信度**: 高（包路径来自仓库树）

开篇三句：按功能行找目录，再打开关键文件列；改前看影响面。路由授权见 `docs/13a`。导航：`docs/00-INDEX.md` §B5。  
**文件名 / Activity 全表 / internal 全表**：`docs/FILE-LOCATOR.md`（比本文件更全）。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 客户端 |
| §2 | 服务端 |
| §3 | 跨端契约 |

## 1. 客户端（`ugb-android/app/src/main/java/ge/mo/lin/`）

| 功能 / 现象关键词 | 目录 | 关键文件（入口） | 影响面 |
|---|---|---|---|
| 启动 / 白屏进壳 | `feature/main` / 根包 | `SplashActivity` `MainActivity` | 全 App 入口 |
| 交友 Tab | `feature/friend` | `FriendFragment` | 交友列表/筛选 |
| 广场 / 动态 | `feature/trend` | `TrendFragment` `UgbTrendCardAdapter` | 动态流、发帖、主页动态卡 |
| 首页语聊推荐 | `feature/main` | `VoiceRoomRecommendFragment` | 房卡、建房入口 |
| 消息列表 | `feature/message` | `MessageFragment` | 会话未读、入口 |
| 我的 | `feature/mine` | `NewMineFragment` · `fragment_mine.xml` | 个人中心入口聚合 |
| 私聊 | `feature/mine` | `ChatActivity` `ChatSandView` | 消息收发、主题、删除动效 |
| 访客 | `feature/mine` | `VisitorsActivity` | 访客列表/聊聊 |
| 钱包 / 充值 | `feature/mine` | `WalletActivity` `RechargeActivity` | 余额、支付桥 |
| 语音房会话 | `feature/voiceroom` | `VoiceRoomSessionActivity` | 麦位/房内 UI |
| 登录 | `feature/login` | `LoginMainActivity` 等 | 认证 |
| 商城 | `feature/mall` | Hub/店壳 Activity | 商城壳 |
| 游戏 | `feature/game` | 各玩法 `*Activity` + `dual/MiniGameInvite` | 邀约协议 |
| 网络 API | `common/network` | `ApiService` `ApiConfig` | 全接口 DTO |
| TIM | `common/realtime` | Tim 封装客户端 | IM 登录发送 |
| 主题 | `common/prefs` | `ChatThemePalette` `ChatThemeUi` | 聊天与跟随页染色 |
| UI 基建 | `ui/common` `common/ui` | `UgbDialog` `UgbTip` | 全局弹窗/提示 |
| BottomSheet 按住返回底黑 | `common/ui` · `feature/mine` | `UgbSheets` · `GiftPanelLayout` · `EditUserInfoActivity.pickPersonaTags` | 经验卡 `docs/ops/bottomsheet-predictive-back.md` |
| Web/H5 | `feature/web` + `assets/h5` | `WebViewActivity` | 协议/会员等 H5 |
| 通话 UI | `ugb-android/tuicallkit/` | vendored | 音视频通话 |
| 语聊 UI 组件 | `ugb-android/tuilivekit/` | vendored | 房内组件 |

资源布局：`ugb-android/app/src/main/res/layout/`（改 UI 时与对应 Activity/Fragment 同改）。

## 2. 服务端（`ugb-server/`）

| 功能 | 目录 | 关键入口 | 影响面 |
|---|---|---|---|
| 进程入口 / 路由注册 | `cmd/server` | `main.go` | 全部 HTTP |
| 认证会话 | `internal/auth` | handlers + JWT | 登录/刷新/踢下线 |
| 用户 / 关系 | `internal/user` 等 | — | 资料关注 |
| 语音房 | `internal/party` | — | 房间麦位 |
| 聊天 / IM | `internal/chat` `internal/im` | — | 会话、UserSig、回调 |
| 动态 | `internal/trend` | — | 广场 |
| 钱包 / VIP / 礼物 | `internal/wallet` `vip` `gift` | — | 资产 |
| 支付 | `internal/pay` | — | 微信回调 |
| 商城 | `internal/mall` | — | Hub/入驻 |
| 小游戏 | `internal/gomoku` 等 | — | 双人局 |
| 迁移 | `migrations/` | `embed.go` LatestVersion | schema |
| 部署 | `deploy/` | `deploy.ps1` | 生产发布 |

## 3. 跨端契约

| 契约 | 权威 |
|---|---|
| HTTP 路径 / 鉴权 | 代码 Register + `docs/13a` |
| 响应 envelope | `docs/07`；改之同步 Android DTO |
| 商城 | `docs/12` |
| TIM wire ID | `docs/05` |
| 表前缀 | `docs/08`（仅 `ugb_*`） |
