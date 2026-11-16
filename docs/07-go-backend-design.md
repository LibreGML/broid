# 07 · ugb-server 后端（架构 / 同构 / 安全 / 部署）

> **用途**: 写或部署 Go 后端的唯一总规  
> **适用对象**: 任何 `ugb-server` 改动；生产发布前  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **可信度**: 高（Go **1.26.10** · schema **112** ← `embed.go`）  
> **配对**: 动库必加读 `docs/08`；自部署 `docs/workflow/server-autodeploy.md`；CI/CD `docs/ops/gitea-actions.md`；安全总表 `docs/conventions/ai-manual.md` §3

开篇三句：后端架构、同构策略与部署红线。行为变更 = **本会话自部署**（§7.5），零请示；合入 `main` 后 `pipeline-server` 再跑同构 bash CD。总章程 `docs/workflow/ai-full-automation.md`。读完应能按模块落代码并走部署闭环。

---

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 架构 |
| §2 | 同构与自由扩展 |
| §3 | 模块地图 |
| §4 | 安全与边界 |
| §5 | 迁移 |
| §6 | 配置键 |
| §7 | 部署与红线 |
| §8 | 完成定义 |

---

## 1. 架构

```
Client(ugb-android)
  → https://minip.jsxzygb.com/ugb-api/   (OpenResty)
  → 127.0.0.1:8080  ugb-server (Docker)
       ├─ MySQL yougeban（Go 全权：历史表 + ugb_*）
       └─ Redis（UGB 独立 DB/前缀，见 docs/08）
```

原则：

- 同一用户（同手机号）= 同一 `User` 行  
- **原 Nest / yougeban-api / 小程序栈已下线**；现网只服务 App，勿再按「共库迁就」设计  
- 新能力优先 `ugb_*`；历史表结构变更走迁移（`docs/08`）  
- 响应统一走 `internal/server/response`（或项目既有 envelope）；禁 handler 自造格式  

---

## 2. API 形状

| 情况 | 规则 |
|---|---|
| 已有 `/api/...` 路径 | 保持稳定；字段以 handler + `ApiService.kt` 为准 |
| 新能力 | 推荐 `/api/ugb/...` + `ugb_` 表 |
| 扩展 | 加新列/新表；勿 silently 改旧字段语义 |

---

## 3. 模块地图

注册入口：`cmd/server/main.go`。

| 域 | 包 | 前缀/要点 |
|---|---|---|
| 认证 | `auth` | `/api/auth/*` sms/password/refresh |
| 用户 | `user` `relation` `social` | `/api/users/*` 等 |
| 语音房 | `party` | `/api/party/*` |
| 会话/IM | `chat` `im` `sticker` | conversations + usersig + callback |
| 广场 | `trend` `post` | `/api/ugb/trends` 等（`family`/圈子已下线） |
| 商业 | `gift` `wallet` `vip` `mine` `home` `pay` `mall` | 礼物钱包会员商城支付 |
| 匹配/其它 | `fate` `notice` `cs` `upload` `geo` `presence` `office` | presence 在线；office 官网计数 |
| 游戏 | `gomoku` `littlego` `mines` `cards` `fight` `drawguess` `minigame` `pool` | 双人局 / 台球 |
| 掼蛋 2v2 | `guandan` `matchmaking` | 大厅桌 + 匹配（ADR 0007；旧 `cards` 冻结） |
| 管理端 | `admin` | `/api/ugb/admin/*` |
| 基建 | `config` `server` `store` `risk` `schema_guard` `cos` `sensitive` | — |

工具命令：`cmd/migrate`、`cmd/imcleanup`。

---

## 4. 安全与边界

| 主题 | 要求 |
|---|---|
| 鉴权 | 用户 API：`RequireAuth`；回调：token/签名校验；管理：独立 token（如 `UGB_MALL_ADMIN_TOKEN`） |
| ID | 业务 ID int64；对外 JSON 大整数用 string 若客户端需要；TIM wire 与业务 ID 分离 |
| 支付 | 金额服务端算；通知 URL 验签；幂等落单 |
| 上传 | 图/音仍8MiB；动态额外支持单MP4≤64MiB，验证视频轨道；仅上传路由65MiB body/120秒期限；存 `UGB_MEDIA_DIR`，视频GET支持Range |
| 评论媒体 | POST /api/ugb/trends/:id/comments可选media={type:IMAGE或AUDIO,url,durationSeconds}，响应追加media及精确原始正文text（媒体无文字时为空）；content为旧客户端保留原文/占位，新客户端隐藏无正文的标签，图文单条发送。图片限本人trend、语音限本人公开trend_voice，拒绝私聊文件；文字≤200、时长元数据1–60秒、文件≤8MiB。既有content VARCHAR(500)内有界envelope、无迁移；当前65e3e5b1为兼容基座，详见docs/14-ui-motion.md§35 |
| 评论头像 | 评论与回复返回avatarUrl；User.avatarId→有效且未软删PlatformAvatar，与动态/资料同源，随当前头像更新。LEFT JOIN缺头像不丢评论，删除根占位也返回当前作者头像；无共享表结构变更。docs/14-ui-motion.md§36 |
| 评论删除 | DELETE /api/ugb/trends/:id/comments/:commentId：仅本人，错误归属/资源统一404；先动态后评论行锁，软删除本条与计数同事务、重复幂等。根评论删除保留正常回复，返回无媒体的deleted占位，回复全删后移除空占位；根作者不能删别人回复。新服务器回退须保留这些语义，不直接退旧解码/查询逻辑；docs/14-ui-motion.md§35 |
| 动态视频附件 | `mediaJson` 保持URL字符串数组：历史单视频 `[videoUrl]`；新版单视频 `[videoUrl, posterImageUrl]`，第二项为客户端提取并通过现有trend图片上传接口保存的JPEG封面，不作为第二个独立附件展示；普通图片数组保持原样。发布/列表/详情/话题共用解析；旧视频无封面时Android有界提帧回退 |
| 动态视频流式副本 | 仅公开trend MP4的GET/HEAD可选`ugb_stream=1`。短SDR高码率/非H264视频≤30秒/32MiB生成H264最长1280/30fps副本；低码率H264、长视频和HDR只重封装；音轨复制，原文件/媒体行不改。私有临时缓存单并发、最多4文件/96MiB、15秒任务，同key合并等待；失败503/no-store/Retry-After，客户端完整重开原画地址，禁止一个Range URL混用两种字节。原画按钮保留；私有资源/外域不启用，见`docs/14-ui-motion.md` §24 |
| 公开头像嵌图 | 预设头像及已校验的公开avatar图片GET/HEAD为CORP cross-origin，供本地会员H5加载；其它媒体/API/失败响应保留same-site，不增加ACAO或放宽鉴权 |
| 短信 | `dev` 仅联调；生产切真实通道前勿当已上线 |
| 限流/风控 | 走既有 `risk`/中间件；改登录接口需防刷 |
| 错误 | 稳定 error code；不回堆栈/密钥 |
| 并发 | 进房、签到、支付回调、游戏 accept 必须幂等或事务 |

边界用例最低集：未登录、过期 token、重复点击、空 body、超大上传、错误 gameId、非对局成员操作。

---

## 5. 迁移

| 项 | 值 |
|---|---|
| 表 | `ugb_schema_migrations` |
| 当前版本 | **112**（`migrations/embed.go` → `LatestVersion`；以源码为准） |
| 迁移来源下限 | `MinMigrationVersion=73` |
| 运行守卫 | `MinRuntimeVersion=74` · `MaxRuntimeVersion=112` |
| 文件 | `migrations/NNNNNN_*.up.sql`（embed；部署脚本校验 Latest） |
| 纪律 | 新表优先 `ugb_*`；历史表变更走迁移；`verify-server` 校验 embed 与最高 sql 一致 |

加迁移步骤：写 `.up.sql` → bump `LatestVersion`（必要时抬 `MaxRuntimeVersion`）→ `verify-server` → **本会话自部署** → 生产 `.schema-version` 对齐。启用新鉴权/幂等语义后须推进最低回滚/运行版本，不能只按 schema 判断状态兼容。历史 Wave0 基座叙述已过时，**只认 `embed.go` 常量**。

---

## 6. 配置键（只列名）

核心：`UGB_MYSQL_DSN` `UGB_REDIS_*` `UGB_JWT_*` `UGB_AUTH_HMAC_SECRET`  
IM：`TENCENT_IM_*`  
支付：`UGB_WECHAT_PAY_*`  
媒体：`UGB_MEDIA_*` `UGB_PLATFORM_AVATAR_DIR`  
短信：`UGB_SMS_PROVIDER` `UGB_SMS_DEV_FIXED_CODE`  
其它：`UGB_MALL_ADMIN_TOKEN` `FEATURE_*` `TENCENT_MAP_*`  

值只存在于服务器/本地 `.env` 与 `server-handoff/`。

---

## 7. 部署与红线

### 7.1 现状

| 项 | 值 |
|---|---|
| 主机 | `root@124.220.198.219`（换机后改 deploy 脚本） |
| 仓根入口 | `scripts/deploy/deploy-server.ps1`（本机）· **`deploy-server.sh`（Actions 权威）** |
| 实现 | 本地/CI 调 `ugb-server/deploy/deploy.ps1` 或打包 → 远端 `ugb_deploy.sh` |
| 自动 CD | `.gitea/workflows/pipeline-server.yml`（main + paths · CI 绿后） |
| **发布策略** | **逐台滚动零停机**：摘 upstream → 排水 → `--no-deps` 重建单副本 → 回挂 → 换另一台；失败滚动回滚 |
| 排水 | `UGB_ROLL_DRAIN_SEC`（默认 **15**s）；LB `proxy_next_upstream` 遇 502/503 自动打另一台 |
| 运行目录 | `/opt/200gb-ssd/ugb-server`（`.env` + compose + certs） |
| 源码构建 | `/opt/200gb-ssd/ugb-server/releases/<release>/src`；每次独立 staging |
| 端口 | `127.0.0.1:8080`（双副本 + lb，见 `deploy/lb.conf`） |
| 公网 | `https://minip.jsxzygb.com/ugb-api/` |
| 网络 | Docker `1panel-network` |
| 卷 | `ugb-media`；证书 `./certs/wechat` |
| schema | 生产 `.schema-version` 应对齐 `LatestVersion`（现网 **112**）；**迁移必须向前兼容**（滚动中新旧镜像短暂并存） |

### 7.2 红线

1. 勿毁 OpenResty / 生产数据；Nest/小程序栈已下线，勿再为其加约束  
2. 只维护 UGB 相关 OpenResty 配置（`ugb-api.conf` 等）  
3. 稳定入口 `bash /opt/200gb-ssd/ugb-server/deploy/ugb_deploy.sh --rollback [release]` 恢复上一发布镜像/compose/UGB代理；必须复验就绪，失败明确报告；`.current-release`/`.previous-release`与`.last-good-image`原子推进。
4. 不在部署日志打印密钥  

### 7.3 换机最小集

见 `server-handoff/MANIFEST.txt`：`.env`、certs、deploy 脚本、proxy conf；业务数据可选。

---

## 8. 完成定义

后端任务完成 = `verify-server` 绿 + **（行为变）本会话强制自部署**（`deploy-server.ps1` / `.sh`，见 `server-autodeploy.md` / `AGENTS` §7.5）+ `/ready` 与相关 API 冒烟 + `PROGRESS` DELTA 已写（含 release id）+ migrate 版本一致。

**禁止**：只本地 verify 就声称完成；「等 Gitea 跑就行」代替本会话交付；把文档里「危险」理解成「等用户下令再部署」；`--package-only` / `-PackageOnly` 当交付。
