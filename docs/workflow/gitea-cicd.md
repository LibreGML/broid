# Gitea CI/CD 工作流章程

> **用途**: 定义 monorepo 自动验证与自动部署规则（Android / 官网 / 管理端 / 后端）  
> **适用对象**: 开发 / Agent  
> **最后更新**: 2026-11-15  
> **状态**: 最新  
> **可信度**: 高  
> **配对**: 运维细节 `docs/ops/gitea-actions.md`；后端自部署 `docs/workflow/server-autodeploy.md`

## 1. 范围

| 包含 | 不包含 |
|---|---|
| `ugb-server` / `ugb-admin` / `ugb-office` / `ugb-android` | `ugb-ios`（暂缓） |

## 2. 触发

| 事件 | CI | CD |
|---|---|---|
| PR | 对应 paths 的 pipeline `ci` + `ci-security` | 否 |
| push `main` + paths | `ci` | `ci` 成功后自动 `deploy`（策略 2A） |
| `workflow_dispatch` | 是 | 是（main） |

## 3. 门禁最低标准

| 模块 | 必须 |
|---|---|
| server | gofmt / mod tidy / vet / test / build；尽量 Docker 镜像门禁；migration embed 一致 |
| admin / office | `npm ci` + lint + build；admin `base='/ugb-admin/'` |
| android | `assembleDebug` + `assembleReleaseValidation` + unit test |
| 全仓 | `scripts/ci/secret-scan.sh` |

## 4. 部署后冒烟

| 模块 | 检查 |
|---|---|
| server | `https://minip.jsxzygb.com/ugb-api/ready`；失败 rollback |
| admin | `https://minip.jsxzygb.com/ugb-admin/` 200/304 |
| office | `https://minip.jsxzygb.com/` 200/304；不删 `ugb-admin`/`download` |
| android | `https://minip.jsxzygb.com/download/GemorinIM-android-latest.apk` 可下载 |

## 5. 安全红线

1. 禁止把私钥 / jks / `.env` / `keystore.properties` 提交入库  
2. Secret 仅 `${{ secrets.* }}` 注入；禁止日志打印  
3. 打包 allowlist 排除 certs / `.env`  
4. CD 任务结束清理临时密钥文件（`trap`）

## 6. 与本机自部署关系

- Agent 本机改后端行为：仍可按 `server-autodeploy.md` 用 `.ps1` 立即发布  
- 合入 `main` 后 Gitea 会再跑一遍同构 bash CD（幂等 / 以现网脚本为准）  
- Runner 故障时：只用本机 `.ps1` 应急，并报修 Runner
