# Spec · 我的 / 资料 / 设置

> **ROLE**: 「我的」页与设置类改动前必读  
> **READ_WHEN**: 改 `NewMineFragment`、设置/隐私/关于等  
> **FACT_CHECK**: 2026-10-23

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | REMOVED 禁恢复 |
| §3 | 约束 |
| §4 | 权威源码 |

## 1. 范围

资料、关系入口、会员/充值入口、礼物图鉴、商城入口、设置、关于宇宙页等。

## 2. REMOVED（禁恢复）

见 `PROGRESS.md` §7：铭牌/高光、宠物家园、装扮中心改商城等。改「我的」前先核对。

## 3. 约束

- 人脸核身仍 BLOCKED（PROGRESS §8 B4）  
- 设置/隐私改动须走 Android 闭环（截图）  
- **他人主页**（`UserProfileActivity`）：点击头像 / 主页背景 → `ImageViewerActivity` 全屏预览，点按或长按可保存到相册；无远端图则 tip 提示。直播中点头像先选「查看头像 / 进入房间」。  

## 4. 权威源码

| 侧 | 指针 |
|---|---|
| 我的 Tab | `feature/main/NewMineFragment.kt` · `MineViewModel` |
| 设置类 | `feature/mine/SettingsActivity` · `PrivacySettingsActivity` · `AccountSecurityActivity` · `AboutActivity` |
| 资料 | `EditUserInfoActivity` · `UserProfileActivity` · `ProfileOnboardingActivity` |
| API | `ApiService.kt` 用户/资料相关；`ugb-server/internal/user/` |
