# BottomSheet 预测返回底部断层（经验卡）

> **用途**: 手势导航下按住返回时 BottomSheet 底变黑 / 白空白 / 双层分界 → 根因与标准修法；Agent 遇同类问题**先读本文再改**  
> **适用对象**: 任何改 `BottomSheetDialog` / `UgbSheets` / 礼物·一起玩面板的 Agent  
> **最后更新**: 2026-11-13  
> **状态**: 最新 · 交友卡片 PASS；礼物/一起玩「同一块面板」PASS（用户确认）  
> **可信度**: 高  
> **代码入口**: `common/ui/UgbSheets.kt` · `GiftPanelLayout.kt` · `Theme.Ugb.GiftSheet` / `Widget.Ugb.GiftSheet`

开篇三句：  
1) 黑条 = Dialog **导航栏透明合成失败**；  
2) 紫白两截 / 底部分界线 = **代码上不是同一块面板**（第二层填色、Material 异形底、雾面描边）；  
3) 修法是 **一块面板皮画到底** + 导航栏同色兜底，禁止「底下再铺一层」。

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 现象（两类） |
| §2 | 根因 |
| §3 | 标准修法（强制） |
| §4 | 失败做法（禁再试） |
| §5 | 接入清单 |
| §6 | 验收 |

## 1. 现象（两类）

设备：手势导航。操作：Sheet 打开后，左缘右滑 **按住不松手**（预测返回预览）。

| 类型 | 坏 | 好 | 典型页 |
|---|---|---|---|
| A 黑条 | 底下一截纯黑，手势条在黑底上 | 面板色连续到屏底 | 资料编辑 → 特征标签 |
| B 双层/分界 | 主面板上方颜色一块，底下另有白/异色条，**有横线分界**，像两个容器 | 一眼就是**同一块面板**自然延伸到底 | 私聊 → 礼物 / 一起玩 |

产品口径：**不是配色问题，是结构问题**——必须同一面板延伸，不能垫第二层。

## 2. 根因

### 2.1 黑条（类型 A）

| 层 | 说明 |
|---|---|
| 主题 | `navigationBarColor=transparent` + `windowBackground=transparent` + `enableEdgeToEdge=true` |
| 常态 | 面板 View 画进透明导航栏后面，看起来连续 |
| 预测返回 | 系统分层后透明导航栏不再透出面板色 → 露出系统黑底 |
| 对策 | `navigationBarColor = 面板实色`，且 `show` 后重钉（Material 会刷回透明） |

### 2.2 双层分界（类型 B）——礼物/一起玩踩过的坑

| 层 | 说明 |
|---|---|
| 错误结构 | 内容根是浅紫雾面，底下再用**白**导航栏/板底「补」；或透明壳下另垫一层填色 |
| 视觉 | 按住返回时上方紫、下方白，中间有缝 → 「铺了另一层面板」 |
| Material | `Widget.Ugb.GiftSheet` 若带 `shapeAppearance`，会再画一层异形底，与内容根叠出分界线 |
| 雾面描边 | `bg_*_frost` 带 `stroke` 时，底边横线正好卡在导航区上方 |
| 非主因 | 单纯改颜色凑齐；产品要的是**同一 View 皮**延伸，不是两层同色 |

一句话：**面板本体 drawable 画满（含 nav padding 区）+ `design_bottom_sheet` 共用同一 drawable + 无 shape/描边/elevation 第二层；导航栏同色只做合成兜底。**

## 3. 标准修法（强制）

### 3.1 通用（`UgbSheets`）

1. `navigationBarColor = sheetFill`（面板实色），禁透明赌合成  
2. `isNavigationBarContrastEnforced = false`  
3. `isGestureInsetBottomIgnored = true`，清 gesture padding；内容用 `padContentForNavigationBar`  
4. **`show` 后再钉**导航栏色（`clearGestureReserve`）  
5. 浅色默认白；深色显式传面板色  
6. **禁止** Sheet 下再垫假面板 View / `translationY` 硬拽  

```kotlin
val sheet = UgbSheets.dialog(this)
sheet.setContentView(root) // root 自身 background = 面板皮
UgbSheets.padContentForNavigationBar(root)
UgbSheets.edgeToEdge(sheet, sheetFill)
sheet.setOnShowListener { UgbSheets.clearGestureReserve(sheet, sheetFill) }
sheet.show()
UgbSheets.clearGestureReserve(sheet, sheetFill)
// design_bottom_sheet 设为与 root 同一 drawable（特征标签 / GiftPanelLayout.unifyPanelSurface）
```

### 3.2 礼物 / 一起玩（`GiftPanelLayout`）——同一块面板

| 必须 | 说明 |
|---|---|
| 单一面板皮 | `panel` 与 `design_bottom_sheet` **同一** `sheetBgRes`（`bg_gift_panel_sheet` / `bg_chat_game_panel_sheet`） |
| sheetFill | 与 drawable 实色一致：`GIFT_SHEET_FILL` / `GAME_SHEET_FILL` |
| 关掉第二层 | `Widget.Ugb.GiftSheet`：`shapeAppearance=@null`、`elevation=0`、手势 inset 与主 Sheet 一致 |
| 雾面层 | `bg_*_frost` **透明、无描边**（颜色只由面板本体提供，避免双层+底边线） |
| 宿主 | `design_bottom_sheet`：`elevation=0`、`stateListAnimator=null`、与 panel 同高同皮 |

入口：`GiftPanelLayout.attach(sheet, panel, activity, sheetBgRes, sheetFill)`。

## 4. 失败做法（禁再试）

| 做法 | 结果 |
|---|---|
| 只给内容加 `navBottom` padding | 按钮抬高了，预测返回仍黑/仍断层 |
| `navigationBarColor=TRANSPARENT` | 强化透黑 |
| 透明亚克力壳下另垫一层填色 | 「底下铺白」，不是面板延伸；产品明确不要 |
| 一起玩浅紫面 + 导航/板底用白 | 紫白两截，像两个容器 |
| 只改颜色凑齐、结构仍是两层 | 仍有分界感；产品要的是同一面板 |
| Material `shapeAppearance` + 雾面 `stroke` | 底部分界线 |
| Sheet 下垫白矩形 / 假面板 | 预测返回错位；产品不要 |
| `translationY` 下拉 Sheet | 动画期错位，曾全仓回滚 |
| 只改 Activity 的 `navigationBarColor` | 黑的是 **Dialog 自己的 window** |
| 以为固定高度 `0.78*h` 是主因 | 不是；问题在窗底合成 + 是否同一面板皮 |

## 5. 接入清单

| 场景 | 文件 | 面板皮 / sheetFill |
|---|---|---|
| 统一工具 | `UgbSheets.kt` | 参数，默认白 |
| 交友卡片标签 | `EditUserInfoActivity.pickPersonaTags` | `bg_persona_picker_page` / 白 |
| 礼物 | `GiftPanelLayout` + `bg_gift_panel_sheet` | `GIFT_SHEET_FILL` `#FFF7F5FA` |
| 一起玩 | 同上 + `bg_chat_game_panel_sheet` | `GAME_SHEET_FILL` `#FFE8D8FF` |
| Gift 主题 | `Widget.Ugb.GiftSheet` | `shapeAppearance=@null`、inset 关闭 |
| 会员付款 | `PayBottomSheet` | `#FF141418` |
| 随缘性别 | `FateMatchActivity` | `#FF0A1528` |

新写 BottomSheet：禁止裸 `BottomSheetDialog` + 透明导航；内容根与 `design_bottom_sheet` 必须同一面板皮。

## 6. 验收

1. 常态：面板色到屏底，手势条落在面板上  
2. 按住返回：**无黑条**；**无第二层/横线分界**；一眼同一块面板  
3. 主按钮仍在手势条上方可点  
4. 证据：`evidence/<日期>/bottomsheet-predictive-back/` 或 `gift-sheet-*`

导航：`docs/00-INDEX.md` §B5 · `docs/FILE-LOCATOR.md` 关键词「BottomSheet / 预测返回」。
