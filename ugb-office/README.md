# ugb-office · 游个伴官网

UGB / 游个伴产品官网。视觉与动效语言对齐 Nuance 风格作品集站：奶油纸感底、衬线标题、胶囊导航、Lenis 平滑滚动、Framer Motion 进场、横向 ticker、FAQ 手风琴、Hero 涂鸦画板。

## 开发

```powershell
cd ugb-office
npm install
npm run dev
```

## 构建

```powershell
npm run build
npm run preview
```

## 路由

| 路径 | 说明 |
|------|------|
| `/` | 首页长页 |
| `/features` | 核心能力索引 |
| `/features/:slug` | 能力深潜（voice-room / social-match / square-feed / im-chat） |
| `/about` | 关于游个伴 |

文案集中在 `src/data/`。
