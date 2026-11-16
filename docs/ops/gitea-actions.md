# Gitea Actions / CI·CD 运维手册

> **用途**: 内网 Gitea Actions、Runner、Secrets、自动部署与密钥红线  
> **适用对象**: 运维 / Agent 发布  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（与现网 Runner / 生产路径对齐 · schema **112** · Go **1.26.10**）

开篇三句：Actions 跑在内网 Gitea（`192.168.1.111` / `git.zgugb.com:3001`）。  
**密钥永不进 Git**；CD 用 Repo Secrets + Runner 主机 `/etc/ugb-ci`。  
本机 `.ps1` 仍可应急；Linux bash 为 Runner 权威路径。

## 1. 拓扑

| 角色 | 地址 / 路径 |
|---|---|
| Gitea | `http://git.zgugb.com:3001` · 机 `192.168.1.111` · 容器 `gitea` |
| act_runner | 容器 `gitea-runner` · labels `ugb-linux` / `ubuntu-latest` |
| 配置 | `/www/docker/gitea-runner/{docker-compose.yml,config.yaml,.env}` |
| 生产 | `root@124.220.198.219` |
| 仓 | `UGB/ugb-android`（monorepo） |

```text
开发机 push/PR → Gitea → act_runner(job 容器)
                          ├─ CI 门禁
                          └─ main + paths → SSH(secret) → 生产部署 + 冒烟
```

## 2. 工作流清单

| 文件 | 作用 |
|---|---|
| `.gitea/workflows/ci-security.yml` | 密钥 / 大文件扫描（必跑） |
| `.gitea/workflows/pipeline-server.yml` | ugb-server CI → main 自动 CD |
| `.gitea/workflows/pipeline-admin.yml` | ugb-admin CI → CD |
| `.gitea/workflows/pipeline-office.yml` | ugb-office CI → CD |
| `.gitea/workflows/pipeline-android.yml` | Android CI → 正式 APK CD |

策略 **2A**：`main` 合入且 `paths` 命中 → `ci` 成功后自动 `deploy`。  
PR 只跑 `ci`，永不部署。所有 pipeline 支持 `workflow_dispatch` 手工重跑。

## 3. Secrets / Variables（禁止明文进仓）

| 名 | 类型 | 用途 |
|---|---|---|
| `PROD_SSH_PRIVATE_KEY` | Secret | 生产 SSH（现网为 `shanghai_cvm_ugb.pem` 材料） |
| `PROD_SSH_HOST` | Variable | 默认 `124.220.198.219` |
| `PROD_SSH_USER` | Variable | 默认 `root` |
| `ANDROID_KEYSTORE_BASE64` | Secret | `ugb-release.jks` 的 base64 |
| `ANDROID_STORE_PASSWORD` | Secret | keystore 密码 |
| `ANDROID_KEY_PASSWORD` | Secret | key 密码 |
| `ANDROID_KEY_ALIAS` | Secret | 默认 `ugb` |

Runner 主机备份（仅 root / CI 可读）：

| 路径 | 说明 |
|---|---|
| `/etc/ugb-ci/prod_deploy_key` | 生产私钥副本，`chmod 600`；compose 只读挂载进 runner |

**永不上传到仓库**：`.env`、微信证书、站点 TLS、jks、`keystore.properties`、SSH 私钥。

生产 `.env` / `certs` **只存在于生产机**；`deploy-server` 打包 allowlist 已排除。

## 4. 脚本入口

| 脚本 | 用途 |
|---|---|
| `scripts/build/verify-*.sh` | CI 门禁 |
| `scripts/deploy/deploy-server.sh` | 后端发布（失败可 rollback） |
| `scripts/deploy/deploy-admin.sh` | 管理端静态 |
| `scripts/deploy/deploy-office.sh` | 官网静态（保留 admin/download） |
| `scripts/deploy/deploy-android-apk.sh` | 正式 APK → `/download/GemorinIM-android-latest.apk` |
| `scripts/ci/secret-scan.sh` | 密钥扫描 |
| `scripts/ci/validate-workflows.sh` | workflow 契约静态检查 |
| `scripts/ci/npm-cn.sh` | 国内 npm（npmmirror）+ `npm ci` 重试 |
| `scripts/ci/setup-android-sdk.sh` · `setup-gradle-mirrors.sh` | Android CI |
| `scripts/ci/install-go.sh` · `install-node22.sh` | CI 工具链 |
| `scripts/deploy/lib/ssh.sh` · `lib/smoke.sh` | CD SSH / 冒烟（可叠加 EXIT hook） |
| `scripts/deploy/*.ps1` | Windows 本机应急（同构目标） |

## 5. 分支保护建议

- `main`：启用状态检查，至少要求 **`secret-scan`**
- 模块 pipeline 按 paths 触发；合入前确认对应 PR check 为绿
- 禁止把 Secrets 写进 workflow 源码或 `echo` 到日志

## 6. Runner 维护

```bash
# 本机
ssh root@192.168.1.111

docker logs gitea-runner --tail 100
cd /www/docker/gitea-runner && docker compose ps
# 验证生产
ssh -i /etc/ugb-ci/prod_deploy_key root@124.220.198.219 'hostname'
```

`app.ini` 需 `[actions] ENABLED = true`（已启用）。

### 6.1 内网镜像与代理（中国大陆）

| 用途 | 配置 |
|---|---|
| Docker Hub | 宿主机 `/etc/docker/daemon.json` → `registry-mirrors`（腾讯云 / DaoCloud 等）；`gai.conf` 优先 IPv4 |
| Go modules | `GOPROXY=https://goproxy.cn,direct`（`verify-server.sh` / `Dockerfile.ugb`） |
| npm | **`scripts/ci/npm-cn.sh`** → npmmirror + `npm ci` 重试；Node 安装走国内源 |
| Gradle / Maven | settings Aliyun repos + `scripts/ci/setup-gradle-mirrors.sh`（Tencent Gradle 发行版） |
| Android JDK | `gradle/gradle-daemon-jvm.properties` 固定 `toolchainVersion=17`；禁止 foojay 拉 GitHub Temurin 25 |

CI 镜像门禁需能拉 `golang:1.26.10-alpine` / `alpine:3.22.6`；拉不动时先在 Runner 宿主机 `docker pull` 预热。

Server CD 使用 **逐台滚动**（摘 upstream → 排水 → 单副本重建 → 回挂）；冒烟失败会自动 `ugb_deploy.sh --rollback`（同样滚动）。详见 `docs/07` §7.1 · `ugb_deploy.sh` `roll_to_image`。

## 7. 轮换

1. 生成新 SSH 密钥并写入生产 `authorized_keys`
2. 更新 Gitea Secret `PROD_SSH_PRIVATE_KEY` + `/etc/ugb-ci/prod_deploy_key`
3. 删除旧密钥；**不要**把新密钥提交 Git
4. Android 签名轮换极少做（换包名指纹）；若必须，同步 Secrets 与本机离线备份

## 8. 故障

| 症状 | 处理 |
|---|---|
| Runner declare 失败 | 看 Gitea 是否起来；`GITEA_INSTANCE_URL`；重启 `gitea`/`gitea-runner` |
| CD SSH 失败 | Secret 是否更新；host key；生产 `authorized_keys` |
| Server CD 失败 | 远端 `ugb_deploy.sh` 日志；脚本会尝试 `--rollback` |
| Office 盖掉 admin | 确认走 `deploy-office.sh`（rsync exclude） |
| APK 404 | `download/` 目录与 `ugb-apk-download.conf` |

本机应急：

```powershell
powershell -File .\scripts\deploy\deploy-server.ps1
powershell -File .\scripts\deploy\deploy-admin.ps1
powershell -File .\scripts\deploy\deploy-office.ps1
```
