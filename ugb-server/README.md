# ugb-server · 服务端

> **用途**: 后端状态、技术栈、结构、部署与验证  
> **适用对象**: 改 API / 运维部署的 AI / 开发  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（Go ← `go.mod`；schema ← `migrations/embed.go`；CD ← `scripts/deploy/deploy-server.sh`）

开篇三句：Go API 为 App **唯一**后端；MySQL `yougeban` 由 Go 全权（原 Nest 已下线）。密钥在 `.env` 与 `certs/`。导航 `docs/00-INDEX.md`；设计 `docs/07`；容灾 `docs/ops/disaster-recovery.md`；自动发布 `docs/ops/gitea-actions.md`。

**Java 后端上手（不会 Go 也行）**：先读 [`docs/JAVA-ONBOARDING.md`](docs/JAVA-ONBOARDING.md)；排错/全局搜索用 [`docs/SEARCH-INDEX.md`](docs/SEARCH-INDEX.md)（搜 `LOC:` / `搜:` / `ERR:` / `API:`）。包注释另有 `【路由】【入口】【表】【排查】`。

## 1. 当前状态

以仓根 `PROGRESS.md` 为准：主体模块 DONE；mall/pay PARTIAL。  
迁移：`LatestVersion=112`（`migrations/embed.go`；`MinMigrationVersion=73` · `MinRuntimeVersion=74` · `MaxRuntimeVersion=112`）。  
短讯：`ugb-server/AGENTS.md`。

## 2. 技术栈

| 项 | 值 |
|---|---|
| module | `github.com/yougeban/ugb-server` |
| Go | **1.26.10**（`go.mod`） |
| HTTP | Gin |
| 数据 | MySQL + Redis |
| 迁移 | embed `migrations/*.up.sql`；常量 `migrations/embed.go` |
| 部署 | Docker 双副本 + lb；本机 `deploy-server.ps1` · Runner **`deploy-server.sh`** |

## 3. 目录

```
ugb-server/
  cmd/server/          # 入口
  cmd/migrate/         # 迁移校验
  internal/            # 业务域（全表见 docs/FILE-LOCATOR.md §4）
  migrations/          # SQL + embed.go（LatestVersion）
  deploy/              # Dockerfile、compose、deploy.ps1、ugb_deploy.sh、nginx
  certs/wechat/        # 支付证书（灾备；永不进 Git 真值）
  .env                 # 运行时秘密（灾备）
  assets/
```

高频包：`auth` `user` `party` `chat` `im` `trend` `wallet` `vip` `mall` `pay` `admin` `presence` `guandan` `matchmaking` `office` `pool` `minigame` …

## 4. 本地验证

```powershell
powershell -File .\scripts\build\verify-server.ps1
# CI / Linux 权威：
bash scripts/build/verify-server.sh
```

完整跑服务需 MySQL/Redis + `.env`（键名见 `.env.example`）。  
公网探活：`powershell -File .\scripts\diagnose\ready-check.ps1` → `GET /ugb-api/ready`。

## 5. 部署（行为变更 · 强制自部署）

规范：`docs/workflow/server-autodeploy.md` · `docs/workflow/ai-full-automation.md` · `AGENTS.md` §6.5 / §7.5。  
改 API/过滤/鉴权/迁移等线上行为后：**本会话** verify → deploy → `/ready`；**不问**「要不要部署」。

```powershell
powershell -File .\scripts\build\verify-server.ps1
powershell -File .\scripts\deploy\deploy-server.ps1
# 仅打包（不算交付）：
powershell -File .\scripts\deploy\deploy-server.ps1 -PackageOnly
```

```bash
# Gitea Actions / Linux（权威 CD）
bash scripts/build/verify-server.sh
bash scripts/deploy/deploy-server.sh
```

| 通道 | 何时 |
|---|---|
| 本机 `.ps1` | Agent 本会话刚改完行为 |
| Gitea `pipeline-server.yml` | 合入 `main` 且 paths 命中 → CI 绿后自动 CD |
| 失败 | 脚本尝试 `ugb_deploy.sh --rollback`（同样滚动）→ 复验 ready |
| 零停机 | 双副本逐台：摘 upstream → 排水 → 单副本重建 → 回挂；见 `deploy/ugb_deploy.sh` `roll_to_image` |

默认 SSH：`shanghai_cvm_ugb.pem` / `id_ed25519_1panel` → `root@124.220.198.219`。  
换机：`server-handoff/MANIFEST.txt` + `docs/ops/disaster-recovery.md`。

## 6. 与客户端边界

- 路径前缀经 OpenResty `/ugb-api/`。  
- 新能力优先 `/api/ugb/...`；稳定旧路径保持。  
- 新表优先 `ugb_*`；历史表变更走迁移（`docs/08`）。  
- 改授权同步 `docs/13a`。  
- 字段权威：`ApiService.kt` + 对应 handler。

## 7. 坑

禁止降 schema/auth/asset/client/chat floor；安全剩余项 `docs/13` R01–R15。  
CI 中国大陆：`GOPROXY=goproxy.cn`；Docker Hub 须宿主机 registry-mirrors（见 `docs/ops/gitea-actions.md` §6.1）。
