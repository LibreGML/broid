# scripts · 脚本台账

> **用途**: 全部运维/构建脚本的用途、入参、副作用、幂等与危险级别  
> **适用对象**: AI 与运维  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高

开篇三句：按目录调用。导航 `docs/00-INDEX.md` §B4/§D。目录约定 `docs/conventions/vibe-layout.md` §4。`deploy/` 有回滚；**后端行为变更必须本会话自部署**（`server-autodeploy.md`），禁止把「危险」当跳过。

## 台账

| 路径 | 用途 | 何时调用 | 入参 | 副作用 | 幂等 | 危险 |
|---|---|---|---|---|---|---|
| `bootstrap/prepare-env.ps1` | 校验 JDK/Go/adb/灾备文件 | clone 后、排障前 | 无 | 无 | 是 | 否 |
| `build/verify-android.ps1` | `:app:assembleDebug` | 改客户端后 | `-Install` | 生成 `app/build`；可选 adb 安装 | 是 | 低 |
| `build/verify-server.ps1` | `go build ./...` | 改后端后 | 无 | 可能生成 exe 到模块目录 | 是 | 否 |
| `build/build-all.ps1` | 串行两端构建 | 收工/换机验证 | 无 | 同上 | 是 | 否 |
| `deploy/deploy-server.ps1` | 生产**自部署** | ugb-server 行为变更（§7.5 **强制**） | `-PackageOnly`（≠完成） | 远程切镜像 | 否 | 有回滚 |
| `diagnose/diagnose.ps1` | 环境+ready(+可选 go build) | 排障 | `-SkipBuild` | 无写生产 | 是 | 否 |
| `diagnose/ready-check.ps1` | GET `/ready` | 探活 | `-BaseUrl` | HTTP GET | 是 | 否 |
| `device/shot.ps1` | 真机截图 | UI 验收 | 见脚本头 | 写 `.shots/`（gitignore） | 是 | 低 |
| `device/dump.ps1` | uiautomator dump | 自动化定位 | 见脚本头 | 写 `.shots/` | 是 | 低 |
| `device/device.ps1` | 默认设备辅助 | 真机 | 见脚本头 | adb | 是 | 低 |
| `security/security-smoke.ps1` | 安全冒烟 | 专项 | 见脚本头 | 可能打测试流量 | 视实现 | 中 |
| `security/security-authz-smoke.ps1` | 授权冒烟 | 专项 | 见脚本头 | 同上 | 视实现 | 中 |
| `security/waved-*.py` / `*.gradle` | 依赖/IM 审计 | 安全审计 | 见脚本头 | 写报告文件 | 是 | 否 |
| `ugb-server/deploy/deploy.ps1` | 真实打包上传 | 发布 | `-PackageOnly` | 生产变更 | 否 | **是** |
| `android/env-check.ps1` | 闭环环境自检 | 真机验证前 | `-Serial` | 无 | 是 | 否 |
| `android/build-install.ps1` | 编译+安装+冷启 Splash | 每轮迭代 | `-Serial` `-SkipBuild` | 覆盖安装 ge.mo.lin | 编译是 | 低 |
| `android/verify-loop.ps1` | 单轮：检查→安装→截图→diag | `/verify` | `-EvidenceDir` | 写 evidence | 否 | 低 |
| `android/capture.ps1` | 截图/录屏 | 采证 | `-OutDir` `-Name` `-RecordSec` | 写 png/mp4 | 是 | 否 |
| `android/diag.ps1` | logcat/meminfo/gfxinfo | 失败分析 | `-OutDir` | 写文本 | 是 | 否 |
| `android/ui-dump.ps1` | UI 树与点击坐标 | 导航前 | `-OutDir` `-Filter` | 写 xml/txt | 是 | 否 |

权威部署实现保留在 `ugb-server/deploy/`。闭环规范：`docs/workflow/android-autonomous-loop.md`。  
本仓脚本为 **PowerShell `.ps1`**（Windows）；等价于需求描述中的 `.sh` 角色。
