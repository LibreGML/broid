# ugb-android · Agent 模块卡

> **用途**: 客户端改动入口卡  
> **最后更新**: 2026-11-16  
> **状态**: 最新

完整说明见同目录 `README.md`。全局：`docs/00-INDEX.md` → 根 `AGENTS.md`。

| 项 | 值 |
|---|---|
| applicationId | `ge.mo.lin` |
| 主码 | `app/src/main/java/ge/mo/lin/` |
| 构建 | Gradle **9.5** · AGP **9.3.2** · daemon JDK **21** |
| 验证 | `scripts/android/*` 闭环 + `verify-android.ps1` / **`.sh`（CI）** |
| 可见 UI | **强制**真机闭环（`android-autonomous-loop.md`） |
| 质量/UI | `docs/conventions/ai-quality-bar.md`（圆角图；`Widget.Ugb.BackButton`） |
| CI/CD | `pipeline-android.yml` → CI 无正式 jks；main CD 用 Secrets 签名 APK |
| 规格 | `docs/specs/*` |
| 定位图 | `docs/ops/code-map.md` §1 · FILE-LOCATOR §2–§3 |
