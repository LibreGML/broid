---
name: server-deploy
description: >
  UGB 服务端自部署。改 ugb-server 且影响线上行为时强制：verify-server →
  deploy-server.ps1/.sh → /ready 冒烟。禁止等用户催、禁止问「要不要部署」。
  正文与 docs/workflow/server-autodeploy.md 同源；总章程 ai-full-automation.md。
---

# SKILL — 服务端自部署

## 强制阅读

`@docs/workflow/server-autodeploy.md` · `@docs/workflow/ai-full-automation.md` · `@docs/07-go-backend-design.md` §7–§8 · `AGENTS.md` §6.5 / §7.5 · `@docs/ops/gitea-actions.md`

## 步骤（照做 · 零请示）

1. 本机：`powershell -NoProfile -File scripts\build\verify-server.ps1`  
   Linux/CI：`bash scripts/build/verify-server.sh`  
2. 本机：`powershell -NoProfile -File scripts\deploy\deploy-server.ps1`  
   Linux/Actions 权威：`bash scripts/deploy/deploy-server.sh`  
3. Ready：`scripts\diagnose\ready-check.ps1` 或公网 `/ugb-api/ready`  
4. 相关 API 冒烟；失败 rollback  
5. 更新 `PROGRESS.md`（含 release id）

不确定是否行为变 → **直接部署**。  
合入 `main` 后 `pipeline-server.yml` 会再跑同构 CD；**不能**用「等 Actions」代替本会话交付。

## 禁止

- 问「要不要部署？」  
- 把有回滚的生产操作理解成「别部署」  
- 只 `-PackageOnly` / `--package-only` 当完成  
- 等用户说「部署」才执行  
- 子代理执行生产部署  
