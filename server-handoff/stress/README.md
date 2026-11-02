# server-handoff/stress

压测快照台账目录。每次测前：

`scripts/stress/backup-pre-stress.ps1` → `server-handoff/stress/<stamp>/`

| 文件 | 说明 |
|---|---|
| `manifest.json` | stamp / ready / 隔离约定 |
| `runtime-meta.txt` | release / schema / proxy hash |
| `ugb-tables.sql.gz` | **大包 gitignore** |
| `ready-before.json` / `ready-after.json` | 冒烟 |

恢复：`scripts/stress/restore-post-stress.ps1 -Stamp <stamp>`
