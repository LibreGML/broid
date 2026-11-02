# Spec · 私聊与 IM

> **ROLE**: 聊天/会话/反应/删除动效改动前必读  
> **READ_WHEN**: 改 `ChatActivity`、`MessageFragment`、TIM 封装  
> **FACT_CHECK**: 2026-10-23  
> **配对**: `docs/05-tuikit-integration.md` · ADR `0006`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | 主题 |
| §4 | 已知坑 |
| §5 | 验证 |
| §6 | 权威源码 |

## 1. 范围

私聊 UI、会话列表、引用、贴表情/反应条、消息删除沙粒动效、ChatTheme。

## 2. 当前行为（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| `ChatActivity` 图文语表情等 | DONE（预取+骨架；引用内嵌卡；贴表情更多面板列表滚动不关 Sheet；图/视频混合多选≤10） |
| TIM UserSig + 登录 | DONE（6014 有缓解） |
| 会话未读 | DONE |
| 通话 CallKit | PARTIAL |
| 删除沙粒 | DONE（真机逐帧；候选气泡须宽高>0） |

## 3. 主题

「聊天与操作」主题：`ChatThemePalette` / `ChatThemeUi`；相关页应跟随染色（如访客）。

## 4. 已知坑

见 `memory/pitfalls.md`（沙粒 0×0 气泡、TIM 6014）。细节 `docs/05`。

## 5. 验证

- 仪器测：`Chat*Sand*` / `Chat*Theme*` 等 androidTest  
- 真机：闭环截图；沙粒删除须逐帧证据  

## 6. 权威源码

| 侧 | 指针 |
|---|---|
| UI | `feature/mine/ChatActivity.kt` · `ChatSandView` · `ChatTheme*` |
| TIM | `common/realtime/` · vendored `tuicallkit`（ADR 0006） |
| Go | `ugb-server/internal/chat/` · `internal/im/` |
| 长文 | `docs/05-tuikit-integration.md` |
