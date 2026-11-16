# 服务端自部署（强制）

> **用途**: 凡改 `ugb-server` 且影响线上行为，Agent **必须自动部署**，禁止等用户催  
> **适用对象**: 所有 AI Agent  
> **最后更新**: 2026-11-16  
> **状态**: 最新 · **强制**  
> **配对**: `AGENTS.md` §6.5–§7.5 · `ai-full-automation.md` · `gitea-cicd.md` · `scripts/deploy/deploy-server.{ps1,sh}` · `docs/07`

开篇三句：自部署 = 改完就发，**零请示**。有回滚、勿毁 OpenResty/生产数据，**不是**「别碰生产」。无部署不得声称后端完成。  
**双通道**：本机会话立刻 `.ps1`/`.sh`；合入 `main` 后 Gitea `pipeline-server` 再跑一遍同构 bash CD。

## 0. INDEX

| 节 | 内容 |
|---|---|
| A | 触发 |
| B | 九步（照做） |
| C | 与 Gitea Actions 的关系 |
| D | 禁止借口 |
| E | 失败 |

## A. 触发（默认进入 · 自决）

下列任一即触发，**本会话内做完，不问「要不要部署」**：

- 改 `ugb-server/internal/**`、`cmd/**`、嵌入资源、迁移，且可能改变**线上可调用行为**  
- 改 `migrations/` / bump `LatestVersion`（现网读 `embed.go`，当前 **112**）  
- 修生产缺陷 / 用户要求上线  
- **不确定是否行为变 → 视为要部署**

**可不部署**：纯注释、纯 `*_test.go` 且无生产路径变更。  
**唯一用户否决**：本回合明确「先别部署」。

## B. 九步（照做）

1. 最小改码 + 边界用例（方案自决）  
2. `scripts/build/verify-server.sh`（Linux）或 `scripts\build\verify-server.ps1`（本机）  
3. **立刻** `scripts/deploy/deploy-server.sh` 或 `deploy-server.ps1`（主线程；禁止只 `--package-only`/`-PackageOnly` 当完成）  
4. `GET https://minip.jsxzygb.com/ugb-api/ready` → **200 ready**（`ready-check.ps1` 亦可）  
5. 相关 API 冒烟（至少一条能证明本次行为）  
6. 失败 → rollback → 复验 ready → 报告（不问「要不要重试」）  
7. 更新 `PROGRESS.md`（含 release id / ready）  
8. 交付短讯：**已部署** + release 名  
9. SSH/主机不可达 → 诊断后报阻塞，不得假装完成

## C. 与 Gitea Actions 的关系

| 场景 | 行为 |
|---|---|
| Agent 本机刚改完 | **本会话**走 §B（不等 Actions） |
| 已 push / 合入 `main` 且 paths 命中 | `pipeline-server.yml` 自动 CI→CD（权威 bash） |
| Runner 挂了 | 仅用本机 `.ps1` 应急，并修 Runner |

运维细节：`docs/ops/gitea-actions.md`。触发表：`docs/00-INDEX.md` §B4a。

## D. 禁止借口

- 「标了危险所以没部署」  
- 「等用户确认再部署」 / 「要不要我部署？」  
- 「先 verify，部署下次再说」 / 「等 Gitea 跑就行」（本会话仍须交付）  
- 「只改了 server，客户端闭环完了就算完」  
- 子代理代部署（必须主线程）  
- 「不确定有没有行为影响所以没部署」（应部署）

## E. 失败

连续两次部署失败：停止盲重试，写清已排除项到 `memory/pitfalls.md`，并保留可 rollback 状态。
