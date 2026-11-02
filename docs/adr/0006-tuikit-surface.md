# ADR 0006 · TUIKit / CallKit / LiveKit 以 vendored 模块为表面

> **STATUS**: Accepted  
> **FACT_CHECK**: 2026-10-23

## 背景

历史独立树 `TUIKit_Android` 等已从工作区移除；IM / 通话 / 语聊能力以 `ugb-android` 内 vendored 模块 + `common/realtime` 封装交付。

## 决定

1. **集成表面**：`tuicallkit/`、`tuilivekit/`、`atomic_x/`（及 App 内 TIM 封装）为唯一客户端集成面。  
2. **长文权威**：行为与踩坑见 `docs/05-tuikit-integration.md`；规格索引见 `docs/specs/chat-im.md` / `voiceroom.md`。  
3. **禁止**：再引入仓外平行 TUIKit 树作为构建依赖；禁止恢复已删历史目录名。

## 后果

改通话/语聊/气泡定制 → 先读 `docs/05`，再改 vendored 或 `common/realtime`；架构争论以本 ADR + docs/05 为准。
