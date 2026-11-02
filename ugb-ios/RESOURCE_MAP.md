# 资源映射表（执行时逐行勾选）

> 规则：优先**字节级复制**；落点仅限 `ugb-ios/`。  
> 权威细则：`REPLICA_SPEC.md` §8。

| 勾选 | 安卓来源 | iOS 落点 | 备注 |
|---|---|---|---|
| [ ] | `ugb-android/app/security/tls-pins.properties` | `ugb-ios/Config/tls-pins.properties` | MUST 复制 |
| [ ] | `ugb-android/app/src/main/assets/h5/` | `ugb-ios/Sources/Resources/H5/` | 整目录复制 |
| [ ] | `ugb-android/app/src/main/assets/geo/cities.json` | `ugb-ios/Sources/Resources/Geo/cities.json` | |
| [ ] | `ugb-android/app/src/main/assets/sensitive/words.txt` | `ugb-ios/Sources/Resources/Sensitive/words.txt` | |
| [ ] | `ugb-android/app/src/main/res/raw/` | `ugb-ios/Sources/Resources/Raw/` | |
| [ ] | `ugb-android/app/src/main/res/drawable*` | `Assets.xcassets` / `Resources/Drawables/` | 保留文件名 |
| [ ] | `ugb-android/app/src/main/res/values/strings.xml` | Localizable | 中文文案 |
| [ ] | `ugb-android/app/src/main/res/values/colors.xml` | Color assets | |
| [ ] | BuildConfig API/WeChat 常量 | `Config/Api.xcconfig` | 同值 |
| [ ] | TIM/TRTC/微信密钥材料 | `ugb-ios/Config/Secrets/` | ugb-ios 内 gitignore；禁止改后端 |

（执行 AI 按 Android `res/` 实际文件继续追加行，直至 100% 勾选。）
