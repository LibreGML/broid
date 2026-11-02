# ugb-ios

Gemorin IM（`ge.mo.lin`）的 **iOS 100% 复刻工程目录**。

| 文件 | 用途 |
|---|---|
| [`REPLICA_SPEC.md`](./REPLICA_SPEC.md) | **执行 AI 开工规范**（硬约束、页面/接口、流水线、DoD） |
| [`AUTOMATION.md`](./AUTOMATION.md) | **全自动边界**：命令行 vs GUI、真机 vs adb、仓外 BLOCKED、脚本职责 |
| [`PROGRESS.md`](./PROGRESS.md) | **仅本目录**进度；与仓根隔离 |
| [`scripts/`](./scripts/) | 对标 Android 闭环的 shell（初始占位，Mac 上由执行 AI 落地） |
| [`FILE_INDEX.md`](./FILE_INDEX.md) | **本目录文件精定位** |
| [`SKILLS_INDEX.md`](./SKILLS_INDEX.md) | iOS/Swift + Xcode 操控 skills 索引 |
| [`MCP_XCODE.md`](./MCP_XCODE.md) | **MobileBuildMCP**（操作 Xcode/真机）配置与边界 |
| [`.cursor/mcp.json`](./.cursor/mcp.json) | Cursor MCP 入口（需在 **Mac** 上连接） |
| [`.agents/skills/`](./.agents/skills/) | skills 正文 |

## 绝对禁区（摘要）

- 禁止修改 `ugb-android/`、后端、仓根既有文件。
- 禁止向仓根 `PROGRESS.md` 写入任何 iOS 内容。
- 所有写入仅限 `ugb-ios/`。

下一步：`REPLICA_SPEC.md` §0 → 必读 `AUTOMATION.md`（先看能不能全自动）→ 再写代码。
