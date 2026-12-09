export type AdminRole = 'super_admin' | 'ops_admin' | 'finance_admin' | 'cs_agent' | 'auditor'

export type LoginResult =
  | { needMfa: true }
  | { needMfa?: false; token: string; displayName: string; roles: AdminRole[]; expiresIn: number }

export type DashboardStats = {
  dayGmvFen: number
  dayUIn: number
  vipOrders: number
  rechargeOrders: number
  pendingAudits: number
  openReports: number
  openCs: number
}

export type UserRow = {
  id: string
  phone: string
  nickname: string
  status: string
  role?: string
  mutedUntil: string | null
  banReason: string | null
  city: string
  balanceWelfare: number
  balancePaid: number
}

export type UserDetail = UserRow & {
  vipTier?: string
  vipSource?: string
  vipExpireAt?: string
  hideOnline?: boolean
  hasPassword?: boolean
  activeSessionCount?: number
  domainLocks?: Array<{ domain: string; createdAt: string }>
}

export type WelfarePool = {
  total: number
  issued: number
  frozen: number
  /** Live occupied first-1000 seats (ledger), not a stale counter. */
  registerSlotsUsed: number
  first1000Count?: number
  companyReserve?: number
  specialExtraTotal?: number
  circulating?: number
  /** 未发放 = total − issued（调账守恒主口径） */
  unissued?: number
  /** 同 unissued；历史字段兼容 */
  available?: number
  /** 前1000方案推演剩余（不含人工调账） */
  planAvailable?: number
  remainingLocked?: number
  invariantOk?: boolean
  slotsLive?: boolean
}

export type SystemHealth = {
  mysql?: boolean
  redis?: { ok?: boolean; skipped?: boolean }
  envPresent?: {
    tencentSecretId?: boolean
    imageAuditCallbackSecret?: boolean
    wechatPayEnabled?: boolean
  }
}

export type CsThread = {
  key: string
  userId: string | null
  guestId: string | null
  category: string
  lastContent: string
  lastAt: string
  open: boolean
}

export type CsMessage = {
  id: string
  role: 'user' | 'agent'
  content: string
  createdAt: string
}

/** 会员四档：紫钻为终身档（days=0），其余为周期档（days>0） */
export type VipTier = 'BLUE' | 'RED' | 'GOLD' | 'PURPLE'

/** 会员套餐定价行（GET /vip/plans 的元素）；tier 与 id 不可改，保存后 APP 立即读到新价 */
export type VipPlanConfig = {
  id: string
  tier: VipTier
  name: string
  subtitle: string
  /** 0 = 终身（仅紫钻）；其余档位必须 > 0 */
  days: number
  /** 微信支付金额，单位分；1 ~ 10000000 */
  priceFen: number
  priceYuan: number
  priceDiamond: number
  priceU: number
  /** 开通即赠 U 币 */
  giftU: number
  tag: string
  recommend: boolean
  sort: number
  enabled: boolean
  updatedAt: string
}

/** PUT /vip/plans/:id 的可选子集：只发要改的字段，未发的字段由服务端保留 */
export type VipPlanUpdate = Partial<
  Pick<
    VipPlanConfig,
    | 'name'
    | 'subtitle'
    | 'days'
    | 'priceFen'
    | 'priceYuan'
    | 'priceDiamond'
    | 'priceU'
    | 'giftU'
    | 'tag'
    | 'recommend'
    | 'sort'
    | 'enabled'
  >
>
