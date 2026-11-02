# 领域词汇

> **ROLE**: 仓库内术语速查  
> **FACT_CHECK**: 2026-10-23

| 词 | 含义 |
|---|---|
| UGB / 游个伴 | 本产品；仓库主工程 `ugb-android` + `ugb-server` |
| Nest / yougeban-api | 既有小程序后端；同机共享库；**禁止改其容器** |
| `ugb_*` | UGB 自有表/对象前缀 |
| TIM | 腾讯云 IM；客户端 `common/realtime` |
| wire ID | TIM 侧账号形如 `{gen}_u_{id}`；与业务 userId 区分 |
| UserSig | TIM 登录签名；禁止写入文档 |
| TUIKit vendored | 已打进 `ugb-android` 的 `tuicallkit`/`tuilivekit`/`atomic_x` |
| ChatTheme | 「聊天与操作」主题色板（`ChatThemePalette`） |
| envelope | 后端统一响应包装；改之须同步 Android DTO |
| LatestVersion | `ugb-server/migrations/embed.go` 迁移上限 |
| server-handoff | 换机用 `.env`/证书/反代快照 |
| N 系列 | 收官阶段：功能完善 + 界面迭代（见 roadmap） |
| 质量杠 | `docs/conventions/ai-quality-bar.md`：代码/架构/性能/UI 强制水准 |
| 图片四角圆角 | 凡用户可见位图四角须圆角；截图直角 = 闭环 FAIL |
| 标准返回 | `ic_about_back` + 透明底；`Widget.Ugb.BackButton` / `include_ugb_back_button`；禁圆底 |
