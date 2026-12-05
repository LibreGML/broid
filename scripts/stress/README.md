# scripts/stress

压测闸门与阶梯剧本（PowerShell 5.1）。

| 脚本 | 用途 |
|---|---|
| `stress-policy.ps1` | **唯一策略**：允许压测的表清单、资金表模式、清理条件、专用账号、隔离库前缀 |
| `stress-accounts.txt` | 压测专用手机号（白名单；不碰既有真实账号） |
| `backup-pre-stress.ps1` | 测前快照：只 dump 清单表 + CHECKSUM 基线 + release/schema（生产只读） |
| `restore-post-stress.ps1` | 测后恢复：只进隔离库、只重放清单表、遇资金表拒绝、按账号清理、本轮 Redis 前缀 |
| `run-ladder.ps1` | S0–S2 阶梯加压 + 熔断（Runspace，单机 ≤200 burst） |
| `install-remote-tools.ps1` | 远端安装 vegeta + k6 |
| `run-conn-ladder.ps1` | **vegeta/k6 1k→5k→10k 长连接**（默认 loopback） |
| `run-write-load.ps1` | **业务写满载**（like/social-read/room-visit）+ backup/restore，要求隔离基址与隔离库 |
| `mint-stress-token.ps1` | 压测池短信登录取 Bearer（**只读隔离短信配置 + 白名单账号**；token 落 `server-handoff/stress/tokens/`） |
| `mint-stress-token-pool.ps1` | 批量铸造压测池 Bearer（同上，号码来自白名单） |
| `acceptance.md` | L1/L2/L3 门槛摘要（权威见 `docs/specs/high-concurrency.md`） |

大包落在 `server-handoff/stress/<stamp>/`（sql/rdb gitignore）；Bearer 在 `server-handoff/stress/tokens/`（不入仓），
证据目录只留摘要（sha256 前 12 位 + 长度 + 状态码/字节数）。

**隔离要求**：`UGB_STRESS_BASE_URL` 指向隔离环境；`-IsolatedDb` 必须带 `ugb_stress_` / `ugb_auth_test_` 前缀；
`stress-policy.ps1` 的清单表只含压测真正会写的 5 张表，出现资金/账务表即拒绝备份或恢复。
