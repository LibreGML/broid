# Spec · 私聊与 IM

> **ROLE**: 聊天/会话/反应/Markdown/闪照/删除动效改动前必读  
> **READ_WHEN**: 改 `ChatActivity`、`MessageFragment`、TIM 封装、气泡渲染  
> **最后更新**: 2026-11-16  
> **FACT_CHECK**: 对照 `ChatLimitedMarkdown` · `ChatTaskList` · `ChatQuoteFormat` · `ChatActivity`  
> **配对**: `docs/05-tuikit-integration.md` · ADR `0006` · 仓根 `README` §3.5

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为总表 |
| §3 | **有限 Markdown + 特殊格式（权威）** |
| §4 | 主题 |
| §5 | 已知坑 |
| §6 | 验证 |
| §7 | 权威源码 |

## 1. 范围

私聊 UI、会话列表、引用、贴表情/反应条、**有限 Markdown / 任务清单 / 剧透 / 链接预览**、闪照、消息编辑、正在输入、删除沙粒动效、ChatTheme、随心涂鸦。

## 2. 当前行为总表

| 项 | 状态 |
|---|---|
| `ChatActivity` 图文语表情等 | DONE（预取+骨架；引用内嵌卡；贴表情更多面板列表滚动不关 Sheet；图/视频混合多选≤10） |
| **有限 Markdown** | DONE（Telegram 子集；仅展示端渲染） |
| **GFM 任务清单** | DONE（整段纯清单；仅发送方勾选写回） |
| HTTPS 链接预览 | DONE（OG/`<title>`；无鉴权 HTTPS） |
| 闪照 | DONE（VIP；对端看完即焚；禁截屏；不可转发） |
| 消息编辑 | DONE（已送达普通文本原位 revision；见 `docs/05`） |
| 正在输入 | DONE（`ChatTypingEmitter`） |
| TIM UserSig + 登录 | DONE（6014 有缓解） |
| 会话未读 | DONE |
| 通话 CallKit | PARTIAL |
| 删除沙粒 | DONE（真机逐帧；候选气泡须宽高>0） |
| 历史搜索 | DONE（MD3 + 高亮 + 定位闪） |
| 随心涂鸦 | DONE（`feature/message/doodle`） |

## 3. 有限 Markdown + 特殊格式（权威）

### 3.1 设计原则

1. **发送仍为原文**（TIM / 服务端存原始字符串）；**仅接收 / 展示端**解析渲染。  
2. 风格对齐 **Telegram 子集**，不是完整 CommonMark。  
3. 门禁从严：认不出 → 当纯文本，禁止半渲染毁掉可读性。  
4. 代码围栏 / 行内代码内部 **不再解析** 粗体、剧透等其它标记。

权威实现：`ugb-android/app/src/main/java/ge/mo/lin/feature/mine/ChatLimitedMarkdown.kt`。

### 3.2 支持的 Markdown

| 能力 | 语法 | 行为细节 |
|---|---|---|
| 粗体 | `**文字**` | `StyleSpan` Bold |
| 删除线 | `~~文字~~` | `StrikethroughSpan` |
| 剧透 | `\|\|文字\|\|` | 颗粒蒙层；点按揭开；揭开态本地持久化（`ChatSpoilerRevealStore`） |
| 行内代码 | `` `文字` `` | 成对、**不跨行**；至少两枚反引号才进解析（单 `` ` `` 不当 Markdown） |
| 代码块 | \`\`\` … \`\`\` | 等宽块 + 右内边距；不成对的 \`\`\` 当普通文本吃掉 |
| GFM 表格 | 表头行 + 分隔行 + 数据行 | 分隔列须匹配 `:?-{3,}:?`；对齐：左 / 中(`:---:`) / 右(`---:`)；失败整块回退纯文本；气泡内用 `ChatMarkdownTableView` 可横滑 |

触发嗅探（`looksLike`）：含 `**` / `~~` / `||` / \`\`\` / 成对 `` ` `` / 疑似表分隔行。

### 3.3 GFM 任务清单（特殊格式 · 独立门禁）

实现：`ChatTaskList.kt`（**不是**嵌在任意 Markdown 段落里）。

| 规则 | 值 |
|---|---|
| 识别条件 | **整段消息每一行**都是 `- [ ] text` 或 `- [x] text`（`*`/`+` 亦可作 bullet） |
| 互斥 | 含 \`\`\`、或能被 `ChatQuoteFormat` 解析 → **不**当清单 |
| 上限 | ≤20 项 · 单项正文 ≤200 字 · 禁止空行 |
| 勾选 | **仅发送方**可点；`toggle` 写回统一 `- [ ]/[x] text`；走编辑/revision 唤醒对端刷新 |
| UI | `ChatTaskListView` 卡片（进度 done/total） |

### 3.4 其它特殊 wire / 交互格式

| 格式 | 形态 | 说明 |
|---|---|---|
| 引用回复 | `「引用·昵称：摘要」\n正文` | `ChatQuoteFormat`；兼容旧「引用：…」；预览用 `plainBody` / Markdown `flattenForPreview` |
| HTTPS 链接卡 | 气泡内 URL | `ChatHttpsLinks` 可点 + `ChatLinkPreview` OG 摘要（第三方不带会话 Token） |
| 闪照 | `type=FLASH_IMAGE` · `contentJson.flash=true` · 文案 `[闪照]` | VIP Gate；对端「看完即焚」；己方预览不销毁；禁截屏；**禁止转发** |
| 语音 | 占位 `[语音]` / `[语音消息]` | 不可转发 |
| 贴表情 / 反应 | 消息下反应条 | `ChatReactionPicker` + API reactions |
| 正在输入 | 列表尾 `ChatRow.Typing` | 本地发射 + 对端展示 |
| 双击手势 | 回复 / 其它 | `ChatPrefs.DoubleTapAction` |

### 3.5 明确不支持

斜体 `*…*` / `_…_`、标题 `#`、块引用 `>`、普通无 checkbox 列表、嵌套 HTML、图片 `![]()`、自动目录等。需要扩展时先改本 spec + `ChatLimitedMarkdown` 单测 / 仪器测，再动 UI。

### 3.6 预览降级

引用条、会话预览、历史搜索等场景对表格调用 `flattenForPreview`：压成「表头 · 首行…」单行摘要，避免嵌套横向滚动。

## 4. 主题

「聊天与操作」主题：`ChatThemePalette` / `ChatThemeUi`；相关页应跟随染色（如访客）。输入光标 / 拖拽柄跟主题（`applyEditorChromeToTree`）。

## 5. 已知坑

见 `memory/pitfalls.md`（沙粒 0×0 气泡、TIM 6014）。细节 `docs/05`。  
剧透揭开勿随意 `removeSpan`（重排闪烁）；表格与任务清单门禁失败必须整段纯文本。

## 6. 验证

- 单元 / 仪器：`ChatLimitedMarkdown*` · `ChatInlineCodeSpan*` · `Chat*Sand*` · `Chat*Theme*` · `ChatLinkPreview*`  
- 真机：闭环截图；沙粒删除须逐帧证据；剧透点按揭开；任务清单仅发送方可勾  

## 7. 权威源码

| 侧 | 指针 |
|---|---|
| 气泡 / 会话 | `feature/mine/ChatActivity.kt` |
| Markdown | `ChatLimitedMarkdown.kt` · `ChatMarkdownTableView.kt` · `ChatCodeBlockSpan` · `ChatInlineCodeSpan` |
| 剧透 | `ChatSpoilerSpan.kt` · `ChatSpoilerPersist` · `ChatSpoilerRevealStore` |
| 任务清单 | `ChatTaskList.kt` · `ChatTaskListView.kt` |
| 引用 | `ChatQuoteFormat.kt` |
| 链接 | `ChatHttpsLinks.kt` · `ChatLinkPreview.kt` · `ChatLinkPreviewView.kt` |
| 删除动效 | `ChatSandView` |
| 主题 | `ChatTheme*` · `common/prefs/ChatTheme*` |
| TIM | `common/realtime/` · vendored `tuicallkit`（ADR 0006） |
| Go | `ugb-server/internal/chat/` · `internal/im/` |
| 长文 | `docs/05-tuikit-integration.md` |
