# 工程地图（坐标摘要）

> **用途**: 迷路时的路径速查；**任务路由以 INDEX 为准**  
> **适用对象**: 不知改哪个目录时  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高  
> **权威**: 导航 → `docs/00-INDEX.md`；目录 → `docs/conventions/vibe-layout.md`；精定位 → `docs/FILE-LOCATOR.md`

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 任务摘要（详查 INDEX §B） |
| §2 | 树摘要 |
| §3 | 客户端坐标 |
| §4 | 服务端坐标 |
| §5 | 管理端 / 压测 / 换机 |

## 1. 任务摘要

| 事 | 先读 | 落点 |
|---|---|---|
| Tab / 页面 UI | spec + 质量杠 §5 + **闭环** | `ugb-android/.../feature/<域>` |
| 交友列表滚动 / 筛选 | 质量杠 + 闭环 | `feature/friend` · `fragment_friend_tab.xml` |
| 我的页间距 / 资料 | `specs/profile-mine.md` | `feature/mine` · `fragment_mine.xml` |
| 接口 / 加表 | `docs/07` · `docs/08` | `ugb-server/internal/<域>` + `migrations/` |
| IM / 通话 / 语聊 | `docs/05` + ADR 0006 | `common/realtime` + vendored |
| 商城 | **`docs/12`** | `feature/mall` + `internal/mall` |
| 玩法 | `docs/specs/games.md` | `feature/game/**` · `internal/{gomoku,littlego,...}` |
| 管理后台 | `specs/web-admin-console.md` | `ugb-admin/src/` · `deploy-admin.ps1` |
| **产品官网** | `ugb-office/README.md` · INDEX §F3b | `ugb-office/src/` · `deploy-office.ps1` |
| 高并发 / 压测 | `specs/high-concurrency.md` · 并发报告 | `scripts/stress/` · `docs/ops/concurrency-report-2026-11-02.md` |
| 部署 / 换机 | `docs/ops/disaster-recovery.md` | `ugb-server/deploy/` · `server-handoff/` |
| **Gitea 自动 CI/CD** | INDEX **§B4a** · `ops/gitea-actions.md` | `.gitea/workflows/` · `scripts/ci/` · `scripts/deploy/*.sh` |
| **生产机目录** | INDEX **§F6** · FILE-LOCATOR §7.4 | `/opt/200gb-cvm/...` |
| 安全 | `ai-manual` + `docs/13` / `13a` | 依波次 |
| **找不到具体文件** | `docs/FILE-LOCATOR.md` | 关键词 / Activity / internal / **§8 CI** / 生产机 |
| iOS 复刻 | `ugb-ios/REPLICA_SPEC.md` · `FILE_INDEX.md` | 仅 `ugb-ios/` |

## 2. 树摘要

权威全树：`vibe-layout.md` §2。

```
AGENTS.md · CLAUDE.md · PROGRESS.md · README.md
.gitea/workflows/（五条 pipeline）
docs/（含 00-INDEX · FILE-LOCATOR）· memory/ · reference/ · scripts/ · evidence/
ugb-android/ · ugb-server/ · ugb-admin/ · ugb-office/ · ugb-ios/ · server-handoff/
tools/（本机压测二进制，gitignore）
.agents/（skills · cursor · claude · codex；禁仓根再建三目录）
```

勿恢复：`cucu_*` / `yougeban` / `TUIKit_Android` / `info` / `wepay`。

## 3. 客户端

| 项 | 值 |
|---|---|
| 包名 | `ge.mo.lin` |
| 主工程 | `ugb-android/app/` |
| Feature | `login friend trend main message mine voiceroom game mall gift web`（`family`/圈子已下线） |
| Common | `auth base config data location media model navigation network prefs presence realtime security storage ui util widget` |
| 网络 / TIM | `common/network` · `common/realtime` |
| Vendored | `tuicallkit` · `tuilivekit` · `atomic_x` |
| API | `https://minip.jsxzygb.com/ugb-api` |
| SDK | min 24 · compile/target 见 `app/build.gradle.kts`（AGP 现用 compile 37 档） |
| 正式包 | `:app:assembleRelease` → 托管 `minip.jsxzygb.com/download/`（非 GitHub） |

## 4. 服务端

| 项 | 值 |
|---|---|
| 入口 | `ugb-server/cmd/server` |
| 业务 | `internal/{auth,user,party,chat,im,trend,gift,wallet,vip,mall,pay,notice,home,admin,cs,presence,office,...}` |
| 玩法 | `internal/{gomoku,littlego,mines,drawguess,fight,minigame,pool,fate,guandan,matchmaking}`（旧 `cards` 冻结） |
| 迁移 | `migrations/` · `LatestVersion` ← `embed.go`（现网 **112**） |
| 配置上限 | MySQL MaxOpen ≤24；Redis pool ≤128（生产常用 16 / 64） |
| 部署 | `ugb-server/deploy/`（含 `nginx-main.conf` · `lb.conf` keepalive 2048） |
| 现网形态 | `ugb-api` + `ugb-api-2` + lb `ugb-server` · 运行根 `/opt/200gb-ssd/ugb-server/` |
| 正式 APK | 服务器 `/download/GemorinIM-android-latest.apk`（非 GitHub） |

## 5. 管理端 / 官网 / 压测 / 换机 / iOS

| 项 | 路径 |
|---|---|
| Admin | `ugb-admin/` · 现网 `/ugb-admin/` · `deploy-admin.ps1` / `.sh` |
| **官网** | `ugb-office/` · 现网 `/` · `deploy-office.ps1` / `.sh` · 文案 `src/data/site.ts` |
| **Actions** | `.gitea/workflows/` · FILE-LOCATOR §8 |
| 压测脚本 | `scripts/stress/` |
| 并发报告 | `docs/ops/concurrency-report-2026-11-02.md` |
| 压测台账 | `server-handoff/stress/<stamp>/` |
| 换机 | `docs/ops/disaster-recovery.md` · `credentials-ledger.md` · `server-handoff/MANIFEST.txt` |
| **生产机目录** | INDEX §F6 · FILE-LOCATOR §7.4 |
| iOS | `ugb-ios/` · INDEX §B8 · `docs/FILE-LOCATOR.md` §6 |

## 6. 精定位

| 层 | 文件 |
|---|---|
| 任务 | `docs/00-INDEX.md` |
| 文件级 | `docs/FILE-LOCATOR.md` |
| 现象 | `docs/ops/code-map.md` |
| iOS 内 | `ugb-ios/FILE_INDEX.md` |
