import type { ComponentType } from 'react'
import {
  AlertOutlined,
  ApartmentOutlined,
  AppstoreOutlined,
  AuditOutlined,
  BankOutlined,
  BellOutlined,
  BgColorsOutlined,
  CommentOutlined,
  CreditCardOutlined,
  CrownOutlined,
  CustomerServiceOutlined,
  DashboardOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
  DollarOutlined,
  ExperimentOutlined,
  EyeOutlined,
  FileImageOutlined,
  FileTextOutlined,
  FlagOutlined,
  GiftOutlined,
  GoldOutlined,
  InboxOutlined,
  MessageOutlined,
  MonitorOutlined,
  NotificationOutlined,
  PictureOutlined,
  PieChartOutlined,
  PlayCircleOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  ShopOutlined,
  ShoppingOutlined,
  SolutionOutlined,
  AccountBookOutlined,
  TagsOutlined,
  ProfileOutlined,
  SmileOutlined,
  SoundOutlined,
  TeamOutlined,
  ThunderboltOutlined,
  TransactionOutlined,
  UserOutlined,
  UserSwitchOutlined,
} from '@ant-design/icons'
import type { AdminPerm } from '../stores/auth'

export type NavItem = {
  path: string
  label: string
  icon: ComponentType
  /** 命令面板模糊匹配用的额外关键词 */
  keywords?: string
  /** 进入本页所需权限点（与后端列表接口的 requirePerm 一致）；缺省表示登录即可 */
  perm?: AdminPerm
  /** 一句话说明，搜索结果与灵岛悬停展示 */
  hint?: string
}

/**
 * 域（Domain）：导航的第一层，也是唯一需要在脑子里记住的一层。
 * 每个域对应一个业务责任区，带自己的识别色相（徽章、灵岛高亮都用它）。
 * 14 个分组被压成 9 个域，侧栏的「先找组再找页」两级心智被彻底去掉。
 */
export type NavDomain = {
  key: string
  label: string
  /** 域图标：轨道徽章 */
  icon: ComponentType
  /** 域徽章的识别色相（0-360），只影响徽章与灵岛高亮，不铺满背景 */
  hue: number
  /** 域的一句话职责，轨道悬停与搜索结果用 */
  hint: string
  items: NavItem[]
}

export const NAV: NavDomain[] = [
  {
    key: 'pulse',
    label: '总览',
    icon: DashboardOutlined,
    hue: 262,
    hint: '工作台、经营看板',
    items: [
      { path: '/dashboard', label: '工作台', hint: '今日经营与待办', icon: DashboardOutlined, keywords: 'home overview kpi 首页' },
      { path: '/finance/dashboard', perm: 'read', label: '经营看板', hint: 'GMV 与流水趋势', icon: PieChartOutlined, keywords: 'gmv 流水 chart 图表' },
    ],
  },
  {
    key: 'people',
    label: '用户',
    icon: UserOutlined,
    hue: 232,
    hint: '用户档案、封禁、调账',
    items: [
      { path: '/users', perm: 'read', label: '用户档案', hint: '封禁 / 禁言 / 调账', icon: UserOutlined, keywords: 'user 封禁 禁言 调账 ban mute 会话' },
    ],
  },
  {
    key: 'money',
    label: '资金',
    icon: TransactionOutlined,
    hue: 148,
    hint: 'U币流水、现金单、福利池',
    items: [
      { path: '/finance/ledgers', perm: 'read', label: 'U币流水', hint: '只追加资产分录', icon: TransactionOutlined, keywords: 'ledger 账本 导出 csv' },
      { path: '/finance/orders', perm: 'read', label: '充值 / VIP 现金单', hint: '关单与冲正', icon: CreditCardOutlined, keywords: 'order 支付 关单 pay' },
      { path: '/finance/welfare-pool', perm: 'finance', label: '福利总池', hint: '额度与发放口径', icon: BankOutlined, keywords: 'welfare pool frozen' },
    ],
  },
  {
    key: 'member',
    label: '会员',
    icon: CrownOutlined,
    hue: 302,
    hint: '定价、资格、赠币',
    items: [
      { path: '/vip/plans', perm: 'read', label: '会员定价', hint: '四档套餐价格', icon: CrownOutlined, keywords: 'vip plan price 改价 定价 涨价' },
      { path: '/vip/members', perm: 'read', label: '会员资格', hint: '档位与到期', icon: CrownOutlined, keywords: 'vip tier 开通 撤销 grant' },
      { path: '/vip/orders', perm: 'read', label: 'U币购会员单', hint: 'U 币开通记录', icon: DollarOutlined, keywords: 'vip order' },
      { path: '/vip/gift-claims', perm: 'read', label: '开通赠币领取', hint: '赠币核销', icon: GiftOutlined, keywords: 'claim 赠币' },
      { path: '/vip/privacy', perm: 'read', label: '在线隐身', hint: '隐身状态治理', icon: EyeOutlined, keywords: 'privacy 隐身' },
    ],
  },
  {
    key: 'content',
    label: '内容',
    icon: FileImageOutlined,
    hue: 78,
    hint: '审核队列、举报、动态',
    items: [
      { path: '/content/audits', perm: 'read', label: '图片审核队列', hint: '人工审核待办', icon: FileImageOutlined, keywords: 'audit ims 审核 人审' },
      { path: '/moderation/reports', perm: 'read', label: '举报工单', hint: '结案与处置', icon: FlagOutlined, keywords: 'report 举报 结案' },
      { path: '/content/trends', perm: 'read', label: '动态', hint: '广场内容治理', icon: FileTextOutlined, keywords: 'trend 广场 删除' },
      { path: '/content/comments', perm: 'read', label: '动态评论', hint: '删评与追溯', icon: CommentOutlined, keywords: 'comment 删评' },
      { path: '/content/topics', perm: 'read', label: '话题', hint: '话题运营', icon: AppstoreOutlined, keywords: 'topic 话题' },
      { path: '/content/media', perm: 'read', label: '媒体文件', hint: '隔离与清理', icon: InboxOutlined, keywords: 'media 隔离 quarantine' },
      { path: '/content/avatars', perm: 'read', label: '头像', hint: '驳回与审核', icon: SmileOutlined, keywords: 'avatar 驳回' },
      { path: '/content/photos', perm: 'read', label: '相册', hint: '下架与治理', icon: PictureOutlined, keywords: 'photo 下架' },
      { path: '/content/backgrounds', perm: 'read', label: '主页背景', hint: '背景图治理', icon: BgColorsOutlined, keywords: 'background' },
    ],
  },
  {
    key: 'ops',
    label: '运营',
    icon: NotificationOutlined,
    hue: 28,
    hint: '公告、Banner、启屏',
    items: [
      { path: '/ops/notices', perm: 'read', label: '系统公告', hint: '发布与撤回', icon: NotificationOutlined, keywords: 'notice 公告 发布' },
      { path: '/ops/banners', perm: 'read', label: '首页 Banner', hint: '轮播配置', icon: PictureOutlined, keywords: 'banner 轮播' },
      { path: '/ops/user-notices', perm: 'read', label: '个人通知扇出', hint: '点对点群发', icon: BellOutlined, keywords: 'user notice 群发' },
      { path: '/ops/splash', perm: 'read', label: '版本 / 启屏', hint: '启屏与版本闸', icon: ThunderboltOutlined, keywords: 'splash 启屏 版本' },
      { path: '/social/fate', perm: 'read', label: '随缘匹配', hint: '匹配策略', icon: DeploymentUnitOutlined, keywords: 'fate 随缘 匹配' },
    ],
  },
  {
    key: 'live',
    label: '语聊',
    icon: SoundOutlined,
    hue: 178,
    hint: '房间、麦位、客服台',
    items: [
      { path: '/party/rooms', perm: 'read', label: '房间', hint: '强关与封禁', icon: SoundOutlined, keywords: 'room 强关 封禁 party' },
      { path: '/party/categories', perm: 'read', label: '分类', hint: '房分类', icon: AppstoreOutlined, keywords: 'category 分类' },
      { path: '/party/members', perm: 'read', label: '成员', hint: '踢人与名单', icon: TeamOutlined, keywords: 'member 踢人' },
      { path: '/party/seats', perm: 'read', label: '麦位', hint: '下麦与锁麦', icon: ApartmentOutlined, keywords: 'seat 麦位 下麦' },
      { path: '/party/audits', perm: 'read', label: '房审计事件', hint: '房间操作留痕', icon: AuditOutlined, keywords: 'party audit' },
      { path: '/cs/inbox', perm: 'cs', label: '会话工作台', hint: '客服实时会话', icon: CustomerServiceOutlined, keywords: 'cs inbox 客服 回复' },
      { path: '/cs/config', perm: 'cs', label: '时段与 AI 配置', hint: '服务时段与 AI', icon: SettingOutlined, keywords: 'cs hours ai 配置' },
    ],
  },
  {
    key: 'commerce',
    label: '商业',
    icon: ShoppingOutlined,
    hue: 340,
    hint: '商城、虚拟经济、IM、玩法',
    items: [
      { path: '/mall/applies', perm: 'read', label: '入驻申请', hint: '商家审核', icon: SolutionOutlined, keywords: 'mall apply 入驻 审核 商家' },
      { path: '/mall/shops', perm: 'read', label: '店铺管理', hint: '佣金与上架', icon: ShopOutlined, keywords: 'mall shop 店铺 佣金 上架' },
      { path: '/mall/products', perm: 'read', label: '商品管理', hint: '价格与库存', icon: TagsOutlined, keywords: 'mall product 商品 价格 库存' },
      { path: '/mall/orders', perm: 'read', label: '商城订单', hint: '退款与发货', icon: ShoppingOutlined, keywords: 'mall order 订单 退款 发货' },
      { path: '/mall/settlement', perm: 'read', label: '商家结算', hint: '打款与应付', icon: AccountBookOutlined, keywords: 'mall settle 结算 打款 应付' },
      { path: '/mall/payables', perm: 'read', label: '应付明细', hint: '应付与冲正', icon: ProfileOutlined, keywords: 'mall payable 应付 冲正' },
      { path: '/virtual/gifts', perm: 'read', label: '礼物目录', hint: '礼物与价格', icon: GiftOutlined, keywords: 'gift 礼物' },
      { path: '/virtual/gift-records', perm: 'read', label: '送礼记录', hint: '送礼流水', icon: DatabaseOutlined, keywords: 'gift record' },
      { path: '/virtual/items', perm: 'read', label: '道具目录', hint: '道具与背包', icon: GoldOutlined, keywords: 'item 道具' },
      { path: '/virtual/backpacks', perm: 'read', label: '用户背包', hint: '发放与回收', icon: InboxOutlined, keywords: 'backpack 背包 发放' },
      { path: '/im/conversations', perm: 'read', label: 'IM 会话', hint: '会话治理', icon: MessageOutlined, keywords: 'conversation 会话' },
      { path: '/im/messages', perm: 'read', label: 'IM 消息', hint: '消息检索', icon: CommentOutlined, keywords: 'message 消息' },
      { path: '/im/stickers', perm: 'read', label: '表情贴纸', hint: '贴纸管理', icon: SmileOutlined, keywords: 'sticker 贴纸' },
      { path: '/im/tim-health', perm: 'read', label: 'TIM 运维', hint: '探针与健康', icon: MonitorOutlined, keywords: 'tim health 探针' },
      { path: '/games/sessions', perm: 'read', label: '对局列表', hint: '强制结束对局', icon: PlayCircleOutlined, keywords: 'game 对局 强制结束' },
    ],
  },
  {
    key: 'system',
    label: '系统',
    icon: SettingOutlined,
    hue: 250,
    hint: '员工、权限、审计、健康',
    items: [
      { path: '/system/staff', perm: 'staff', label: '员工账号', hint: '账号与角色', icon: UserSwitchOutlined, keywords: 'staff 员工 admin' },
      { path: '/system/roles', perm: 'staff', label: '角色权限', hint: 'RBAC 权限点', icon: SafetyCertificateOutlined, keywords: 'role rbac 权限' },
      { path: '/system/audits', perm: 'read', label: '审计日志', hint: '全量操作留痕', icon: AuditOutlined, keywords: 'audit log 审计' },
      { path: '/system/sensitive-words', perm: 'read', label: '敏感词', hint: '词库与命中', icon: AlertOutlined, keywords: 'sensitive word 敏感词' },
      { path: '/system/dict', perm: 'read', label: '系统参数字典', hint: '参数与开关', icon: ExperimentOutlined, keywords: 'dict 参数 配置' },
      { path: '/system/risk', perm: 'read', label: '客户端风险上报', hint: 'RASP 风险事件', icon: MonitorOutlined, keywords: 'risk rasp 风险' },
      { path: '/system/health', label: '第三方健康', hint: '依赖与探针', icon: ThunderboltOutlined, keywords: 'health 健康 探测' },
    ],
  },
]

/** 兼容旧接口：命令面板、权限守卫、面包屑仍按「域 + 页」扁平使用 */
export type NavGroup = NavDomain

export const ALL_NAV_ITEMS: Array<NavItem & { group: string; groupKey: string; hue: number }> =
  NAV.flatMap((d) =>
    d.items.map((item) => ({ ...item, group: d.label, groupKey: d.key, hue: d.hue })),
  )

export function findNavItem(
  pathname: string,
): (NavItem & { group: string; groupKey: string; hue: number }) | undefined {
  return ALL_NAV_ITEMS.find((i) => i.path === pathname)
}

/** 路由守卫与菜单共用：某路径所需的权限点（未登记的路径视为登录即可） */
export function permForPath(pathname: string): AdminPerm | undefined {
  return findNavItem(pathname)?.perm
}

/** 按当前权限过滤域；空域整域隐藏 */
export function visibleNav(can: (perm?: AdminPerm) => boolean): NavDomain[] {
  return NAV.map((d) => ({ ...d, items: d.items.filter((i) => can(i.perm)) })).filter(
    (d) => d.items.length > 0,
  )
}

/** 当前路径所属的域（顶部 Tab 与轨道高亮都用它） */
export function domainOfPath(
  pathname: string,
  domains: NavDomain[],
): NavDomain | undefined {
  return domains.find((d) => d.items.some((i) => i.path === pathname))
}
