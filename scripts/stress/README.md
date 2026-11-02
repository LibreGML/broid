# scripts/stress

生产压测闸门与阶梯剧本（PowerShell 5.1）。

| 脚本 | 用途 |
|---|---|
| `backup-pre-stress.ps1` | 测前快照（ugb_* dump 台账 + release + redis 前缀） |
| `restore-post-stress.ps1` | 测后恢复 + ready 冒烟 |
| `run-ladder.ps1` | S0–S5 阶梯加压 + 熔断 |
| `acceptance.md` | L1/L2/L3 门槛摘要（权威见 `docs/specs/high-concurrency.md`） |

大包落在 `server-handoff/stress/<stamp>/`（sql/rdb gitignore）。
