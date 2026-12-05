# 双副本故障演练（ugb-api + ugb-api-2）

> **用途**: 在隔离环境验证单副本异常 / 切换前失败 / 迁移后失败 / 恢复四个场景
> **脚本**: `scripts/deploy/drill-dual-replica.sh`（默认 dry-run，`--execute` 才真的停容器）
> **状态**: 隔离环境演练；**禁止在生产跑**

## 1. 为什么需要

生产是双副本 `ugb-api` + `ugb-api-2` + nginx lb（见 `docs/ops/concurrency-report-2026-11-02.md`）。
「一个副本挂了另一个顶上」「切换前就失败」「迁移后失败」这三种情况的真实表现从未被
验证过，只靠 nginx 配置与直觉。演练把这些情况变成可重复、有判据的四个场景，
且只在隔离环境执行，避免为了验证容灾反而制造生产故障。

## 2. 前置条件

| 项 | 要求 |
|---|---|
| 环境 | 隔离环境（与生产同拓扑：两副本 + lb + 独立 MySQL/Redis） |
| `DRILL_BASE_URL` | 隔离环境的 `.../ugb-api`；脚本拒绝 `minip.jsxzygb.com` |
| `UGB_REPLICA_A` / `UGB_REPLICA_B` | 隔离环境副本容器名（默认 `ugb-api` / `ugb-api-2`，按实际改） |
| `DRILL_POST_MIGRATION_CMD` | 场景 C 需要的「迁移后异常版本」构建/切换命令；不给则 C 记为 SKIP |
| 权限 | 只对隔离环境的 docker 有权限；不需要也不需要给生产凭据 |

## 3. 四个场景与判据

| 场景 | 操作 | 期望 | 失败判据 |
|---|---|---|---|
| A 单副本异常 | 停 A | `/ready` 200，请求由 B 承接 | ready 非 200 |
| B 切换前失败 | A 已停，再停 B | `/ready` 非 200（明确失败） | 两副本都停仍 200（流量打到别处） |
| C 迁移后失败 | 起「迁移已跑、业务异常」版本 | ready 非 200 或 5xx 明确报错 | 异常版本仍 200 |
| D 恢复 | 两副本重启回正常版本 | `/ready` 恢复 200 | 2 分钟内未恢复 |

## 4. 跑法

```bash
# 先 dry-run 看完整步骤（不动容器）
DRILL_BASE_URL=https://<隔离环境>/ugb-api \
UGB_REPLICA_A=<隔离副本A> UGB_REPLICA_B=<隔离副本B> \
bash scripts/deploy/drill-dual-replica.sh

# 隔离环境确认后执行；证据写到 evidence/<日期>/ops/dual-replica-drill/
... bash scripts/deploy/drill-dual-replica.sh --execute
```

证据目录被 `.gitignore` 忽略（`evidence/**`），只保留 `drill.log` 与每次 ready 响应。

## 5. 恢复与回滚

演练结束必须执行场景 D；若 D 未恢复：

1. 按 `docs/ops/disaster-recovery.md` 起备用副本；
2. 用 `.last-good-image` 回滚镜像（清理脚本已保留该镜像，见 `scripts/deploy/prune_disk.sh`）；
3. 演练结论写入 `evidence/<日期>/ops/dual-replica-drill/`，并在交接区注明未通过场景。

## 6. 禁止

- 禁止把 `DRILL_BASE_URL` 指向生产域名（脚本会直接拒绝）；
- 禁止用生产容器名跑 `--execute`；
- 禁止把隔离环境的演练结论直接当成生产容灾已达标：生产仍需按发布流程单独演练。
