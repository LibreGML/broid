---
name: verify
description: 运行 UGB 构建验证脚本。
---

# SKILL — 验证

| 场景 | 命令 |
|---|---|
| Android | `powershell -NoProfile -File scripts\build\verify-android.ps1` |
| Go | `powershell -NoProfile -File scripts\build\verify-server.ps1` |
| **Go 行为变上线** | verify 通过后立刻 `scripts\deploy\deploy-server.ps1` + ready（§7.5） |
| 两端 | `powershell -NoProfile -File scripts\build\build-all.ps1` |
| 环境 | `powershell -NoProfile -File scripts\bootstrap\prepare-env.ps1` |

失败：读终端末尾 → 最小修复 → 重跑同一脚本。  
后端行为变更：verify **不是**完成；必须接自部署技能 `server-deploy`。
