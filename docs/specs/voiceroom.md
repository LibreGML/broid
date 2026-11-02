# Spec · 语音房

> **ROLE**: 语音房改动前必读  
> **READ_WHEN**: 改 `feature/voiceroom`、party API、LiveKit  
> **FACT_CHECK**: 2026-10-23  
> **配对**: `docs/05` · ADR `0006`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | 验证要点 |
| §4 | 权威源码 |

## 1. 范围

建房/进房/麦位/礼物/设置/搜索；首页房卡推荐。

## 2. 当前行为（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| 建房/进房/麦位/礼物/设置 | DONE（主体） |
| 一人一间 OPEN：再建提示并可进原房 | DONE |
| 返回：最小化 / 关闭（房主） | DONE |
| 搜索房间 | DONE |
| HOST_BOSS 统一布局 | DONE |
| 首页推荐真实 RTC/实体交互 | PARTIAL |

## 3. 验证要点

- 真机进房主路径 + 截图（闭环）  
- 双端 RTC 为 PARTIAL：有设备时加验，无第二机不阻塞单端 UI  

## 4. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `feature/voiceroom/**` · `VoiceRoomRecommendFragment` |
| LiveKit | vendored `tuilivekit` / `atomic_x`（ADR 0006） |
| Go | `ugb-server/internal/party/` |
| 长文 | `docs/05-tuikit-integration.md` |

麦位状态机 / 错误码：**以 party handlers 为准**。
