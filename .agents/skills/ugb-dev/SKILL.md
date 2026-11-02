---
name: ugb-dev
description: UGB 功能增删 / UI / 接口改动的标准作业。编码前加载；与 AGENTS.md、PROGRESS.md、docs/specs 配合。
---

# SKILL — UGB 标准作业

> **ROLE**: 接到「做功能 / 改 UI / 写接口」时的强制流程  
> **READ_WHEN**: 开始编码前  
> **FACT_CHECK**: 2026-10-23  
> **配对**: `AGENTS.md` + `PROGRESS.md` + 相关 `docs/specs/`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 输入门槛 |
| §2 | 流程 |
| §3 | 客户端清单 |
| §4 | 后端清单 |
| §5 | 收口 |

## 1. 输入门槛

编码前必须已读：

1. `docs/00-INDEX.md` §B（找对文档）  
2. `AGENTS.md`（§5 NEVER、**§6.5 零干预**、§7 / §7.5、§11、§10）  
3. `docs/workflow/ai-full-automation.md`（自决/自部署，禁止请示）  
4. `docs/conventions/ai-quality-bar.md`（健壮/架构/性能；**图片四角必圆角**）  
5. `PROGRESS.md` 交接区 + §SNAPSHOT + §NEXT  
6. `docs/specs/<feature>.md`（缺失则先补行为草稿再改；**字段以源码为准**）  
7. 专题：商城→`docs/12`；IM→`docs/05`+ADR 0006；库表→`docs/08`；安全→`docs/13`  

商城任务**只**按 `docs/12`。客户端可见 → `android-verify`；后端行为 → `server-deploy`。

## 2. 流程

```
INDEX §B → 对齐 NEXT → 读/补 spec →（方案自决，不问卷）→ 最小增量 → 改代码
→ 客户端：§7 闭环（截图）
→ 后端行为变：§7.5 自部署（verify → deploy → /ready；不问要不要部署）
→ 双端：同一会话两边做完
→ 更新 PROGRESS（仅代码/功能；禁记文档）
```

增量原则：一个可构建、可验证的切片；禁止「整模块写完再测」。  
禁止：「请确认方案」「要不要部署/装机」。

## 3. 客户端清单

| 步 | 动作 |
|---|---|
| 1 | 定位 `feature/<域>/`；复用 `UgbDialog`/`UgbTip`；对照质量杠 §4 架构 |
| 2 | 网络走 `ApiService`；大 ID 用 String；防重复点击/生命周期（质量杠 §2） |
| 3 | **图片四角圆角**；**返回**用 `style/Widget.Ugb.BackButton` 或 `include_ugb_back_button`（`ic_about_back`、**禁止圆底**；质量杠 §5.5） |
| 4 | TIM：SDK 已登录再发消息（防 6014） |
| 5 | **必须**走 `android-verify` 闭环；截图目视圆角 + 标准返回 |

缺图：生成完整素材或复用现有 res；禁截图裁剪当图标。

## 4. 后端清单

| 步 | 动作 |
|---|---|
| 1 | 路由挂正确 Group；鉴权 `RequireAuth` / 回调验签（质量杠 §2.2） |
| 2 | 幂等/事务：支付、库存、麦位等禁无保护读改写 |
| 3 | 动库：只加 `ugb_*`；先读 `docs/08`；迁移 bump `LatestVersion` |
| 4 | `scripts\build\verify-server.ps1` |
| 5 | **行为变更：立刻** `scripts\deploy\deploy-server.ps1`（§7.5；主线程；禁等用户催） |
| 6 | 生产 `GET /ready` + 相关 API 冒烟；`PROGRESS` 写 release id |

## 5. 收口

- [ ] 构建绿 + 质量杠 §6 自检  
- [ ] 客户端：闭环截图（含圆角）/ 后端：**已自部署** + `/ready` 冒烟  
- [ ] **零干预**：全程未用提问代替执行（`ai-full-automation.md`）  
- [ ] 有代码/功能 → 已更新 `PROGRESS.md`（纯文档会话跳过）  
- [ ] 能力边界变则更新 specs / 领域文档（specs 更新**不**单独进 PROGRESS）  
- [ ] 无密钥进文档  

失败：缩小范围修绿；连续两次同类失败停止盲试并记录已排除原因到 `memory/pitfalls.md`。
