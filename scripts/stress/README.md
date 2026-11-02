# scripts/stress

生产压测闸门与阶梯剧本（PowerShell 5.1）。

| 脚本 | 用途 |
|---|---|
| `backup-pre-stress.ps1` | 测前快照（ugb_* dump 台账 + release + redis 前缀） |
| `restore-post-stress.ps1` | 测后恢复 + ready 冒烟 |
| `run-ladder.ps1` | S0–S2 阶梯加压 + 熔断（Runspace，单机 ≤200 burst） |
| `install-remote-tools.ps1` | 远端安装 vegeta + k6 |
| `run-conn-ladder.ps1` | **vegeta/k6 1k→5k→10k 长连接**（默认 loopback） |
| `run-write-load.ps1` | **业务写满载**（like/social-read/room-visit）+ backup/restore |
| `mint-stress-token.ps1` | 压测池短信登录取 Bearer |
| `acceptance.md` | L1/L2/L3 门槛摘要（权威见 `docs/specs/high-concurrency.md`） |

大包落在 `server-handoff/stress/<stamp>/`（sql/rdb gitignore）。
