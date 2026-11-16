# docs/

| 先读 | 路径 |
|---|---|
| **唯一任务导航** | [`00-INDEX.md`](./00-INDEX.md)（§0 秒跳 · §B 意图 · **§B4a Gitea CI/CD** · §C 文档全表 · §D 脚本全表 · §F 源码 · **§F6 生产机**） |
| **文件精定位** | [`FILE-LOCATOR.md`](./FILE-LOCATOR.md)（关键词 · Activity · internal · **§8 workflows** · office · **生产机 §7.4**） |
| **目录宪法（最终版）** | [`conventions/vibe-layout.md`](./conventions/vibe-layout.md) |
| 产品形态 | [`product-overview.md`](./product-overview.md) |
| 工程坐标摘要 | [`conventions/project-map.md`](./conventions/project-map.md) |

**禁止**在本目录另起第二份全局导航或总手册（`FILE-LOCATOR` 是 §F 精度层，不是第二导航）。  
纯文档改动**不**写入仓根 `PROGRESS.md`（见 `conventions/progress-ledger.md`）。

### AI 怎么跳

```
意图 → 00-INDEX §B → FILE-LOCATOR / §F / §F6 / §8(CI) → 打开目标文件
推代码会发生什么 → 00-INDEX §B4a
```

### 分层速览

| 目录 / 文件 | 用途 |
|---|---|
| `00-INDEX.md` | 任务路由（含 docs/scripts/生产机/Gitea 全链接） |
| `FILE-LOCATOR.md` | 关键词 / Activity / internal / workflows / 官网 / 生产机精定位 |
| `conventions/` | 安全、质量杠、目录、进度、路线、协作（清单 INDEX §C2） |
| `workflow/` | 零干预 · Android 闭环 · 设备环境 · 服务端自部署 · **gitea-cicd**（§C5） |
| `ops/` | 排障、代码图、容灾、凭证、并发报告、**gitea-actions**（§C5） |
| `specs/` | 功能行为规格（全表 §C3 · 含 presence-online） |
| `adr/` | 架构决定（全表 §C4 · 至 0009） |
| `05`…`14` | 领域长文（§C6） |
| `reference-index.md` | → `reference/` |

源码：INDEX [§F](./00-INDEX.md) → 细节 [`FILE-LOCATOR.md`](./FILE-LOCATOR.md)。  
生产机：INDEX [§F6](./00-INDEX.md) · FILE-LOCATOR [§7.4](./FILE-LOCATOR.md)。  
CI/CD：INDEX [§B4a](./00-INDEX.md) · FILE-LOCATOR [§8](./FILE-LOCATOR.md) · [`ops/gitea-actions.md`](./ops/gitea-actions.md)。  
iOS：[`../ugb-ios/FILE_INDEX.md`](../ugb-ios/FILE_INDEX.md)。  
官网：INDEX [§F3b](./00-INDEX.md) · `../ugb-office/`。
