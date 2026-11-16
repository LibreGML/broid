# ugb-admin — 游个伴 Web 管理后台

> **用途**: 管理端入口、栈、本地开发、构建与自动部署  
> **最后更新**: 2026-11-16  
> **状态**: 最新  
> **方案**: `docs/specs/web-admin-console.md`  
> **基路径**: `/ugb-admin/` · API：`/ugb-api/api/ugb/admin/*`（Vite 代理至 `https://minip.jsxzygb.com`）

## 栈

React 19 · Vite 8 · TypeScript · Ant Design 5（`cssVar` Design Token）· TanStack Query 5 · Zustand · React Router 7 · ECharts（按需注册）· Axios

设计体系：Material Design 3 Expressive。色板用 OKLCH 生成 MD3 tonal 调色板（`src/theme/tonal.ts` / `schemes.ts`），运行时写入 `--md-sys-color-*` 并映射到 AntD token（`src/theme/antdTheme.ts`）。形状 / 动效 / 高程 token 见 `src/styles/tokens.css`。

## 本地

```powershell
cd ugb-admin
npm install
npm run dev
# http://localhost:5173/ugb-admin/
```

**仅真实 API**（已移除 Mock）。登录使用服务端引导账号，见运维交接；支持 MFA 二次验证。

响应信封：`{ data, meta }` 成功 · `{ error: { code, message } }` 失败 · 鉴权 `Authorization: Bearer <token>`。

## 信息架构

侧栏 14 个一级域、约 70 条路由集中声明在 `src/shell/nav.ts`，列表页由 `src/pages/resources.tsx` 的声明式注册表驱动 `ResourcePage`；高频页（用户 / 工作台 / 经营看板 / 客服台）为独立组件。全站唯一表格体系 `src/components/DataTable.tsx`：表体独立滚动、底栏分页不遮内容、支持全屏与列设置。

## 主题

三套主题（极光紫 `aurora` / 深海蓝 `ocean` / 青峦绿 `verdant`）× 明暗（可跟随系统），默认 `aurora`。顶栏「主题」弹层切换，或命令面板（Ctrl+K）跳转页面。

## 构建 / 验证

```powershell
npm run build
npm run preview
```

```bash
# CI 权威（国内镜像 + 重试）
bash scripts/build/verify-admin.sh
# 内部：scripts/ci/npm-cn.sh → npmmirror；断言 base='/ugb-admin/'
# npm audit 默认告警；UGB_NPM_AUDIT_STRICT=1 才硬失败
```

## 部署 / CI·CD

| 通道 | 命令 / 工作流 |
|---|---|
| 本机 | `scripts/deploy/deploy-admin.ps1` |
| Runner | `scripts/deploy/deploy-admin.sh` |
| 自动 | `.gitea/workflows/pipeline-admin.yml`（main + paths → CI 绿后 CD） |
| 冒烟 | `https://minip.jsxzygb.com/ugb-admin/` → 200/304 |

运维：`docs/ops/gitea-actions.md` · 导航 `docs/00-INDEX.md` §B4a。
