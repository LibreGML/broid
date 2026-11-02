# 踩过的坑

> **ROLE**: 避免重复踩坑；写清现象→根因→对策  
> **FACT_CHECK**: 2026-10-24

| 现象 | 根因 | 对策 |
|---|---|---|
| 后端改完未上线、等用户催部署 | 文档把 deploy 标「危险」、完成定义只写 verify/冒烟，Agent 当成「别碰生产」 | **§6.5 零干预 + §7.5**：行为变 → 本会话自部署；不问「要不要部署」；见 `ai-full-automation.md` / `server-autodeploy.md` |
| 改功能过程不停问卷/请示 | 缺总章程，把「谨慎」理解成「先问人」 | 开发默认全自动自决；仅 NEVER/仓外 BLOCKED/主机不可达/用户叫停可停；见 `ai-full-automation.md` |
| 消息删除「没有沙粒」像直接消失 | `visibleBubble()` 拿到 VISIBLE 但 **0×0** 的 media 空壳；或等 API 返回再播 | 候选须 width/height>0；先抽帧播沙粒再删列表/再打 API |
| TIM 发消息 6014 | SDK 尚未 LOGGED_IN | 先保证登录态再发；见 `docs/05` |
| 大用户 ID 错乱 | Java/Kotlin Long 截断 | Android 全程 String |
| PowerShell 内联 Python/引号断裂 | PS 5.1 解析与转义 | 脚本落盘再执行；参考 `reference/powershell-5.1-syntax-reference.md` |
| 自动化进不了访客页 | `VisitorsActivity` 可能未 exported | 从「我的」UI 点击进入 |
| 底栏 tap Y 不准 | 不同机分辨率；tab 文案中心约 y=1258@720p | 先 `uiautomator dump` 再点 |
| 安全/仪器「假绿」 | adb 退出码 0 但 JUnit 失败 | 检查 JUnit 结果文件，勿只看 adb code |
| 依赖审计误报 | OSV 查询失败 | `scripts/waved-osv-audit.py`：查询失败不得计无漏洞 |
