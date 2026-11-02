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
  available?: number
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
