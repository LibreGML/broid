export const brand = {
  name: "游个伴",
  shortName: "UGB",
  company: "游个伴",
  tagline: "为有趣而相遇",
  email: "hello@yougeban.com",
  downloadUrl:
    "https://github.com/LibreGML/broid/releases/tag/v1.0.1-20261102-1855",
  downloadLabel: "下载 Android",
};

export const heroChips = [
  { text: "找搭子", tone: "gold" },
  { text: "开房聊", tone: "cyan" },
  { text: "刷同城", tone: "warm" },
  { text: "开黑局", tone: "mint" },
  { text: "聊私信", tone: "gold" },
] as const;

export const heroCopy = {
  brand: "游个伴",
  line: "为有趣而相遇",
  bio: "交友 · 广场 · 语聊 · 消息 · 一起玩。真机界面如下。",
};

export const deviceShots = [
  {
    id: "chat-themes",
    title: "五套聊天主题",
    caption: "一键换色，自动保存",
    device: "/assets/devices/chat-themes-device.png",
  },
  {
    id: "chat-markdown",
    title: "Markdown 私聊",
    caption: "代码块 · 粗体 · 删除线",
    device: "/assets/devices/chat-markdown-device.png",
  },
  {
    id: "chat-actions",
    title: "消息操作",
    caption: "引用 · 贴表情 · 编辑",
    device: "/assets/devices/chat-actions-device.png",
  },
  {
    id: "chat-gifts",
    title: "礼物面板",
    caption: "U币直接送出",
    device: "/assets/devices/chat-gifts-device.png",
  },
  {
    id: "square-feed",
    title: "广场动态",
    caption: "关注 · 动态 · 同城",
    device: "/assets/devices/square-feed-device.png",
  },
  {
    id: "home",
    title: "首页语聊",
    caption: "搜房 · 建房 · 匹配",
    device: "/assets/devices/home-device.png",
  },
  {
    id: "match",
    title: "随缘匹配",
    caption: "真随机相遇",
    device: "/assets/devices/match-device.png",
  },
  {
    id: "messages",
    title: "消息列表",
    caption: "聊天 · 好友 · 已读",
    device: "/assets/devices/messages-device.png",
  },
  {
    id: "chat",
    title: "私聊会话",
    caption: "图文语音 · 一起玩",
    device: "/assets/devices/chat-device.png",
  },
  {
    id: "about",
    title: "关于",
    caption: "为有趣而相遇",
    device: "/assets/devices/about-device.png",
  },
];

export const tickerSkills = [
  "交友",
  "语聊房",
  "广场",
  "同城",
  "私聊",
  "一起玩",
  "掼蛋",
  "标枪",
  "访客",
  "会员",
  "U币",
  "礼物",
  "Markdown",
  "聊天主题",
];

export const sectionCopy = {
  aboutLabel: "产品",
  servicesLabel: "主线",
  servicesTitle: "五条路径，一次走完",
  worksLabel: "功能",
  worksTitle: "四条主能力讲清楚",
  worksSub: "语聊 · 交友 · 广场 · 消息。真机截图与路径都在本页。",
  expertiseLabel: "底座",
  expertiseTitle: "为什么稳",
  testimonialsLabel: "场景",
  testimonialsTitle: "房里 · 私聊 · 同城",
  testimonialsSub: "每天在走的路径。",
  faqLabel: "问答",
  faqTitle: "下载前",
  faqLede: "平台、安全、合作。",
  contactLabel: "联系",
  devicesLabel: "真机",
  devicesTitle: "整机预览",
  devicesSub: "App 全部关键截图。左右滑动切换。",
};

export const services = [
  {
    title: "交友",
    body: "卡片筛选，点一起玩直接开局。",
    icon: "match",
  },
  {
    title: "语聊房",
    body: "刷房卡、搜索进房、上麦互动。",
    icon: "voice",
  },
  {
    title: "广场",
    body: "关注 / 动态 / 同城。图文先审后显。",
    icon: "feed",
  },
  {
    title: "消息",
    body: "Markdown、贴表情、五套主题。",
    icon: "chat",
  },
  {
    title: "一起玩",
    body: "私聊拉起掼蛋、标枪对决。",
    icon: "profile",
  },
  {
    title: "我的",
    body: "资料、访客、钱包、会员。",
    icon: "wallet",
  },
];

export const featureCards = [
  {
    slug: "voice-room",
    title: "语聊房",
    summary: "房卡发现、进房上麦、礼物互动。",
    tags: ["语聊", "麦位", "礼物"],
    cover: "/assets/devices/home-device.png",
    metaType: "首页",
    metaTime: "真机",
  },
  {
    slug: "social-match",
    title: "交友匹配",
    summary: "卡片流 + 一起玩，认识有下一步。",
    tags: ["交友", "筛选", "一起玩"],
    cover: "/assets/devices/match-device.png",
    metaType: "交友",
    metaTime: "真机",
  },
  {
    slug: "square-feed",
    title: "广场动态",
    summary: "关注 · 动态 · 同城，内容遇见人。",
    tags: ["广场", "同城", "审核"],
    cover: "/assets/devices/square-feed-device.png",
    metaType: "广场",
    metaTime: "真机",
  },
  {
    slug: "im-chat",
    title: "消息私聊",
    summary: "主题、Markdown、贴表情、礼物。",
    tags: ["IM", "主题", "Markdown"],
    cover: "/assets/devices/chat-themes-device.png",
    metaType: "消息",
    metaTime: "真机",
  },
];

export const tools = [
  {
    name: "五 Tab 主壳",
    body: "交友 / 广场 / 首页 / 消息 / 我的。",
    tone: "gold",
  },
  {
    name: "实时链路",
    body: "私聊与语聊跟得上节奏。",
    tone: "cyan",
  },
  {
    name: "审核闸门",
    body: "图片先审后显。",
    tone: "warm",
  },
];

export const craftPrinciples = [
  "交友",
  "语聊",
  "广场",
  "消息",
  "一起玩",
  "访客",
  "会员",
];

export const bento = {
  portrait: "/assets/bento/portrait.jpg",
  laurel: "/assets/bento/laurel.jpg",
  experience: {
    label: "完整度",
    value: "5",
    title: "五条主线可日用",
    body: "交友到私聊，主路径已跑通。",
  },
  collab: {
    label: "关系",
    title: "从看见到一起玩",
    body: "卡片 → 房间 → 私信 → 开黑。",
    cursors: [
      { name: "房主", tone: "gold" },
      { name: "搭子", tone: "cyan" },
    ],
  },
  shipped: {
    label: "底栏",
    value: "五 Tab",
    body: "打开就知道去哪。",
  },
  languages: [
    { name: "交友匹配", level: 100 },
    { name: "语聊进房", level: 95 },
    { name: "广场同城", level: 92 },
    { name: "私聊开黑", level: 96 },
  ],
  process: ["发现", "进房", "私聊", "开黑", "回访"],
};

export const testimonials = [
  {
    name: "阿凯",
    role: "房主",
    quote: "开房进房上麦一条线。",
    avatar: "/assets/people/ahmed.jpg",
  },
  {
    name: "林夏",
    role: "交友",
    quote: "点一起玩比干滑有目标。",
    avatar: "/assets/people/rachel.jpg",
  },
  {
    name: "周予",
    role: "广场",
    quote: "同城和关注分开看，更干净。",
    avatar: "/assets/people/ethan.jpg",
  },
  {
    name: "老陈",
    role: "开黑",
    quote: "聊着就能拉掼蛋。",
    avatar: "/assets/people/lisa.jpg",
  },
];

export const faqs = [
  {
    q: "游个伴是做什么的？",
    a: "社交 App：交友、语聊、广场、私聊，聊天里还能玩掼蛋和标枪。",
  },
  {
    q: "怎么下载？",
    a: "Android 安装包。点「下载 Android」按发布页安装。",
  },
  {
    q: "安全吗？",
    a: "登录鉴权；头像、相册、动态图先审后显。",
  },
  {
    q: "有哪些付费？",
    a: "U币送礼；会员含访客全览等权益。以 App 内为准。",
  },
  {
    q: "商务合作？",
    a: "页脚表单或 hello@yougeban.com，1–2 个工作日回复。",
  },
];

export const about = {
  headline: "把「认识」做成「一起玩」",
  intro:
    "交友能筛、语聊能进、广场有同城、私聊能开黑。五 Tab 钉死主线。Android 主端，自研 API，图片审核后可见。",
  stats: [
    { label: "定位", value: "社交 + 语聊 + IM" },
    { label: "主端", value: "Android" },
    { label: "底栏", value: "五 Tab" },
    { label: "特色", value: "一起玩" },
  ],
  journey: [
    {
      era: "现在",
      items: [
        {
          title: "主线可日用",
          org: "游个伴",
          period: "持续",
          body: "交友、广场、语聊、消息、我的已贯通。",
        },
      ],
    },
    {
      era: "建设",
      items: [
        {
          title: "五 Tab + 自研 API",
          org: "产品与工程",
          period: "基线",
          body: "Kotlin 客户端 · Go 服务端。",
        },
        {
          title: "实时与审核",
          org: "安全",
          period: "基线",
          body: "私聊语聊实时通道；媒体先审后显。",
        },
      ],
    },
    {
      era: "起点",
      items: [
        {
          title: "北极星：一起玩",
          org: "游个伴",
          period: "立项",
          body: "从遇见走到开一局。",
        },
      ],
    },
  ],
  hobbies: ["语聊", "同城", "掼蛋", "标枪", "私聊", "约玩"],
};

export const contactCopy = {
  title: "下载，或留下合作意向",
  body: "体验走 Android 包。联运 / 活动发邮件即可。",
  typeWords: ["下载", "开玩", "进房", "遇见"],
  typeSuffix: "游个伴。",
  typePrefix: "现在就",
};
