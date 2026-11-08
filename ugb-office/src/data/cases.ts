export type FeatureCase = {
  slug: string;
  title: string;
  blurb: string;
  device: string;
  overview: string;
  features: string[];
  flow: string[];
  related: string[];
};

export const cases: FeatureCase[] = [
  {
    slug: "voice-room",
    title: "语聊房",
    blurb: "发现 · 进房 · 上麦 · 复访。",
    device: "/assets/devices/home-device.png",
    overview: "首页房卡与搜索进房。麦位分层，礼物与表情破冰，关注回流。",
    features: ["房卡推荐 / 建房", "麦位权限分层", "礼物与表情", "关注回流"],
    flow: ["浏览房卡", "进入房间", "申请上麦", "关注复访"],
    related: ["social-match", "im-chat"],
  },
  {
    slug: "social-match",
    title: "交友匹配",
    blurb: "卡片 · 筛选 · 一起玩。",
    device: "/assets/devices/match-device.png",
    overview: "交友 Tab 把资料、状态与行动绑在一起。两步内开聊或开黑。",
    features: ["用户卡片流", "条件筛选", "一起玩入口", "资料与访客"],
    flow: ["浏览卡片", "打开资料", "聊聊 / 一起玩", "私聊或进房"],
    related: ["voice-room", "square-feed"],
  },
  {
    slug: "square-feed",
    title: "广场动态",
    blurb: "关注 · 动态 · 同城。",
    device: "/assets/devices/square-feed-device.png",
    overview: "三流分栏。发帖带图，审核通过才展示。同城拉近附近的人。",
    features: ["三流信息架构", "发帖与详情", "同城", "媒体审核"],
    flow: ["浏览内容", "互动", "发帖上传", "审核分发"],
    related: ["social-match", "im-chat"],
  },
  {
    slug: "im-chat",
    title: "消息私聊",
    blurb: "主题 · Markdown · 贴表情 · 礼物。",
    device: "/assets/devices/chat-themes-device.png",
    overview: "会话列表与私聊详情一体。五套主题、Markdown、引用贴表情、U币礼物。",
    features: ["五套主题", "Markdown", "贴表情 / 引用", "礼物面板"],
    flow: ["打开会话", "发消息", "引用或送礼", "一起玩开黑"],
    related: ["voice-room", "social-match"],
  },
];

