# ugb-ios Agent Skills 索引（53+）

> 全部位于 `ugb-ios/.agents/skills/<name>/`  
> 安装日：2026-11-02 · 用 `npx skills`（非已失效的 find-skills）  
> 执行 AI：**按任务加载对应 SKILL.md**，勿一次塞进上下文导致稀释。  
> **Xcode/Mac MCP**：见 [`MCP_XCODE.md`](./MCP_XCODE.md)（配置在 `.cursor/mcp.json`；**仅 macOS 可真正连上**）。

## 使用原则（MUST）

1. 写 SwiftUI UI → `swiftui-pro` + `swiftui-patterns`；导航 → `swiftui-navigation`；动效 → `swiftui-animation` / `animation-vocabulary`  
2. UIKit/SDK 桥接 → `swiftui-uikit-interop`  
3. 并发/数据竞争 → `swift-concurrency-pro` 或 `swift-concurrency` / `swift-concurrency-6-2`  
4. 网络 → `ios-networking`；安全/TLS/Keychain 语义 → `swift-security`  
5. 编译失败 → `xcode-build-fixer` → 仍挂再 `xcode-project-analyzer`  
6. 真机/模拟器脚本 → `ios-simulator` + 本仓 `AUTOMATION.md`（H4 仍要求真机）  
7. IM 通话 → `callkit`；推送 → `push-notifications`；后台 → `background-processing`  
8. Skills **不能**替代真机验收与真实接口；「不会出错」= 少踩 API 坑，≠ 免测  

## 分类清单

### UI / SwiftUI
| Skill | 用途 |
|---|---|
| `swiftui-pro` | 现代 SwiftUI 审查与最佳实践 |
| `swiftui-expert-skill` | 专家级 SwiftUI（avdlee） |
| `swiftui-patterns` | `@Observable`、组合、预览 |
| `swiftui-navigation` | NavigationStack / 深链 |
| `swiftui-animation` | 动画与过渡 |
| `swiftui-uikit-interop` | Representable / Hosting |
| `swiftui-performance-audit` | 列表/重绘性能 |
| `swiftui-webkit` | WKWebView / H5 |
| `animation-vocabulary` | 动效用语与模式 |
| `mobile-ios-design` | iOS 视觉/交互设计 |
| `write-swift` | Swift 代码写作规范 |

### 并发 / 架构 / 测试
| Skill | 用途 |
|---|---|
| `swift-concurrency` | Swift 并发基础 |
| `swift-concurrency-pro` | 并发进阶（twostraws） |
| `swift-concurrency-6-2` | 新工具链并发 |
| `swift-actor-persistence` | actor 持久化模式 |
| `swift-protocol-di-testing` | 协议 DI 与可测性 |
| `swift-testing` / `swift-testing-pro` / `swift-testing-expert` | Swift Testing |
| `swift-formatstyle` | FormatStyle |

### 平台能力（对齐 IM 产品）
| Skill | 用途 |
|---|---|
| `authentication` | Sign in with Apple / 生物识别等（业务登录仍走自有 API） |
| `ios-networking` | URLSession 等网络 |
| `swift-security` | 安全 API |
| `push-notifications` | APNs |
| `callkit` | VoIP / 系统通话 UI |
| `background-processing` | BGTask / 后台 |
| `permissionkit` | 权限 |
| `photokit` | 相册 |
| `mapkit` | 地图 |
| `speech-recognition` | 语音识别 |
| `storekit` | IAP（若触及；主支付仍微信） |
| `widgetkit` | 小组件（若做） |
| `ios-accessibility` | 无障碍 |
| `ios-localization` | 本地化（文案以中文 strings 为准） |
| `ios-simulator` | 模拟器操作（**不可替代 H4 真机**） |

### Xcode / 工程 / 上架
| Skill | 用途 |
|---|---|
| `xcode-project-setup` | SPM / 工程改动 |
| `xcode-build-fixer` | 修编译 |
| `xcode-build-orchestrator` | 构建编排 |
| `xcode-project-analyzer` | 工程分析 |
| `xcode-build` | xcodebuild 构建套路 |
| `asc-xcode-build` | App Store Connect / 构建 CLI |
| `app-store-review` | 提审风险审计 |

### 直接操控 Xcode / 设备 /（可选）电脑 GUI
| Skill | 用途 |
|---|---|
| `mobilebuildmcp` | **主推**：配合 MCP `MobileBuildMCP` 编装跑真机/模拟器 |
| `axiom-xcode-mcp` / `axiom-xcode-mcp-setup` / `axiom-xcode-mcp-tools` | Xcode MCP 用法与工具表 |
| `xcode-mcp-tools` | Xcode MCP 工具技能 |
| `agent-device` | Callstack 设备 Agent |
| `ios-debugger-agent` | 调试 Agent |
| `limrun-xcode` / `limrun-ios-simulator` / `limrun-maestro-testing` | Limrun/Maestro（可选云端） |
| `computer-use` | 通用 GUI 电脑操控说明（Agent 须跑在目标 Mac 上） |
| `ios-simulator` | 模拟器（**不可单独满足 H4**） |

## 安装失败（已登记，勿重复空转）

| 包 | 原因 |
|---|---|
| `uizze.sh/ios-design` | GitHub 认证失败；已用 `mobile-ios-design` 顶上 |
| `charleswiltgen/axiom@axiom-xcode-mcp` | clone 失败；真机仍用 Xcode/`devicectl` |

## 补装命令

```bash
cd ugb-ios
npx skills find <query>
npx skills add <owner/repo@skill> -a cursor -y --copy
# 然后更新本文件与 REPLICA_SPEC §14
```

**未找到公开 skill 的领域**（执行时读官方文档，禁止臆造 API）：腾讯云 TIM / TUICallKit / TRTC VoiceRoom、微信 OpenSDK iOS。
