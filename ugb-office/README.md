# ugb-office · 游个伴官网

> **用途**: 产品官网入口、本地开发、构建与自动部署  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **现网**: `https://minip.jsxzygb.com/`（域名根；**不得覆盖** `/ugb-admin/` · `/download/`）

UGB / 游个伴产品官网。视觉与动效语言对齐 Nuance 风格作品集站：奶油纸感底、衬线标题、胶囊导航、Lenis 平滑滚动、Framer Motion 进场、横向 ticker、FAQ 手风琴、Hero 涂鸦画板。

文案 / 下载链权威：`src/data/site.ts`（含 `brand.downloadUrl` → 正式 APK）。

## 开发

```powershell
cd ugb-office
npm install
npm run dev
```

## 构建 / 验证

```powershell
npm run build
npm run preview
```

```bash
# CI 权威
bash scripts/build/verify-office.sh
# 内部：scripts/ci/npm-cn.sh（npmmirror + npm ci 重试）
```

## 路由

| 路径 | 说明 |
|------|------|
| `/` | 首页长页 |
| `/features` | 核心能力索引 |
| `/features/:slug` | 能力深潜（voice-room / social-match / square-feed / im-chat） |
| `/about` | 关于游个伴 |

文案集中在 `src/data/`。

## 部署 / CI·CD

| 通道 | 命令 / 工作流 |
|---|---|
| 本机 | `scripts/deploy/deploy-office.ps1` |
| Runner | `scripts/deploy/deploy-office.sh`（**rsync exclude** `ugb-admin/` `download/` `404.html`） |
| 自动 | `.gitea/workflows/pipeline-office.yml`（main + paths → CI 绿后 CD） |
| 冒烟 | `GET /` → 200/304；确认 admin/download 仍在 |

运维：`docs/ops/gitea-actions.md` · 导航 `docs/00-INDEX.md` §B4a / §F3b。
