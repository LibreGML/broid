# ugb-ios 命令行脚本（Mac 真机）

对标仓根 `scripts/android/*`。**执行 AI 在 Mac 上实现并跑通**下列脚本；Windows 上不可用。

| 脚本 | 对标 | 职责 |
|---|---|---|
| `env-check.sh` | `env-check.ps1` | Xcode、设备、网络 ready、签名能力 |
| `build-install.sh` | `build-install.ps1` | `xcodebuild` + 装真机 + 启动 |
| `capture.sh` | `capture.ps1` | 真机截图落入 evidence |
| `verify-loop.sh` | `verify-loop.ps1` | 单模块/单页：编装 → 操作 → 截图 → verdict |

详见 `../AUTOMATION.md`。占位脚本仅打印「未实现」并以 exit 2 失败，直到 AI 落地。
