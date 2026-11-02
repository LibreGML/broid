# Android 正式签名（灾备说明）

> 密码明文只在 `keystore.properties`；本文只指路。

| 项 | 值 |
|---|---|
| Keystore | `app/ugb-release.jks` |
| 配置 | `keystore.properties`（相对 `ugb-android/`） |
| Alias | `ugb` |
| 打正式包 | `.\gradlew.bat :app:assembleRelease` |
| 产物 | `app/build/outputs/apk/release/app-release.apk` |
| 本地验收（debug 签名） | `:app:assembleReleaseValidation` |

重装系统后：从内网 git 拉仓即可恢复 jks + properties，无需重新生成（换库会改签名指纹，微信/已装用户都受影响）。
