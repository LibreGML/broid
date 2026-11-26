# scripts · 脚本台账

> **用途**: 全部运维/构建脚本的用途、入参、副作用、幂等与危险级别  
> **适用对象**: AI 与运维  
> **最后更新**: 2026-11-26  
> **状态**: 最新  
> **可信度**: 高

开篇：按目录调用。导航 `docs/00-INDEX.md` §B4 / **§B4a** / §D / §F · 精定位 `docs/FILE-LOCATOR.md` §7.2 / **§8**。目录约定 `docs/conventions/vibe-layout.md` §4。  
`deploy/` 有回滚；**后端行为变更必须本会话自部署**（`server-autodeploy.md`），禁止把「危险」当跳过。  
**Gitea Actions**：`docs/ops/gitea-actions.md` — Linux bash 为 Runner 权威路径；`.ps1` 为本机应急。  
**`scripts/ci/_remote_*`**：仅 Gitea 机运维一次性脚本，**不是**日常开发入口。

## 台账

| 路径 | 用途 | 何时调用 | 入参 | 副作用 | 幂等 | 危险 |
|---|---|---|---|---|---|---|
| `bootstrap/prepare-env.ps1` | 校验 JDK/Go/adb/灾备文件 | clone 后、排障前 | 无 | 无 | 是 | 否 |
| `build/verify-server.sh` | gofmt/vet/test/build + embed | CI / 改后端 | 无 | 无写生产 | 是 | 否 |
| `build/verify-admin.sh` / `verify-office.sh` | npm lint+build（`npm-cn`） | CI / 改前端 | `UGB_NPM_AUDIT_STRICT` | 写 dist | 是 | 否 |
| `build/verify-android.sh` | debug + 单测 + releaseValidation | CI | 需 SDK | 写 build | 是 | 低 |
| `ci/secret-scan.sh` | 防密钥进仓 | 每个 PR/push | 无 | 无 | 是 | 否 |
| `ci/validate-workflows.sh` | workflow 契约静态检查 | ci-security | 无 | 无 | 是 | 否 |
| `ci/checkout.sh` | Act Runner 轻量 checkout | workflows | `UGB_FETCH_DEPTH` | 写工作区 | 是 | 否 |
| `ci/install-go.sh` / `install-node22.sh` / `ensure-packages.sh` | CI 工具链 | pipelines | 包名 | 写系统 | 是 | 低 |
| `ci/npm-cn.sh` | 国内 npm + ci 重试 | admin/office | `NPM_REGISTRY` | npm config | 是 | 否 |
| `ci/setup-android-sdk.sh` / `setup-gradle-mirrors.sh` | Android CI | android pipeline | 无 | SDK/gradle | 是 | 低 |
| `deploy/lib/ssh.sh` / `lib/smoke.sh` | CD SSH + 冒烟 | 被 deploy-*.sh source | Secrets | 临时密钥 | 是 | 中 |
| `deploy/deploy-server.sh` | 生产自部署（Linux/Actions） | main CD | `--package-only` | 远程切镜像 | 否 | 有回滚 |
| `deploy/deploy-admin.sh` / `deploy-office.sh` / `deploy-android-apk.sh` | 静态 / APK CD | main CD | Secrets | 远程发布 | 否 | 中 |
| `build/verify-android.ps1` | `:app:assembleDebug`（若存在） | 改客户端后 | `-Install` | 生成 `app/build`；可选 adb 安装 | 是 | 低 |
| `build/verify-server.ps1` | `go build ./...`（若存在） | 改后端后 | 无 | 可能生成 exe | 是 | 否 |
| `build/build-all.ps1` | 串行两端构建（若存在） | 收工/换机验证 | 无 | 同上 | 是 | 否 |
| `deploy/deploy-server.ps1` | 生产**自部署**（本机） | ugb-server 行为变更（§7.5 **强制**） | `-PackageOnly`（≠完成） | 远程切镜像 | 否 | 有回滚 |
| `deploy/deploy-admin.ps1` | 管理端静态部署 | 改 `ugb-admin` 后 | 见脚本头 | 远程静态资源 | 否 | 中 |
| `diagnose/diagnose.ps1` | 环境+ready(+可选 go build) | 排障 | `-SkipBuild` | 无写生产 | 是 | 否 |
| `diagnose/ready-check.ps1` | GET `/ready` | 探活 | `-BaseUrl` | HTTP GET | 是 | 否 |
| `diagnose/metrics-check.ps1` | 经 SSH 取指标汇总（公网 `/metrics` 已 403） | 并发/SLO 抽检 | `-Remote` `-SshKey` | 主机回环 GET | 是 | 否 |
| `diagnose/metrics-fetch.ps1` | 经 SSH 取指标：JSON 或 Prometheus 文本，可指定副本 | 运维接入 / 压测取证 | `-Format` `-Target` `-Remote` `-SshKey` | 主机回环 GET | 是 | 否 |
| `ops/reconcile-wallet.ps1` | 钱包对账 | 账本异常 | 见脚本头 | 只读/报表 | 视实现 | 中 |
| `device/shot.ps1` | 真机截图 | UI 验收 | 见脚本头 | 写 `.shots/`（gitignore） | 是 | 低 |
| `device/dump.ps1` | uiautomator dump | 自动化定位 | 见脚本头 | 写 `.shots/` | 是 | 低 |
| `device/device.ps1` | 默认设备辅助 | 真机 | 见脚本头 | adb | 是 | 低 |
| `security/metrics-exposure-smoke.ps1` | 断言公网拿不到 `/ugb-api/metrics`，且 `/ready` 仍 200 | 部署后 / 专项 | `-BaseUrl` `-EvidencePath` | 只读 GET | 是 | 否 |
| `security/security-smoke.ps1` | 安全冒烟 | 专项 | 见脚本头 | 可能打测试流量 | 视实现 | 中 |
| `security/security-authz-smoke.ps1` | 授权冒烟 | 专项 | 见脚本头 | 同上 | 视实现 | 中 |
| `android/env-check.ps1` | 闭环环境自检 | 真机验证前 | `-Serial` | 无 | 是 | 否 |
| `android/build-install.ps1` | 编译+安装+冷启 Splash | 每轮迭代 | `-Serial` `-SkipBuild` | 覆盖安装 ge.mo.lin | 编译是 | 低 |
| `android/verify-loop.ps1` | 单轮：检查→安装→截图→diag | `/verify` | `-EvidenceDir` | 写 evidence | 否 | 低 |
| `android/capture.ps1` | 截图/录屏 | 采证 | `-OutDir` `-Name` `-RecordSec` | 写 png/mp4 | 是 | 否 |
| `android/diag.ps1` | logcat/meminfo/gfxinfo | 失败分析 | `-OutDir` | 写文本 | 是 | 否 |
| `android/ui-dump.ps1` | UI 树与点击坐标 | 导航前 | `-OutDir` `-Filter` | 写 xml/txt | 是 | 否 |
| `stress/run-ladder.ps1` | 公网 Runspace 阶梯 | 读冒烟 | `-Levels` `-MaxStage` | 压测流量 | 否 | 中 |
| `stress/run-conn-ladder.ps1` | vegeta/k6 1k–10k 长连接 | 万级验证 | `-Levels` | 主机 loopback 压测 | 否 | 中高 |
| `stress/run-write-load.ps1` | 写满载 + restore | 写路径验收 | `-VUs` `-TokenCount` | 写库后 restore | 否 | **高**（有闸门） |
| `stress/install-remote-tools.ps1` | 远端 vegeta/k6 | 压测前 | 无 | 写 `/opt/200gb-ssd/ugb-stress` | 是 | 低 |
| `stress/mint-stress-token.ps1` | 单号压测 token | 写/鉴权压测 | `-Phone` | 登录 | 否 | 中 |
| `stress/mint-stress-token-pool.ps1` | 批量 token | 写满载 | `-Count` | 多号登录 | 否 | 中 |
| `stress/backup-pre-stress.ps1` | 测前 ugb_* dump | 写压前 | `-Stamp` | 大包 handoff | 否 | 中 |
| `stress/restore-post-stress.ps1` | 测后恢复 | 写压后 **强制** | `-Stamp` | 覆盖 ugb_* | 否 | **高** |
| `ugb-server/deploy/deploy.ps1` | 真实打包上传 | 发布 | `-PackageOnly` | 生产变更 | 否 | **是** |

权威部署实现保留在 `ugb-server/deploy/`。闭环规范：`docs/workflow/android-autonomous-loop.md`。  
高并发规范：`docs/specs/high-concurrency.md` · 报告：`docs/ops/concurrency-report-2026-11-02.md`。  
本仓脚本：**PowerShell `.ps1`（Windows 本机）** + **bash `.sh`（Gitea Runner / Linux CD）**；远端辅助可为 `.sh` / `.py`。
