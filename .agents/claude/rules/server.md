---
paths:
  - "ugb-server/**"
---

# Server 路径规则

事实源：`AGENTS.md`。本文件仅在改 `ugb-server/**` 时加载。

- 先读 `ugb-server/AGENTS.md`、`docs/07`、动库时 `docs/08`  
- 新表仅 `ugb_*`；禁止破坏 Nest 既有表  
- 验证：`scripts/verify-server.ps1`；行为变更需部署冒烟  
- 密钥只来自 `.env` / `server-handoff`，不写进回复正文  
