# ugb-server · 服务端

> **用途**: 后端状态、技术栈、结构、部署与验证  
> **适用对象**: 改 API / 运维部署的 AI / 开发  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高（Go 版本来自 `go.mod`；部署来自 `deploy/deploy.ps1`）

开篇三句：Go API 为 App 唯一自建后端；共享 MySQL 但禁改 Nest 表 / yougeban-api。密钥在 `.env` 与 `certs/`。导航 `docs/00-INDEX.md`；设计 `docs/07-go-backend-design.md`；容灾 `docs/ops/disaster-recovery.md`。

## 1. 当前状态

以 `PROGRESS.md` 为准：主体模块 DONE；mall/pay PARTIAL；迁移 `LatestVersion=77`。  
短讯：`ugb-server/AGENTS.md`。

## 2. 技术栈

| 项 | 值 |
|---|---|
| module | `github.com/yougeban/ugb-server` |
| Go | 1.26.10 |
| HTTP | Gin（见 go.mod 依赖） |
| 数据 | MySQL + Redis |
| 迁移 | embed 在 `migrations/`；常量在 `migrations/embed.go` |
| 部署 | Docker；脚本 `deploy/deploy.ps1` |

## 3. 目录

```
ugb-server/
  cmd/server/          # 入口
  internal/            # 业务域
  migrations/          # SQL + embed.go
  deploy/              # Dockerfile、compose、deploy.ps1、ugb_deploy.sh
  certs/wechat/        # 支付证书（灾备）
  .env                 # 运行时秘密（灾备）
  assets/
```

## 4. 本地验证

```powershell
powershell -File .\scripts\build\verify-server.ps1
```

完整跑服务还需本机或服务器上的 MySQL/Redis，并用 `.env` 配置（键名见 `.env.example`）。  
公网探活：`powershell -File .\scripts\diagnose\ready-check.ps1`。

## 5. 部署（行为变更 · 强制自部署）

规范：`docs/workflow/server-autodeploy.md` · `docs/workflow/ai-full-automation.md` · `AGENTS.md` §6.5 / §7.5。  
改 API/过滤/鉴权等线上行为后：**本会话** verify → deploy → `/ready`；**不问**「要不要部署」。

```powershell
powershell -File .\scripts\build\verify-server.ps1
powershell -File .\scripts\deploy\deploy-server.ps1
# 仅打包（不算交付）：
powershell -File .\scripts\deploy\deploy-server.ps1 -PackageOnly
```

默认 SSH：`%USERPROFILE%\.ssh\id_ed25519_1panel` → `root@124.220.198.219`（见 `deploy.ps1`）。  
换机：`server-handoff/MANIFEST.txt` + `docs/ops/disaster-recovery.md`。

## 6. 与客户端边界

- 路径前缀经 OpenResty `/ugb-api/`。  
- 新能力优先 `/api/ugb/...` 或同构旧 Nest。  
- 动库只加 `ugb_*`（`docs/08`）。  
- 改授权同步 `docs/13a`。

## 7. 坑

禁止降 schema/auth/asset/client/chat floor；安全剩余项 `docs/13` R01–R15。
