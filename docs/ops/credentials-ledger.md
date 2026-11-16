# 凭证台账（无明文）

> **用途**: 登记密钥/配置**存放位置**与用途；**禁止在本文抄写密钥值**  
> **适用对象**: 换机、轮换、审计  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（对照 Gitea Secrets + 本机离线备份路径）

开篇三句：**真实密钥不进 Git**。仓库只跟踪 `*.example` 与路径说明。真值只在本机离线备份 + 生产服务器 + **Gitea Actions Secrets**（见 `docs/ops/gitea-actions.md`）。导航：`docs/00-INDEX.md` §B6。

## 0. INDEX

| 节 | 内容 |
|---|---|
| §1 | 服务端环境与支付 |
| §2 | TLS / 站点 |
| §3 | 客户端本地 |
| §4 | 不在仓内但部署需要 |
| §5 | 轮换原则 |

## 1. 服务端环境与支付

| 路径 | 是什么 | 用在哪 | 是否进仓 |
|---|---|---|---|
| `ugb-server/.env` | 主运行时环境变量 | 进程 / 容器 | **否**（本机 + `/opt/200gb-ssd/ugb-server/.env`） |
| `ugb-server/.env.example` | 键名模板 | 对照键名 | **是** |
| `server-handoff/ugb-server-runtime/.env` | 换机用 env 快照 | 恢复 `/opt/200gb-ssd/ugb-server` | **否** |
| `server-handoff/ugb-server-runtime/.env.example` | 换机模板 | 对照 | **是** |
| `ugb-server/certs/wechat/*.pem` | 微信商户证书/私钥/公钥 | 支付 | **否**（本机 + 服务器挂载） |
| `server-handoff/ugb-server-runtime/certs/wechat/*` | 同上换机副本 | 换机恢复 | **否** |
| `server-handoff/opt/yinsheng-*` | 银盛相关证书存量 | 历史灾备 | **否** |

`.env` 关键键名（值勿抄）：见 `ugb-server/.env.example`。

## 2. TLS / 站点

| 路径 | 是什么 | 用在哪 | 是否进仓 |
|---|---|---|---|
| `server-handoff/site-minip/ssl/*.pem` | 站点证书链 / 私钥 | OpenResty | **否** |
| `server-handoff/site-minip/` 代理 conf | `ugb-api` 反代 | 生产灾备结构 | conf 可进仓；证书否 |
| `ugb-server/deploy/ugb-api.conf` | 部署携带的代理 conf | 发布流程 | **是** |

## 3. 客户端本地

| 路径 | 是什么 | 用在哪 | 是否进仓 |
|---|---|---|---|
| `ugb-android/local.properties` | `sdk.dir` | Gradle | **否** |
| `ugb-android/app/ugb-release.jks` | 正式签名库 | `assembleRelease` | **否** |
| `ugb-android/keystore.properties` | 签名密码与 alias | signingConfigs | **否** |

## 4. 不在仓内但部署需要

| 项 | 说明 |
|---|---|
| `%USERPROFILE%\.ssh\shanghai_cvm_ugb.pem` | 现网生产 SSH（`deploy.ps1` 优先候选）；**勿进 Git** |
| `%USERPROFILE%\.ssh\id_ed25519_1panel` | 历史候选密钥（若生产未授权则不可用） |
| 目标主机 | `root@124.220.198.219`（以 `deploy.ps1` 为准） |
| 本机离线备份 | `C:\Users\17786\ugb-local-secrets-backup-20261102\`（仓外；含 `.env` / 证书 / jks） |
| 生产服务器 | `/opt/200gb-ssd/ugb-server/.env`、`certs/wechat`、站点 ssl |
| Gitea Secret `PROD_SSH_PRIVATE_KEY` | Actions CD 注入；仓库 Settings → Secrets |
| Runner 主机 `/etc/ugb-ci/prod_deploy_key` | `192.168.1.111` 上 `chmod 600` 备份；只读挂载给 runner |
| Gitea Secrets `ANDROID_*` | 正式包签名（jks base64 + 密码）；仅 Actions |

**拍板**：业务密钥与证书 **本机离线备份 + 服务器 + Gitea Secrets**；Git 只留模板。SSH 私钥不得提交仓库。

## 5. 轮换原则

1. 轮换后同步：**本机离线备份** + **服务器挂载路径**；不要把真值推回 Git。  
2. 文档与聊天**禁止**粘贴新秘密值；只更新本表日期/备注。  
3. 微信支付证书路径与服务器 `.env` 中 `UGB_WECHAT_PAY_*_PATH` 保持一致。  
