# Gitea CI/CD 工作流章程

> **用途**: 定义 monorepo 自动验证与自动部署规则（Android / 官网 / 管理端 / 后端）  
> **适用对象**: 开发 / Agent  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高  
> **配对**: 运维 `docs/ops/gitea-actions.md` · 任务表 `docs/00-INDEX.md` §B4a · 文件表 `docs/FILE-LOCATOR.md` §8

## 1. 范围

| 包含 | 不包含 |
|---|---|
| `ugb-server` / `ugb-admin` / `ugb-office` / `ugb-android` | `ugb-ios`（无 workflow） |

## 2. 触发（策略 2A）

| 事件 | CI | CD |
|---|---|---|
| PR | 对应 paths 的 pipeline `ci` + `ci-security` | **否** |
| push `main` + paths | `ci` | `ci` 成功后自动 `deploy` |
| `workflow_dispatch` | 是 | 是（`main`） |

路径过滤见各 `.gitea/workflows/pipeline-*.yml`；docs-only 变更通常只触发 `ci-security`。

## 3. 门禁最低标准

| 模块 | 必须 |
|---|---|
| security | `secret-scan.sh` · `validate-workflows.sh` · 大二进制拦截 |
| server | vet / test / build 三入口 · migration embed · Docker 镜像门禁（有 sock 时） |
| admin / office | `npm-cn.sh` + `npm ci` + lint + build；admin 断言 `base='/ugb-admin/'`；audit 默认告警（`UGB_NPM_AUDIT_STRICT=1` 才硬失败） |
| android | SDK · `assembleDebug` · unit test · `assembleReleaseValidation`（无正式 jks）；daemon JDK **17** |

## 4. 部署后冒烟

| 模块 | 检查 |
|---|---|
| server | `https://minip.jsxzygb.com/ugb-api/ready`；**滚动摘流升级**（`ugb_deploy.sh`）；失败滚动 `--rollback` |
| admin | `/ugb-admin/` 200/304 |
| office | `/` 200/304；rsync exclude `ugb-admin/` `download/` `404.html` |
| android | `/download/GemorinIM-android-latest.apk` 200/206 且体积合理 |

## 5. 安全红线

1. 禁止提交私钥 / jks / `.env` / `keystore.properties`  
2. Secret 仅 `${{ secrets.* }}`；禁止日志打印  
3. server 打包 allowlist 排除 certs / `.env`  
4. CD `trap` 清理临时密钥 / keystore（`lib/ssh.sh` 可叠加 EXIT hook）  
5. Android 正式签名只在 CD Secrets 注入，PR CI 不用正式 jks

## 6. 与本机自部署关系

- Agent 本机改后端行为：仍按 `server-autodeploy.md` **本会话**发布  
- 合入 `main` 后 Gitea 再跑同构 bash CD  
- Runner 故障：本机 `.ps1` 应急 + 报修 Runner  

## 7. 中国大陆 Runner 注意

| 项 | 做法 |
|---|---|
| Docker Hub | 宿主机 `registry-mirrors` + 优先 IPv4（见 `gitea-actions.md` §6.1） |
| Go modules | `GOPROXY=https://goproxy.cn,direct` |
| npm | `scripts/ci/npm-cn.sh` → npmmirror |
| Gradle | Aliyun repos（settings）+ Tencent wrapper 发行版 |
