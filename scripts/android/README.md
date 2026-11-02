# scripts/android

> **用途**: 自治闭环可复用动作（本仓为 Windows，扩展名 `.ps1`；等同需求描述中的 `.sh` 角色）  
> **最后更新**: 2026-10-23

| 脚本（权威 `.ps1`） | `.sh` 包装 | 用途 | 幂等 |
|---|---|---|---|
| `env-check.ps1` | `env-check.sh` | adb/设备/gradlew 自检 | 是 |
| `build-install.ps1` | `build-install.sh` | 编译+安装+冷启 | 编译是 |
| `verify-loop.ps1` | `verify-loop.sh` | 单轮驱动至截图+diag | 否 |
| `capture.ps1` | `capture.sh` | 截图/短录屏 | 是 |
| `diag.ps1` | `diag.sh` | logcat/meminfo/gfxinfo | 是 |
| `ui-dump.ps1` | `ui-dump.sh` | UI 树与坐标 | 是 |

Windows 默认用 `.ps1`。`.sh` 仅转调 PowerShell。规范：`docs/workflow/android-autonomous-loop.md`。
