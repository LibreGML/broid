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
}

export type NavGroup = {
  key: string
  label: string
  items: NavItem[]
}

/** 日常运营侧栏：已去掉无法管理 / 产品下线 / 纯噪声只读页 */
export const NAV: NavGroup[] = [
  {
    key: 'overview',
    label: '总览',
    items: [
      { path: '/dashboard', label: '工作台', icon: DashboardOutlined, keywords: 'home overview kpi 首页' },
      { path: '/finance/dashboard', perm: 'read', label: '经营看板', icon: PieChartOutlined, keywords: 'gmv 流水 chart 图表' },
    ],
  },
  {
    key: 'users',
    label: '用户中心',
    items: [
      { path: '/users', perm: 'read', label: '用户档案', icon: UserOutlined, keywords: 'user 封禁 禁言 调账 ban mute 会话' },
    ],
  },
  {
    key: 'finance',
    label: '资金中心',
    items: [
      { path: '/finance/ledgers', perm: 'read', label: 'U币流水', icon: TransactionOutlined, keywords: 'ledger 账本 导出 csv' },
      { path: '/finance/orders', perm: 'read', label: '充值 / VIP 现金单', icon: CreditCardOutlined, keywords: 'order 支付 关单 pay' },
      { path: '/finance/welfare-pool', perm: 'finance', label: '福利总池', icon: BankOutlined, keywords: 'welfare pool frozen' },
    ],
  },
  {
    key: 'vip',
    label: '会员中心',
    items: [
      { path: '/vip/plans', perm: 'read', label: '会员定价', icon: CrownOutlined, keywords: 'vip plan price 改价 定价 涨价' },
      { path: '/vip/members', perm: 'read', label: '会员资格', icon: CrownOutlined, keywords: 'vip tier 开通 撤销 grant' },
      { path: '/vip/orders', perm: 'read', label: 'U币购会员单', icon: DollarOutlined, keywords: 'vip order' },
      { path: '/vip/gift-claims', perm: 'read', label: '开通赠币领取', icon: GiftOutlined, keywords: 'claim 赠币' },
      { path: '/vip/privacy', perm: 'read', label: '在线隐身', icon: EyeOutlined, keywords: 'privacy 隐身' },
    ],
  },
  {
    key: 'content',
    label: '内容安全',
    items: [
      { path: '/content/audits', perm: 'read', label: '图片审核队列', icon: FileImageOutlined, keywords: 'audit ims 审核 人审' },
      { path: '/moderation/reports', perm: 'read', label: '举报工单', icon: FlagOutlined, keywords: 'report 举报 结案' },
      { path: '/content/trends', perm: 'read', label: '动态', icon: FileTextOutlined, keywords: 'trend 广场 删除' },
      { path: '/content/comments', perm: 'read', label: '动态评论', icon: CommentOutlined, keywords: 'comment 删评' },
      { path: '/content/topics', perm: 'read', label: '话题', icon: AppstoreOutlined, keywords: 'topic 话题' },
      { path: '/content/media', perm: 'read', label: '媒体文件', icon: InboxOutlined, keywords: 'media 隔离 quarantine' },
      { path: '/content/avatars', perm: 'read', label: '头像', icon: SmileOutlined, keywords: 'avatar 驳回' },
      { path: '/content/photos', perm: 'read', label: '相册', icon: PictureOutlined, keywords: 'photo 下架' },
      { path: '/content/backgrounds', perm: 'read', label: '主页背景', icon: BgColorsOutlined, keywords: 'background' },
    ],
  },
  {
    key: 'ops',
    label: '运营配置',
    items: [
      { path: '/ops/notices', perm: 'read', label: '系统公告', icon: NotificationOutlined, keywords: 'notice 公告 发布' },
      { path: '/ops/banners', perm: 'read', label: '首页 Banner', icon: PictureOutlined, keywords: 'banner 轮播' },
      { path: '/ops/user-notices', perm: 'read', label: '个人通知扇出', icon: BellOutlined, keywords: 'user notice 群发' },
      { path: '/ops/splash', perm: 'read', label: '版本 / 启屏', icon: ThunderboltOutlined, keywords: 'splash 启屏 版本' },
    ],
  },
  {
    key: 'party',
    label: '语聊房',
    items: [
      { path: '/party/rooms', perm: 'read', label: '房间', icon: SoundOutlined, keywords: 'room 强关 封禁 party' },
      { path: '/party/categories', perm: 'read', label: '分类', icon: AppstoreOutlined, keywords: 'category 分类' },
      { path: '/party/members', perm: 'read', label: '成员', icon: TeamOutlined, keywords: 'member 踢人' },
      { path: '/party/seats', perm: 'read', label: '麦位', icon: ApartmentOutlined, keywords: 'seat 麦位 下麦' },
      { path: '/party/audits', perm: 'read', label: '房审计事件', icon: AuditOutlined, keywords: 'party audit' },
    ],
  },
  {
    key: 'cs',
    label: '客服台',
    items: [
      { path: '/cs/inbox', perm: 'cs', label: '会话工作台', icon: CustomerServiceOutlined, keywords: 'cs inbox 客服 回复' },
      { path: '/cs/config', perm: 'cs', label: '时段与 AI 配置', icon: SettingOutlined, keywords: 'cs hours ai 配置' },
    ],
  },
  {
    key: 'virtual',
    label: '虚拟经济',
    items: [
      { path: '/virtual/gifts', perm: 'read', label: '礼物目录', icon: GiftOutlined, keywords: 'gift 礼物' },
      { path: '/virtual/gift-records', perm: 'read', label: '送礼记录', icon: DatabaseOutlined, keywords: 'gift record' },
      { path: '/virtual/items', perm: 'read', label: '道具目录', icon: GoldOutlined, keywords: 'item 道具' },
      { path: '/virtual/backpacks', perm: 'read', label: '用户背包', icon: InboxOutlined, keywords: 'backpack 背包 发放' },
    ],
  },
  {
    key: 'social',
    label: '社交治理',
    items: [
      { path: '/social/fate', perm: 'read', label: '随缘匹配', icon: DeploymentUnitOutlined, keywords: 'fate 随缘 匹配' },
    ],
  },
  {
    key: 'im',
    label: 'IM 治理',
    items: [
      { path: '/im/conversations', perm: 'read', label: '会话', icon: MessageOutlined, keywords: 'conversation 会话' },
      { path: '/im/messages', perm: 'read', label: '消息', icon: CommentOutlined, keywords: 'message 消息' },
      { path: '/im/stickers', perm: 'read', label: '表情贴纸', icon: SmileOutlined, keywords: 'sticker 贴纸' },
      { path: '/im/tim-health', perm: 'read', label: 'TIM 运维', icon: MonitorOutlined, keywords: 'tim health 探针' },
    ],
  },
  {
    key: 'mall',
    label: '周边商家',
    items: [
      { path: '/mall/applies', perm: 'read', label: '入驻申请', icon: SolutionOutlined, keywords: 'mall apply 入驻 审核 商家' },
      { path: '/mall/shops', perm: 'read', label: '店铺管理', icon: ShopOutlined, keywords: 'mall shop 店铺 佣金 上架' },
      { path: '/mall/products', perm: 'read', label: '商品管理', icon: TagsOutlined, keywords: 'mall product 商品 价格 库存' },
      { path: '/mall/orders', perm: 'read', label: '商城订单', icon: ShoppingOutlined, keywords: 'mall order 订单 退款 发货' },
      { path: '/mall/settlement', perm: 'read', label: '商家结算', icon: AccountBookOutlined, keywords: 'mall settle 结算 打款 应付' },
      { path: '/mall/payables', perm: 'read', label: '应付明细', icon: ProfileOutlined, keywords: 'mall payable 应付 冲正' },
    ],
  },
  {
    key: 'games',
    label: '玩法',
    items: [
      { path: '/games/sessions', perm: 'read', label: '对局列表', icon: PlayCircleOutlined, keywords: 'game 对局 强制结束' },
    ],
  },
  {
    key: 'system',
    label: '系统',
    items: [
      { path: '/system/staff', perm: 'staff', label: '员工账号', icon: UserSwitchOutlined, keywords: 'staff 员工 admin' },
      { path: '/system/roles', perm: 'staff', label: '角色权限', icon: SafetyCertificateOutlined, keywords: 'role rbac 权限' },
      { path: '/system/audits', perm: 'read', label: '审计日志', icon: AuditOutlined, keywords: 'audit log 审计' },
      { path: '/system/sensitive-words', perm: 'read', label: '敏感词', icon: AlertOutlined, keywords: 'sensitive word 敏感词' },
      { path: '/system/dict', perm: 'read', label: '系统参数字典', icon: ExperimentOutlined, keywords: 'dict 参数 配置' },
      { path: '/system/risk', perm: 'read', label: '客户端风险上报', icon: MonitorOutlined, keywords: 'risk rasp 风险' },
      { path: '/system/health', label: '第三方健康', icon: ThunderboltOutlined, keywords: 'health 健康 探测' },
    ],
  },
]

export const ALL_NAV_ITEMS: Array<NavItem & { group: string }> = NAV.flatMap((g) =>
  g.items.map((item) => ({ ...item, group: g.label })),
)

export function findNavItem(pathname: string): (NavItem & { group: string }) | undefined {
  return ALL_NAV_ITEMS.find((i) => i.path === pathname)
}

/** 路由守卫与菜单共用：某路径所需的权限点（未登记的路径视为登录即可） */
export function permForPath(pathname: string): AdminPerm | undefined {
  return findNavItem(pathname)?.perm
}

/** 按当前权限过滤菜单；空分组整组隐藏 */
export function visibleNav(can: (perm?: AdminPerm) => boolean): NavGroup[] {
  return NAV.map((g) => ({ ...g, items: g.items.filter((i) => can(i.perm)) })).filter((g) => g.items.length > 0)
}
