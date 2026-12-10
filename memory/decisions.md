# 决定索引

> **ROLE**: 架构/产品决定的一句话索引；全文在 `docs/adr/`  
> **FACT_CHECK**: 2026-10-23

| ID | 决定 | 理由（摘要） | 全文 |
|---|---|---|---|
| 0001 | 共享库 + 仅增 `ugb_*` | 不破坏 Nest/小程序 | `docs/adr/0001-shared-db-ugb-prefix.md` |
| 0002 | 底栏五 Tab 固定 | 产品主导航稳定 | `docs/adr/0002-bottom-tabs-fixed.md` |
| 0003 | API 同构优先否则 `/api/ugb` | 兼容旧客户端生态并允许扩展 | `docs/adr/0003-api-isomorph-or-ugb-prefix.md` |
| 0004 | 真机 adb，不用模拟器 | 验收贴近生产设备 | `docs/adr/0004-real-device-only.md` |
| 0005 | 商城只认 docs/12 | 避免多稿冲突 | `docs/adr/0005-mall-docs12-authority.md` |
| 0006 | TUIKit 以 vendored 为表面 | 禁仓外平行树 | `docs/adr/0006-tuikit-surface.md` |
| — | SSH 私钥不进仓 | 操作员身份与业务密钥分治 | `docs/ops/credentials-ledger.md` §4 |
| — | yinsheng 证保留、代码未引用 | 灾备存量勿删 | 同台账 §1 |
| — | specs 不维护字段百科 | 权威在 ApiService/handlers | `docs/conventions/vibe-layout.md` §8 |
| — | 密钥灾备在 server-handoff | 换机可恢复 | `server-handoff/MANIFEST.txt` |
| — | Vibe 目录宪法最终版 | 单一事实源 + 按意图分层 | `docs/conventions/vibe-layout.md` |
| — | AI 质量杠强制 | 健壮/高性能/高内聚松耦合；UI 现代圆润 | `docs/conventions/ai-quality-bar.md` |
| — | 所有图片四角圆角 | 截图直角 = FAIL | 质量杠 §5 · `AGENTS` §11 |
| — | 标准返回 = 关于页图标 | `ic_about_back` 无圆底；新页强制 `Widget.Ugb.BackButton` | 质量杠 §5.5 |
| 0007 | 掼蛋真·2v2 + 通用匹配骨架 | 旧 cards 冻结；配对锁 `ugb_match_queue_lock` 行；房号/组队 marker 分开；进贡首期自动 | `docs/adr/0007-guandan-2v2-matchmaking.md` · `docs/specs/guandan-2v2.md` §11 |
| 0008 | 私聊 1v1 短会话生命周期 | 邀请 10m / SoftClose 30m / Idle 30m；新邀请顶替；Rematch 新 ID；Invite pair 锁 | `docs/adr/0008-dual-game-session-lifecycle.md` · `docs/specs/games.md` §2.5 |
| 0009 | 商城全站 U 币购 + 商家人民币结算 | 推翻「仅官方扣钻 / 入驻店人民币代收」；用户只扣 U 币，平台结人民币；迁移 `000109` | `docs/adr/0009-mall-merchant-u-coin.md` · `docs/12` |
| 0010 | 指标用 client_golang，访问在 nginx 层收紧 | 手写指标无标签，双副本计数器经 LB 来回跳；标签只用有界取值，Prometheus 默认配置可抓；公网 403 | `docs/adr/0010-prometheus-metrics-endpoint.md` · `docs/ops/prometheus-metrics.md` |
| 0012 | 前台会话与在线状态走一个 WebSocket | 多设备独立租约，首次快照及跨副本推送 | `docs/adr/0012-realtime-presence.md` |
