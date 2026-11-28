# 容灾：从零到跑起来

> **用途**: 全新机器仅靠本仓库恢复开发/部署能力  
> **适用对象**: 换机、灾备演练、新成员  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高（命令来自仓库脚本与 `deploy.ps1`；系统预装项无法进仓）

开篇三句：本仓是内网容灾快照；密钥与 `.env` 应在仓内。最短路径：clone → `prepare-env` → `build-all`。生产另需本机 SSH 私钥（不进仓）与主机 Docker 栈。导航：`docs/00-INDEX.md` §B6。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 唯一需预装的基础工具 |
| §2 | 最短恢复路径 |
| §3 | 生产部署附加步 |
| §4 | 检查清单 |

## 1. 唯一需预装的基础工具（无法进仓）

| 工具 | 版本要求（读自仓库） | 获取 |
|---|---|---|
| Windows 10+ / PowerShell | **5.1**（本仓脚本按 5.1 写） | 系统自带 |
| JDK | **21**（Temurin / Oracle / Microsoft 均可）；项目统一 21，已在 AGP **9.3.2** / Gradle **9.5.0** 下验证。优先设 `JAVA_HOME`；仅 PATH 有 `java` → `prepare-env` WARN | 本机安装 |
| Android SDK | `compileSdk` **37**、`minSdk` **24** | Studio 或 cmdline-tools；`ugb-android/local.properties` → `sdk.dir` |
| Go | **以 `ugb-server/go.mod` 为准（声明 1.26.x）**；本机较低版本若仍能 `go build` → WARN，**勿为迁就本机改 go.mod** | https://go.dev/dl/ |
| adb | 随 platform-tools | Android SDK |
| Git | 任意近期版 | — |
| SSH 客户端 | OpenSSH | 部署用；私钥默认路径见 §3 |
| （仅生产机）Docker / MySQL / Redis / OpenResty | 见 `server-handoff/MANIFEST.txt` | 服务器侧 |

除此表外，**不应再有**必须手工准备的密钥文件——它们应已在 `ugb-server/.env`、`certs/`、`server-handoff/`（台账：`docs/ops/credentials-ledger.md`）。

## 2. 最短恢复路径（开发机）

在仓库根执行：

```powershell
# 1) 校验工具链 + 关键灾备文件是否存在
powershell -NoProfile -File .\scripts\bootstrap\prepare-env.ps1

# 2) 若 local.properties 缺少 sdk.dir：用本机 SDK 路径创建/改写
#    例：sdk.dir=C\:\\Users\\YOU\\AppData\\Local\\Android\\Sdk

# 3) 一键构建两端
powershell -NoProfile -File .\scripts\build\build-all.ps1

# 4)（可选）装到已连接真机
powershell -NoProfile -File .\scripts\build\verify-android.ps1 -Install

# 5)（可选）探活公网 API
powershell -NoProfile -File .\scripts\diagnose\ready-check.ps1
```

客户端默认 API：`https://minip.jsxzygb.com/ugb-api`（BuildConfig）。

## 3. 生产部署附加步

1. 确认本机存在部署用 SSH 私钥：`deploy.ps1` 使用  
   `$env:USERPROFILE\.ssh\id_ed25519_1panel` → 目标 `root@124.220.198.219`。  
   **私钥故意不进仓**（最终拍板，见凭证台账 §4 / vibe-layout §8）。  
2. 服务器已按 `server-handoff/MANIFEST.txt` 装好 Docker/MySQL/Redis/OpenResty，且 `/opt/200gb-ssd/ugb-server` 有运行时 `.env` 与微信证书挂载。  
3. 仓库根执行：

```powershell
powershell -NoProfile -File .\scripts\deploy\deploy-server.ps1
```

或：`ugb-server\deploy\deploy.ps1`（可先 `-PackageOnly` 只打包不上传）。

4. 冒烟：`scripts\diagnose\ready-check.ps1` + 相关业务 API。

## 4. 检查清单

- [ ] §1 工具已装且 `prepare-env.ps1` 退出码 0  
- [ ] `ugb-server/.env` 与 `certs/wechat/*.pem` 存在  
- [ ] `ugb-android/local.properties` 含有效 `sdk.dir`  
- [ ] `build-all.ps1` 绿  
- [ ]（生产）SSH 钥可用且 `deploy-server.ps1` 成功  
- [ ] `/ready` 返回成功  
