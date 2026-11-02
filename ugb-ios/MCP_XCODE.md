# Xcode / Mac 操控：Skills + MCP（ugb-ios）

## 0. 先说清边界（MUST 读）

| 问题 | 答案 |
|---|---|
| 有没有能直接操作 Xcode 的 MCP？ | **有**：Sentry **MobileBuildMCP**（原 XcodeBuildMCP） |
| 本目录装好了吗？ | **配置 + 配套 skills 已写入 `ugb-ios/`** |
| 在当前这台 **Windows** 上能否立刻操控 Xcode？ | **不能**。MCP 进程必须跑在 **装了 Xcode 的 macOS** 上 |
| 能否从 Windows 远程「驾驶」Mac 桌面？ | 标准 MobileBuildMCP **不是**远程桌面；需在 Mac 上开 Cursor/Agent。仓内另有 `computer-use` skill（通用 GUI 操控说明），**不等于**已连通你家 Mac |
| Cursor 自带 `cursor-computer-use` | 只操控 **Cursor 所在这台电脑**；你现在在 Windows → 控的是 Windows，不是 Mac |

**验收复刻仍以 Mac 真机为准**（`AUTOMATION.md` / H4）。

---

## 1. 已写入本目录的 MCP 配置

| 文件 | 用途 |
|---|---|
| `ugb-ios/.cursor/mcp.json` | Cursor 项目级 MCP（官方推荐写法） |
| `ugb-ios/.mcp.json` | 通用 MCP 清单备份 |
| `ugb-ios/.mobilebuildmcp/config.yaml` | 启用 simulator/**device**/debugging/ui-automation/xcode-ide 等 workflow |

服务器命令：

```text
npx -y mobilebuildmcp@latest mcp
```

能力概览（需 Mac+Xcode）：发现工程、编构建、模拟器/真机安装启动、日志、LLDB、截图与 UI 点击（workflow 开启时）、可选代理 Xcode IDE MCP（Xcode 26.3+ `mcpbridge`）。

---

## 2. 在 Mac 上启用（执行 AI MUST）

1. 用 Cursor **打开含本配置的工作区**  
   - 最佳：直接打开 `ugb-ios/` 为根；或  
   - 打开仓根时：把 `.cursor/mcp.json` 内容合并进 **用户级** `~/.cursor/mcp.json`（**不要**为启用 MCP 去改仓根其它业务文件；用户级配置在家目录）
2. Cursor → MCP / Tools 里确认 **MobileBuildMCP** 已连接  
3. 首次可跑：`npx -y mobilebuildmcp@latest doctor`（若有）或让 Agent `list tools`  
4. 真机：Xcode 已登录团队、Automatic Signing 可用；USB 信任  
5. 加载 skills：`mobilebuildmcp`、`axiom-xcode-mcp*`、`agent-device`、`xcode-mcp-tools`、`ios-debugger-agent`

**禁止**在 Windows 会话勾选「已用 MobileBuildMCP 完成真机验收」。

---

## 3. 已装的「操控向」Skills（路径均在 `.agents/skills/`）

| Skill | 作用 |
|---|---|
| `mobilebuildmcp` | 怎么用 MobileBuildMCP 工具 |
| `axiom-xcode-mcp` / `-setup` / `-tools` | Axiom 系 Xcode MCP 用法/安装/工具表 |
| `xcode-mcp-tools` | Xcode MCP 工具技能 |
| `xcode-build` | xcodebuild 构建 |
| `agent-device` | Callstack 设备 Agent |
| `ios-simulator` | 模拟器（**不可替代 H4 真机**） |
| `ios-debugger-agent` | iOS 调试 Agent |
| `limrun-xcode` / `limrun-ios-simulator` / `limrun-maestro-testing` | Limrun 云/本机 Xcode·模拟器·Maestro（若用 Limrun） |
| `computer-use` | 通用「电脑 GUI 操控」技能说明 |
| `run-device` | 未稳定装上则忽略；以 MobileBuildMCP device 为准 |

完整表见 `SKILLS_INDEX.md`（会同步补一节）。

---

## 4. 装失败 / 未采用

| 项 | 说明 |
|---|---|
| `charleswiltgen/axiom` 源仓 | 早前 clone 认证失败；已用 `megastep/codex-skills@axiom-xcode-mcp*` 代替 |
| `gaelic-ghost/...xcode-mcp-first-executor` | 本批未成功选出 skill |
| Expo / 纯 RN 设备 MCP | 与原生 Swift 复刻栈不符，未作主路径 |

---

## 5. 和「操作整台 Mac」的关系

- **MobileBuildMCP**：擅长 **Xcode 工程/模拟器/真机 App 生命周期**，不是任意点桌面菜单。  
- **computer-use skill + Cursor Computer Use**：可点 GUI，但必须 Agent 跑在 **那台 Mac** 上。  
- 复刻门禁仍：`scripts/verify-loop.sh` + evidence；MCP 是加速手段，不是免证据。
