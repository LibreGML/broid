---
name: android-verify
description: >
  UGB Android 自治闭环。任何改 ugb-android 功能/UI 的需求在交付前必须执行：
  读 docs/workflow/android-autonomous-loop.md → 验收清单 → 编译安装 → adb 导航 →
  截图/录屏 → 视觉自检 → FAIL 则修复重跑。无截图证据不得声称完成。
---

# SKILL — Android 自治闭环

## 强制阅读

1. `@docs/workflow/ai-full-automation.md`（零干预：自决、禁止请示）  
2. `@docs/workflow/android-autonomous-loop.md`（全文流程）  
3. `@docs/workflow/android-device-env.md`（环境真值）  
4. `@docs/conventions/ai-quality-bar.md` §5（圆角图；**§5.5 标准返回无圆底**；**§5.6 顶栏标题整栏居中**）  

## 步骤（照做）

1. **拆清单**：写入 `evidence/<日期>/<需求短名>/checklist.md`  
2. **环境**：`powershell -File scripts\android\env-check.ps1`  
3. **编译安装冷启**：`powershell -File scripts\android\build-install.ps1`  
4. **清 logcat**：`adb logcat -c`  
5. **导航**：`ui-dump.ps1` → `input tap`；未 exported Activity 禁止瞎 `am start`  
6. **采证**：`capture.ps1`；动效用 `-RecordSec 8..15`  
7. **看图**：用 Read 打开 png；查 logcat；填 `verdict.md` 每条 PASS/FAIL  
   - **FAIL**：图片直角四角；返回带圆形/胶囊底或非 `ic_about_back`；顶栏标题被左右控件挤偏（非整栏居中）；不可读/主题断层  
8. **FAIL**：最小修复 → 从步骤 3 全套重来（最多 6 轮；同缺陷 3 轮终止）  
9. **PASS**：整理 `final/`；更新 `PROGRESS.md`  

## 禁止

- 构建成功当完成；不问用户来代替动手；毁设备（恢复出厂/擦分区）  

## 脚本入口

`scripts/android/{env-check,build-install,verify-loop,capture,diag,ui-dump}.ps1`
