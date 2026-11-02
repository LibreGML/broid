# Spec · 访客

> **ROLE**: 访客列表改动前必读  
> **READ_WHEN**: 改 `VisitorsActivity` / `social/visitors` API  
> **FACT_CHECK**: 2026-10-23

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | UI 约束 |
| §4 | 验证 |
| §5 | 权威源码 |

## 1. 范围

谁看过我 / 我看过谁；主页访问写入；聊聊 CTA。

## 2. 当前行为

| 项 | 事实 |
|---|---|
| API | `GET /api/ugb/social/visitors?direction=inbound\|outbound`；免会员完整列表（PROGRESS/DELTA） |
| 写入 | 打开他人主页写入 `ugb_profile_visit` |
| 客户端 | `VisitorsActivity`；跟随 `ChatThemePalette` |
| 返回按钮 | 与钱包同款 `ic_back_rounded` + 主题圆底 |

## 3. UI 约束

一体化主题染色；头栏与页体无硬切色块。

## 4. 验证

`scripts/android/build-install.ps1` + 闭环截图；路径：我的 → 访客。  
`VisitorsActivity` 可能未 exported，自动化须从 UI 导航进入。

## 5. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `feature/mine/VisitorsActivity.kt` · `ChatTheme*` |
| Go | `ugb-server/internal/` 下 social/visitors 相关 handler（以路由注册为准） |
