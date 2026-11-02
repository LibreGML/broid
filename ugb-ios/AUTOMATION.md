# ugb-ios 全流程自动化说明（执行 AI 必读）

> 本文件回答：「只读规范，AI 能否不问人、全自动把 Android 复刻完？」  
> 权威约束仍服从 `REPLICA_SPEC.md`；此处把**能自动 / 不能自动 / 命令怎么写**说死。

---

## 0. 一句话结论

| 问题 | 答案 |
|---|---|
| 规范是否够「按页写代码 + 真接口 + 真机验收 + commit」？ | **够方向与门禁**；执行时仍要读 `ugb-android` 源码补控件级细节 |
| 是否已有 Android 那种现成 `scripts/android/verify-loop.ps1` 闭环？ | **尚未等价完备**；本目录 `scripts/` 是**必须由执行 AI 在 Mac 上落地并跑通**的命令行骨架 |
| Xcode 专用 MCP？ | **已配置** `MobileBuildMCP`（见 `MCP_XCODE.md`）；**只在 Mac+Xcode 上可连** |
| 能否在 **Windows** 上宣称复刻完成？ | **不能**（D-HOST） |
| 能否「零人工」从 0 到 App Store？ | **不能保证**；见 §2 仓外 BLOCKED。开发者证书 / Apple 账号 / 微信 iOS 开放平台若环境未备好 → **登记阻塞，禁止假装 PASS** |

**自动化目标（MUST）**: 在 §2 前置全部满足时，执行 AI **不得**用提问代替动手；应按 §3 命令行循环自建工程 → 编译 → 签名装真机 → 导航截图 → 对照 Android → 修到 PASS → commit/push。

---

## 1. 与 Android adb 闭环对照

| 步骤 | Android（仓内已有） | iOS（本仓目标） |
|---|---|---|
| 环境检查 | `scripts/android/env-check.ps1` | `ugb-ios/scripts/env-check.sh` |
| 编译安装 | `build-install.ps1` + adb | `build-install.sh` + `xcodebuild` + `devicectl` |
| UI 树 | `ui-dump.ps1` | XCUITest dump / `idb ui describe-all`（若已装 idb） |
| 截图 | `capture.ps1` | `capture.sh`（`xcrun simctl` **仅模拟器**；真机用 XCUITest 截图或 `idevicescreenshot`） |
| 单轮闭环 | `verify-loop.ps1` | `verify-loop.sh`（MUST 真机） |
| 设备通道 | **adb** | **无 adb**；用 Xcode 工具链 + `xcrun devicectl` / libimobiledevice / XCUITest |

**MUST**: 不得因「没有 adb」就改用模拟器冒充 H4。真机不可达 → `PROGRESS` 标 **BLOCKED:D-DEVICE**，停工。

---

## 2. 仓外前置（不满足则无法全自动）

执行 AI 开工前在 `PROGRESS.md` 勾选；**缺任一项不得宣称能全自动完成**：

| ID | 前置 | 谁提供 | 不满足时 |
|---|---|---|---|
| P-MAC | macOS 主机 + 已装稳定版 Xcode + CLT | 环境 | BLOCKED:D-HOST |
| P-PHONE | 数据线真机已信任本机；开发者模式开 | 环境 | BLOCKED:D-DEVICE |
| P-TEAM | Apple Developer Team ID；本机登录可签名的 Apple ID | 环境/密钥柜 | BLOCKED:D-SIGN |
| P-PROV | Development 描述文件或 Automatic Signing 可用 | Xcode/门户 | BLOCKED:D-SIGN |
| P-BUNDLE | Bundle ID 已定（建议与产品一致策略写入 PROGRESS；需与微信/TIM 后台可配） | AI 自决后登记 | 微信/推送可能 BLOCKED |
| P-NET | 可达 `https://minip.jsxzygb.com/ugb-api/ready` | 网络 | BLOCKED:D-NET |
| P-SECRETS | TIM/TRTC/微信等与 Android 同套配置可从仓内只读位置或 Secrets 复制到 `ugb-ios/Config/Secrets/` | 仓内/灾备 | 缺则对应模块 BLOCKED，禁止 mock |
| P-GIT | `git push` 远程凭据可用（H8） | 环境 | 本地 commit 可做；push 失败登记 BLOCKED:D-GIT |
| P-ANDROID-REF | 同账号 Android 真机可对照（强烈建议） | 环境 | 无对照机时仍可做 iOS，但 DoD「对照」项降为「仅对照 layout/截图库」，须登记 |

**唯一允许停工（对齐 AGENTS）**: NEVER 冲突、仓外 BLOCKED、主机/设备物理不可达、用户本回合叫停。  
**禁止**: 把「要不要我申请证书？」当默认停工话术——应先查钥匙串/Xcode Automatic Signing；真没有再写 BLOCKED。

---

## 3. 命令行优先（不必用 Xcode GUI 点「新建」）

**MUST**: 工程可用命令行创建与构建；Xcode.app 用于签名诊断/Instruments，不是唯一创建方式。

### 3.1 推荐创建路径（择一，记入工具链快照）

```bash
# A) XcodeGen（推荐）
cd ugb-ios
# 维护 project.yml →
xcodegen generate
xcodebuild -list -project Gemorin.xcodeproj

# B) Tuist
tuist generate

# C) 已有 .xcodeproj 则跳过创建，只 xcodebuild
```

### 3.2 编译（真机）

```bash
# 先 env-check
./scripts/env-check.sh

# 查设备
xcrun xctrace list devices
# 或
xcrun devicectl list devices

export UGB_IOS_UDID='<真机 UDID>'
export UGB_IOS_SCHEME='Gemorin'          # 以工程为准
export UGB_IOS_BUNDLE='<Bundle ID>'

xcodebuild \
  -scheme "$UGB_IOS_SCHEME" \
  -destination "id=$UGB_IOS_UDID" \
  -configuration Debug \
  -derivedDataPath build/DerivedData \
  build
```

### 3.3 安装与启动

```bash
# Xcode 15+ 常用：
xcrun devicectl device install app --device "$UGB_IOS_UDID" \
  build/DerivedData/Build/Products/Debug-iphoneos/*.app

xcrun devicectl device process launch --device "$UGB_IOS_UDID" "$UGB_IOS_BUNDLE"
```

若 `devicectl` 不可用：用 `ios-deploy` / Xcode Run 等价完成，并在 PROGRESS 记所用工具。

### 3.4 日志

```bash
# 系统日志过滤（示例）
idevicesyslog -u "$UGB_IOS_UDID" | tee evidence/.../device.log
# 或 Xcode Console 导出到 evidence/
```

### 3.5 截图 / UI（真机）

优先级（MUST 真机证据）：

1. **XCUITest** 用例内 `XCUIScreenshot` → 写入 `evidence/.../shots/`  
2. `idevicescreenshot`（libimobiledevice）  
3. 人工快捷键仅作应急，须说明；不得作为默认自动化  

**禁止**: 只用模拟器 `simctl io screenshot` 充当 H4 证据。

### 3.6 单轮闭环（对标 verify-loop）

```bash
./scripts/verify-loop.sh \
  --page P-LOGIN-PHONE \
  --module M-SMS \
  --evidence evidence/$(date +%F)/P-LOGIN-PHONE/M-SMS
```

脚本职责（执行 AI 实现时 MUST 覆盖）：

1. `env-check`  
2. `xcodebuild` 安装启动  
3. 跑该模块 XCUITest 或脚本化点击路径  
4. 抓 shots + 可选 network.log  
5. 写 `verdict.md`（PASS/FAIL + 对照项）  
6. FAIL → 非零退出（流水线不得标「模块已验」）

---

## 4. 「全自动复刻」工作循环（可执行定义）

```
前置 P-* 全勾选
→ 填工具链快照（最新稳定，不锁死版本号）
→ 复制 RESOURCE_MAP 资源/密钥（仅 ugb-ios/）
→ 命令行生成工程 + 网络层真接口
→ for page in 规范页序:
     for module:
        读 Android 源码实现
        verify-loop.sh → PASS 才模块已验
        git commit（允许）
     整页 verify → push（H8 MUST）
→ §10.3 回归
→ DoD 全勾选
→ 最终 push
```

任一 `verify-loop` FAIL：同缺陷最多连修 3 轮（对齐 Android 闭环习惯），仍 FAIL → 终止并报告，**禁止**改 DoD 定义。

---

## 5. 文档完备性自检（规范维护者 / 执行者）

| 项 | 状态 |
|---|---|
| 硬约束 / DoD / 禁 mock / 隔离进度 | 已写清（REPLICA_SPEC） |
| 187 API 路径表 | 已有 APPENDIX；入参出参仍须对照 `ApiService.kt` + model |
| 每页控件级模块表 | **骨架有**；细则 MUST 执行时从 layout/kt 展开进 PROGRESS |
| 命令行装机截图脚本 | **骨架义务**在 `ugb-ios/scripts/`；未跑通前不得声称「闭环已具备」 |
| 证书/微信/APNs 一键无人值守 | **平台做不到 100%**；缺则 BLOCKED |

---

## 6. 给用户的预期（勿夸大）

- **能**: 在 Mac+签名+真机就绪时，AI 按规范**自主**写完 ugb-ios、真机验、push。  
- **不能假装**: 无 Mac、无证书、无真机时「已经全自动复刻完成」。  
- **和 Android 差在哪**: Android 仓内脚本更成熟；iOS 同等脚本 **MUST 由执行 AI 补齐并证据化**，本文件是验收标准不是已跑通的黑盒。
