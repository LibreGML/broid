# Spec · 登录与资料引导

> **ROLE**: 登录/注册/资料引导改动前必读  
> **READ_WHEN**: 改 `feature/login`、`ProfileOnboarding`、auth API  
> **FACT_CHECK**: 2026-10-23  
> **状态来源**: `PROGRESS.md` §3

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | 约束 |
| §4 | 验证 |
| §5 | 权威源码 |

## 1. 范围

短信登录、密码登录/注册、资料引导页。

## 2. 当前行为（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| 短信登录 | PARTIAL（生产 `UGB_SMS_PROVIDER=dev` 固定码） |
| 密码登录/注册 | DONE |
| 资料引导 | DONE（`ProfileOnboardingActivity`） |

## 3. 约束

- 正式短信通道仍 BLOCKED（PROGRESS §8 B1）  
- 鉴权与 token 刷新遵循 `docs/07` / `docs/13a`  
- 密钥不进客户端明文文档  

## 4. 验证

- 客户端：`scripts/android/build-install.ps1` + 真机登录→主壳（闭环）  
- 后端：`scripts/build/verify-server.ps1` + `/ready`

## 5. 权威源码（字段不在本 spec 维护）

| 侧 | 指针 |
|---|---|
| Android API | `ugb-android/.../common/network/ApiService.kt`（login/register/sms） |
| 客户端页 | `feature/login/**` · `ProfileOnboardingActivity` |
| Go | `ugb-server/internal/auth/` |
| 路由授权 | `docs/13a-route-authorization.md` |
