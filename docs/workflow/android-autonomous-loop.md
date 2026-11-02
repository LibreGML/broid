# Android 自治闭环（永久规范）

> **用途**: 任何涉及客户端功能改动的需求，强制「改码→编译→安装→adb 操控→采证→视觉自检→修复」闭环  
> **适用对象**: 所有 AI Agent（Codex / Cursor / Claude Code）  
> **最后更新**: 2026-10-23  
> **状态**: 最新  
> **可信度**: 高（包名/路径/命令取自本仓；设备序列号以当时 `adb devices` 为准）

开篇三句：本文件是裁判规则，不是建议。没有截图/录屏证据不得声称完成。阻塞用技术手段绕过，不向用户提问代替动手。总章程：`docs/workflow/ai-full-automation.md`（零干预）。

配套：`docs/workflow/android-device-env.md` · `docs/workflow/ai-full-automation.md` · `scripts/android/*.ps1` · `.agents/skills/android-verify/SKILL.md`

---

## 0. INDEX

| 节 | 内容 |
|---|---|
| A | 触发与心智 |
| B | 铁律：视觉证据 |
| C | 设备权限 |
| D | 唯一禁止 |
| E | 九步闭环 |
| F | 验收清单 |
| G | adb 手册（本仓真值） |
| H | 障碍清除 |
| I | 循环与终止 |
| J | 证据目录 |
| K | 完美标准 |
| L | 故障速查 |
| M | 完成报告模板 |

---

## A. 触发条件与心智模式

**触发**：用户提出的需求只要触及 `ugb-android` 行为/UI/交互（含双端但含客户端可见面），**默认进入本闭环**。纯文档/纯 `ugb-server` 且无客户端可见变化的除外；若不确定，按「进入闭环」处理。

**心智**：

1. 不向用户提问来代替自己动手（缺仓外依赖见 §I；总章程 `ai-full-automation.md`）。  
2. 用户不干预、不确认、不回答追问；AI **自决方案**并推进到 PASS 或合法终止。  
3. 先读本文件 + `android-device-env.md` + `ai-full-automation.md`，再改代码。  
4. 三种偷懒一律禁止：凭代码推断代替看屏；构建成功就交付；遇阻塞就提问甩锅。  
5. 禁止「要不要装机/点一下设备/选哪台手机？」——自行 `adb devices` / env-check / 清障。

---

## B. 铁律：没有视觉证据就不算完成

禁止作为「完成」依据：

- 「代码看起来对」  
- 「构建成功」  
- 「应该没问题」  

每次声称完成必须：

1. 附 `evidence/.../iter-NN/` 下截图（及必要时录屏）  
2. 附 `verdict.md` 中逐条 PASS/FAIL  
3. 无法验证的条目写 **未能验证** + 原因，**禁止**写成「已完成」  

禁止为通过验收而：删测试、注释校验、塞假数据、私自放宽清单标准（放宽须在最终报告说明）。

---

## C. 权限声明（对测试设备）

对**测试设备**上的 adb，AI 拥有全部操作权，包括但不限于：

`am` `pm` `dumpsys` `settings` `appops` `wm` `svc` `input` `uiautomator` `content` `cmd` `shell` 等全部子命令；安装/卸载/降级安装；force-stop；授予/撤销运行时权限；修改相关系统设置；重启设备；开关网络；读写设备上应用可访问文件；推送/拉取；多设备 `-s <serial>`。

对测试包 `ge.mo.lin`：允许 `pm clear` **仅当**闭环验收必须重置登录/引导态时；执行前在 `verdict.md` 记录原因。

遇权限弹窗、引导、登录墙、息屏等：**自行用 adb 清障**，不提问。

---

## D. 唯一禁止（设备保活）

**不得**让设备失去继续工作能力：

- 禁止恢复出厂设置  
- 禁止 `rm -rf /` 或清空 `/system` `/data`（整分区）  
- 禁止刷机、fastboot 擦除、解锁破坏性操作  

理由：设备起不来则验证环境毁灭。可 force-stop / 清 **本 App** 数据 / 重启，不可毁机。

---

## E. 九步闭环流程

```
1 改代码 → 2 编译（失败自修）→ 3 安装冷启 → 4 清 logcat
→ 5 adb 导航到目标 → 6 采证 → 7 视觉自检 PASS/FAIL
→ 8 FAIL 则最小修复后从 2 重走 → 9 全 PASS：更新 PROGRESS + 归档 final/
```

| 步 | 动作（本仓命令） | 通过标准 |
|---|---|---|
| 1 | 按 `docs/specs/` + 最小改动改 `ugb-android` | 可编译意图清晰 |
| 2 | `powershell -File scripts\android\build-install.ps1` 或先 `scripts\build\verify-android.ps1` | `assembleDebug` 退出码 0；失败则修到绿，**禁止**带红安装 |
| 3 | 同脚本安装：`adb install -r` → `am force-stop ge.mo.lin` → 冷启 `SplashActivity` | 进程起来；无即崩（见 logcat） |
| 4 | `adb logcat -c` | 之后日志仅本轮 |
| 5 | dump UI / tap / `am start` 到目标页；登录等前置自动完成（§H） | `uiautomator` 或截图确认已在目标 UI |
| 6 | `scripts\android\capture.ps1` 截图；动态效果才录屏 8–15s | 文件非空、非全黑 |
| 7 | **逐张看图**（Read 工具）；查 logcat FATAL/AndroidRuntime；填清单 | 每条 PASS 或 FAIL+原因 |
| 8 | FAIL：根因最小修复，**iter+1**，从步骤 2 全套重来 | 不得只改代码不重装不看图 |
| 9 | 复制/整理到 `final/`；更新 `PROGRESS.md` 交接区+DELTA（**只写本需求的代码/功能**，不写文档） | 证据可交接 |

驱动脚本：`scripts\android\verify-loop.ps1`（单轮安装→可选导航钩子→采证→导出日志）。

---

## F. 验收清单制度

**动手前**把需求译成可目视项，写入本轮 `evidence/.../iter-00/checklist.md`（或 `verdict.md` 首部）：

```
[编号] 检查内容 —— 判定方法 —— 状态(PENDING|PASS|FAIL|未能验证)
```

- 清单是裁判；开工后不得私自删减/放宽。  
- 确需放宽：最终报告写明原条、放宽理由、风险。  

### 模糊需求拆解示例

用户：「访客页好看一点」

```
[V1] 打开「我的→访客」成功 —— 截图含标题「访客」 —— …
[V2] 返回控件无错误胶囊/过粗箭头 —— 对比钱包返回或规格 docs/specs/visitors.md —— …
[V3] 选中 Tab/聊聊按钮色跟随当前 ChatTheme —— 截图与主题色一致 —— …
[V4] 列表有数据或空态文案可见 —— 截图 —— …
[V5] 头像/列表图四角均有圆角（无直角位图）—— 目视截图；见 docs/conventions/ai-quality-bar.md §5 —— …
[V6] 卡片/按钮圆润现代，无生硬直角硬切 —— 目视 —— …
```

---

## G. adb 能力手册（本仓真值优先）

**包名**：`ge.mo.lin`  
**LAUNCHER**：`ge.mo.lin/.SplashActivity`  
**主壳**：`ge.mo.lin/.MainActivity`  
**登录**：`ge.mo.lin/.feature.login.LoginMainActivity`  
**APK**：`ugb-android\app\build\outputs\apk\debug\app-debug.apk`  
**序列号**：`adb devices` 在线设备；脚本默认读 `-Serial` 或 `scripts\device\device.ps1` 中 `$UgbSerial`（机器变更时以 `adb devices` 为准，勿死记）。

原则：

1. 坐标拿不准 → 先 `uiautomator dump` / `scripts\android\ui-dump.ps1`，禁止盲猜连点。  
2. 静态 UI → 截图；动效/沙粒/滚动 → 录屏 8–15 秒。

### G.1 设备与连接

```text
adb devices -l
adb -s <serial> get-state
adb connect <ip:port>          # 网络 adb
adb kill-server && adb start-server
```

### G.2 包与安装

```text
adb -s <serial> install -r ugb-android\app\build\outputs\apk\debug\app-debug.apk
adb -s <serial> shell pm path ge.mo.lin
adb -s <serial> uninstall ge.mo.lin          # 慎用；优先 install -r
adb -s <serial> shell pm clear ge.mo.lin     # 仅测试包且验收需要时
```

### G.3 进程与生命周期

```text
adb -s <serial> shell am force-stop ge.mo.lin
adb -s <serial> shell am start -n ge.mo.lin/.SplashActivity
adb -s <serial> shell am start -n ge.mo.lin/.MainActivity
adb -s <serial> shell pidof ge.mo.lin
adb -s <serial> shell am start -W -n ge.mo.lin/.SplashActivity
```

多数业务 Activity **未 exported**（如 `VisitorsActivity`）：用 UI 导航，勿假设 `am start` 任意组件可用。

### G.4 截图与录屏

```text
adb -s <serial> shell screencap -p /sdcard/ugb_shot.png
adb -s <serial> pull /sdcard/ugb_shot.png <本地路径>
adb -s <serial> shell screenrecord --time-limit 12 /sdcard/ugb_rec.mp4
adb -s <serial> pull /sdcard/ugb_rec.mp4 <本地路径>
```

封装：`scripts\android\capture.ps1 -Serial ... -OutDir ... -Name ... [-RecordSec 12]`

### G.5 UI 树与坐标

```text
adb -s <serial> shell uiautomator dump /sdcard/uidump.xml
adb -s <serial> pull /sdcard/uidump.xml <本地>
```

封装：`scripts\android\ui-dump.ps1`（解析 `text=` / `content-desc=` → 中心坐标）。

### G.6 输入与手势

```text
adb -s <serial> shell input tap <x> <y>
adb -s <serial> shell input swipe <x1> <y1> <x2> <y2> <ms>
adb -s <serial> shell input text <ascii>     # 非 ASCII 用其他方案或剪贴板
adb -s <serial> shell input keyevent 4       # BACK
adb -s <serial> shell input keyevent 3       # HOME
adb -s <serial> shell input keyevent 26      # POWER
```

底栏（约 720×1280 参考机，**先 dump 再点**）：交友/广场/首页/消息/我的 文案中心 Y 常在导航栏附近；历史会话曾用 Y≈1258 @720p。

### G.7 权限与设置

```text
adb -s <serial> shell pm grant ge.mo.lin android.permission.CAMERA
adb -s <serial> shell pm grant ge.mo.lin android.permission.RECORD_AUDIO
adb -s <serial> shell pm grant ge.mo.lin android.permission.READ_MEDIA_IMAGES
adb -s <serial> shell appops set ge.mo.lin CAMERA allow
adb -s <serial> shell settings put system screen_off_timeout 600000
adb -s <serial> shell input keyevent 224     # WAKEUP（若可用）
adb -s <serial> shell svc power stayon true  # 保持亮屏（测完可关）
```

具体权限名以 `dumpsys package ge.mo.lin` 为准。

### G.8 应用数据与状态

```text
adb -s <serial> shell runs-as ge.mo.lin ls cache   # 视设备是否允许
adb -s <serial> backup -f backup.ab -noapk ge.mo.lin   # 一般不需要
```

### G.9 日志与崩溃

```text
adb -s <serial> logcat -c
adb -s <serial> logcat -d -v time *:E
adb -s <serial> logcat -d | findstr /i "AndroidRuntime FATAL ge.mo.lin"
adb -s <serial> shell ls /data/tombstones/          # 可能需 root
adb -s <serial> shell bugreport /sdcard/bugreport.zip
```

封装：`scripts\android\diag.ps1`

### G.10 dumpsys 诊断

```text
adb -s <serial> shell dumpsys meminfo ge.mo.lin
adb -s <serial> shell dumpsys gfxinfo ge.mo.lin
adb -s <serial> shell dumpsys activity activities
adb -s <serial> shell dumpsys battery
```

### G.11 网络与环境

```text
adb -s <serial> shell svc wifi disable
adb -s <serial> shell svc wifi enable
adb -s <serial> reverse tcp:8080 tcp:8080
```

弱网：默认验收要求 `svc wifi enable` 后主路径可用。精细弱网（限速/丢包）为**可选加分**，非闭环阻塞；真机优先真断网/`svc wifi disable` 再 enable，不依赖本机 tc/emulator。

### G.12 稳定性

```text
adb -s <serial> shell monkey -p ge.mo.lin -v 200
```

### G.13 多设备

所有命令加 `-s <serial>`；并行设备时证据目录按 serial 分子目录。

---

## H. 自动化障碍清除表

| 障碍 | 自动处理 |
|---|---|
| 运行时权限弹窗 | `pm grant` / `appops`；或 dump 后点「允许」 |
| 引导 / 协议页 | dump 找「同意/跳过/下一步」坐标 tap；或清数据后用已登录账号账号态（见下） |
| 登录墙 | 优先复用设备上已登录态（`install -r` 不清数据）；必须重登时用生产/dev 登录路径（短信可能为 `UGB_SMS_PROVIDER=dev` 固定码——**码值不写进文档**，从运行配置或既有会话获取） |
| 缺造数据 | 走 App 内真实发帖/进房；禁止假服务器糊弄验收 |
| 息屏 | `input keyevent 224` / `svc power stayon true` |
| 动画未停稳 | `Start-Sleep` 1–3s 再截图；动效用录屏 |
| adb 无响应 | `adb kill-server` → `start-server` → `connect`；换线/端口 |
| 装不上 | 看签名冲突 → `install -r`；仍失败导出 `adb install` 全文，查包名冲突 |
| 弹窗点不掉 | dump 全树找按钮；`keyevent 4` 仅当不会离开目标流 |

原则：阻断用技术绕过，不提问。

---

## I. 循环与终止

**继续**：存在 FAIL 且未触终止 → iter+1 → 从编译重走全套。  

**必须停下并报告**（写清已做证据）：

1. 迭代达到 **6** 轮  
2. **同一缺陷**连续修复 **3** 轮仍 FAIL  
3. 需求含糊到无法写出可目视清单  
4. 缺外部依赖（正式短信通道、微信 APP 支付资质、第二台真机、用户未授权的破坏性操作等）— 标 **未能验证**  
5. 真·超出最小切片的架构洞（无法在本需求内安全落地）→ 写 ADR/方案进 `docs/adr/` + `memory/decisions.md`，标 **未能验证**；**禁止**停下来问用户「选 A 还是 B」——能自决的最小切片必须先做完
**每轮记录**（`verdict.md`）：

```
## iter-NN
- 改了什么：
- 清单结果：PASS/FAIL 表
- FAIL 详情：
- 下一轮计划：
```

---

## J. 证据留存规范

```
evidence/
  <yyyy-MM-dd>/
    <需求短名>/
      checklist.md          # 初始清单
      iter-01/
        shot-01.png
        record.mp4            # 可选
        logcat.txt
        ui.xml                # 可选
        verdict.md
      iter-02/
        ...
      final/
        summary.md            # 指向最终 PASS 证据
        shot-*.png
```

目的：下一个 AI **不读代码**也能知道做过什么、看过什么、为何判定。  
`evidence/**` 默认 gitignore；需要交接时可按用户要求提交精选 `final/`。

---

## K. 什么算「完美」

| 维 | 要求 |
|---|---|
| 正确性 | 清单全 PASS |
| 完整性 | 空态/错误态/加载态按需求覆盖；未覆盖标未能验证 |
| 一致性 | 主题/文案/底栏与 `PROGRESS`/specs 一致 |
| 健壮性 | 快速连点、返回栈、后台切回；弱网/monkey 按需（对齐质量杠 §2） |
| 性能 | 卡顿相关看录屏 + 可选 `gfxinfo`（对齐质量杠 §3） |
| **现代 UI** | 圆润；图片四角圆角；**返回无圆底且为 `ic_about_back`**；**顶栏标题整栏水平居中**（质量杠 §5 / §5.5 / §5.6） |
| 架构 | 改动高内聚松耦合（质量杠 §4）；无无关扩散 |
| 可读性 | 证据与 verdict 可交接 |
| 无副作用 | 未误伤其它 Tab；未提交密钥明文 |

---

## L. 故障速查（闭环专用）

| 现象 | 动作 |
|---|---|
| 装不上 | 读 install 输出；`-r`；卸载仅 ge.mo.lin 后重装 |
| 启动即崩 | logcat FATAL；对照刚改文件；回退最小切片 |
| 截图全黑 | 亮屏/解锁；sleep；换 `screencap` |
| 点不中 | ui-dump 重算坐标；勿用过期分辨率假设 |
| 录屏无文件 | 查 `/sdcard` 权限与 time-limit；pull 路径 |
| 改了没生效 | 确认装的是新 APK；force-stop；禁只编译不安装 |
| 卡在加载 | logcat 网络/TIM；ready-check；弱网 |
| 偶发崩溃 | bugreport + 复现录屏；记入未能稳定复现 |

并见 `docs/ops/troubleshooting.md`（全栈）；本表偏闭环设备侧。

---

## M. 完成后输出报告模板

```markdown
## 需求理解
## 验收清单与最终判定（含证据编号 shot-xx）
## 迭代过程（每轮一句）
## 证据位置 evidence/.../final/
## 遗留问题 / 未能验证
## 需决策项（若有）
```

同步：`PROGRESS.md` 交接区 + DELTA（仅本需求代码/功能；`progress-ledger` §2）。
