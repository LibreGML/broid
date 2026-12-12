import {
  apiDelete,
  apiGet,
  apiList,
  apiPatch,
  apiPost,
  apiPut,
  download,
  qs,
  type Row,
} from './http'
import type {
  CsMessage,
  CsThread,
  DashboardStats,
  LoginResult,
  RefundStateFilter,
  SystemHealth,
  UserDetail,
  UserRow,
  VipPlanConfig,
  VipPlanUpdate,
  WelfarePool,
} from './types'


function csField(row: Record<string, unknown>, name: string): unknown {
  const target = name.toLowerCase()
  const key = Object.keys(row).find((candidate) => candidate.toLowerCase() === target)
  return key ? row[key] : undefined
}

function normalizeCsMessage(value: unknown): CsMessage {
  const row = value && typeof value === 'object' ? value as Record<string, unknown> : {}
  return {
    id: String(csField(row, 'id') ?? ''),
    userId: csField(row, 'userId') == null ? undefined : String(csField(row, 'userId')),
    guestId: csField(row, 'guestId') == null ? undefined : String(csField(row, 'guestId')),
    role: String(csField(row, 'role') ?? '').toLowerCase() === 'agent' ? 'agent' : 'user',
    content: typeof csField(row, 'content') === 'string' ? csField(row, 'content') as string : '',
    category: String(csField(row, 'category') ?? ''),
    createdAt: String(csField(row, 'createdAt') ?? ''),
  }
}

function normalizeCsThread(value: unknown): CsThread {
  const row = value && typeof value === 'object' ? value as Record<string, unknown> : {}
  const userId = csField(row, 'userId')
  const guestId = csField(row, 'guestId')
  return {
    key: String(csField(row, 'key') ?? ''),
    userId: userId == null || userId === '' ? null : String(userId),
    guestId: guestId == null || guestId === '' ? null : String(guestId),
    nickname: String(csField(row, 'nickname') ?? ''),
    avatarUrl: String(csField(row, 'avatarUrl') ?? ''),
    category: String(csField(row, 'category') ?? ''),
    lastContent: String(csField(row, 'lastContent') ?? ''),
    lastAt: String(csField(row, 'lastAt') ?? ''),
    open: csField(row, 'open') === true || csField(row, 'open') === 1 || csField(row, 'open') === '1',
  }
}

export type ListParams = {
  limit?: number
  q?: string
  userId?: string
  shopId?: string
  status?: string
  /** 财务订单退款状态筛选（#72）：服务端按 refundState 过滤，'' 不传 */
  refundState?: RefundStateFilter
}

/**
 * 资金写接口的二次校验字段：服务端 moneyGate 只认这两种之一
 * （已绑 MFA → mfaCode；未绑 → password）。前端不做任何比对。
 */
export type MoneyReauth = { password?: string; mfaCode?: string }

/** 只把用户真正填了的那一种放进请求体，避免把空串当成「已提交」 */
function reauthBody(reauth: MoneyReauth = {}): MoneyReauth {
  const body: MoneyReauth = {}
  if (reauth.password) body.password = reauth.password
  if (reauth.mfaCode) body.mfaCode = reauth.mfaCode
  return body
}

/**
 * 通用列表读取。
 * 服务端只接受 `limit`（无 offset），因此窗口大小由调用方决定，
 * 翻页在客户端对已取窗口进行——DataTable 的分页语义即「窗口内分页」。
 */
export function list(path: string, params: ListParams = {}): Promise<Row[]> {
  const { limit = 200, ...rest } = params
  return apiList(`${path}${qs({ limit, ...rest })}`)
}

export const api = {
  // ---------- 鉴权 ----------
  login: (username: string, password: string, mfaCode?: string) =>
    apiPost<LoginResult>('/auth/login', { username, password, mfaCode: mfaCode || undefined }),
  me: () => apiGet<Row>('/auth/me'),
  mfaSetup: () => apiPost<{ otpauthUrl: string; warning?: string }>('/auth/mfa/setup'),
  mfaEnable: (code: string) => apiPost('/auth/mfa/enable', { code }),

  // ---------- 工作台 ----------
  dashboard: () => apiGet<DashboardStats>('/dashboard'),
  systemHealth: () => apiGet<SystemHealth>('/system/health'),

  // ---------- 用户 ----------
  users: (params: ListParams = {}) => list('/users', { limit: 100, ...params }) as Promise<UserRow[]>,
  user: (id: string) => apiGet<UserDetail>(`/users/${id}`),
  patchUser: (id: string, body: { nickname?: string; city?: string; phone?: string }) =>
    apiPatch(`/users/${id}`, body),
  banUser: (id: string, reason: string) => apiPost(`/users/${id}/ban`, { reason }),
  unbanUser: (id: string) => apiPost(`/users/${id}/unban`),
  muteUser: (id: string, hours: number) => apiPost(`/users/${id}/mute`, { hours }),
  unmuteUser: (id: string) => apiPost(`/users/${id}/unmute`),
  // reauth：后端对资金操作要求服务端二次校验（已绑 MFA 用动态码，未绑定用密码）。
  // 前端不做任何比对，只负责把用户输入如实传给服务端。
  adjustWallet: (
    id: string,
    pool: 'welfare' | 'paid',
    delta: number,
    idempotencyKey: string,
    reauth: { password?: string; mfaCode?: string } = {},
  ) =>
    apiPost<{
      ok: boolean
      replayed?: boolean
      balanceWelfare?: number
      balancePaid?: number
      balanceDiamond?: number
      targetUserId?: string
      targetNickname?: string
      targetPhone?: string
    }>(`/users/${id}/wallet-adjust`, {
      pool,
      delta,
      confirm: true,
      idempotencyKey,
      password: reauth.password || undefined,
      mfaCode: reauth.mfaCode || undefined,
    }),
  userSessions: (id: string) => apiList(`/users/${id}/sessions`),
  revokeSession: (id: string, sid: string) => apiPost(`/users/${id}/sessions/${sid}/revoke`),
  revokeAllSessions: (id: string) => apiPost(`/users/${id}/sessions/revoke-all`),
  userPassword: (id: string) => apiGet<{ hasPassword: boolean }>(`/users/${id}/password`),
  resetPassword: (id: string, newPassword: string) =>
    apiPost(`/users/${id}/password/reset`, { newPassword }),
  clearPassword: (id: string) => apiPost(`/users/${id}/password/clear`),
  unlockDomain: (userId: string, domain: string) =>
    apiDelete(`/users/domain-locks${qs({ userId, domain })}`),

  // ---------- 周边商家 / UGB 商城 ----------
  approveMallApply: (id: string, body: { shopName?: string; commissionBps?: number; categoryTags?: string[] }) =>
    apiPost(`/mall/applies/${id}/approve`, body),
  rejectMallApply: (id: string, reason: string) => apiPost(`/mall/applies/${id}/reject`, { reason }),
  patchMallShop: (id: string, body: Row) => apiPatch(`/mall/shops/${id}`, body),
  createMallProduct: (body: Row) => apiPost<{ id: number }>('/mall/products', body),
  patchMallProduct: (id: string, body: Row) => apiPatch(`/mall/products/${id}`, body),
  shipMallOrder: (id: string) => apiPost(`/mall/orders/${id}/ship`),
  // 退款/结算是资金操作：服务端 moneyGate 要求二次校验（#73），只传用户填了的那一种
  refundMallOrder: (id: string, reason: string, reauth: MoneyReauth = {}) =>
    apiPost(`/mall/orders/${id}/refund`, { reason, confirm: true, ...reauthBody(reauth) }),
  settleMallPayables: (shopId: number, settleRef: string, reauth: MoneyReauth = {}) =>
    apiPost<{ count: number; totalFen: number }>('/mall/payables/settle', {
      shopId,
      settleRef,
      ...reauthBody(reauth),
    }),

  // ---------- 资金 ----------
  welfarePool: () => apiGet<WelfarePool>('/finance/welfare-pool'),
  patchWelfarePool: (frozen: number, reauth: MoneyReauth = {}) =>
    apiPatch('/finance/welfare-pool', { frozen, ...reauthBody(reauth) }),
  closeOrder: (orderNo: string, reauth: MoneyReauth = {}) =>
    apiPost(`/finance/orders/${encodeURIComponent(orderNo)}/close`, reauthBody(reauth)),

  /**
   * 财务订单列表（#72）。单独走一次查询而不是通用 `list()`，
   * 因为「待退款」是服务端过滤参数 `refundState=REFUND_REQUIRED`，
   * 必须随筛选变化重新请求，不能在客户端窗口里假过滤。
   * 依赖后端：列表行返回 `refundState`（REFUND_REQUIRED / REFUNDED）。
   */
  financeOrders: (
    params: {
      refundState?: RefundStateFilter
      status?: string
      userId?: string
      q?: string
      limit?: number
    } = {},
  ) =>
    apiList<Row>(
      `/finance/orders${qs({
        limit: params.limit ?? 200,
        refundState: params.refundState,
        status: params.status,
        userId: params.userId,
        q: params.q,
      })}`,
    ),

  /**
   * 标记「已退款」（#72）：退款流水号必填，用于与微信/银行回单对账。
   * ⚠️ 依赖后端新增接口 POST /finance/orders/:orderNo/refund-mark（body: refundNo）。
   * 若服务端最终把路径定成别的写法（如 /refund 或 /mark-refunded），只改这一处。
   */
  markOrderRefunded: (orderNo: string, refundNo: string, reauth: MoneyReauth = {}) =>
    apiPost(`/finance/orders/${encodeURIComponent(orderNo)}/refund-mark`, {
      refundNo,
      confirm: true,
      ...reauthBody(reauth),
    }),
  exportLedgers: (userId?: string) =>
    download(`/finance/ledgers/export${qs({ userId, limit: 5000 })}`, 'ugb-asset-ledgers.csv'),

  // ---------- 会员 ----------
  // 会员套餐定价：tier 不可改；PUT 只发要改的字段，返回保存后的整行
  vipPlans: () => apiGet<{ items: VipPlanConfig[] }>('/vip/plans'),
  updateVipPlan: (id: string, body: VipPlanUpdate) =>
    apiPut<VipPlanConfig>(`/vip/plans/${encodeURIComponent(id)}`, body),
  grantVip: (body: { userId: number; tier: string; days?: number; source?: string }) =>
    apiPost('/vip/members/grant', body),
  revokeVip: (userId: number) => apiPost('/vip/members/revoke', { userId }),
  setVipPrivacy: (userId: number, hideOnline: boolean) =>
    apiPut('/vip/privacy', { userId, hideOnline }),

  // ---------- 内容安全 ----------
  decideAudit: (id: string, status: 'PASS' | 'BLOCK') =>
    apiPost(`/content/audits/${id}/decide`, { status }),
  enqueueAudit: (body: {
    userId: number
    biz: string
    url: string
    objectKey?: string
    mediaId?: number
  }) => apiPost('/content/audits/enqueue', body),
  deleteTrend: (id: string) => apiPost(`/content/trends/${id}/delete`),
  deleteComment: (id: string) => apiPost(`/content/comments/${id}/delete`),
  rejectAvatar: (id: string) => apiPost(`/content/avatars/${id}/reject`),
  rejectPhoto: (id: string) => apiPost(`/content/photos/${id}/reject`),
  quarantineMedia: (id: string) => apiPost(`/content/media/${id}/quarantine`),
  // 服务端 Status 是 *string（ACTIVE/INACTIVE）：发数字会让整个 body 绑定失败。
  createTopic: (body: { name: string; status?: 'ACTIVE' | 'INACTIVE' }) =>
    apiPost('/content/topics', body),
  patchTopic: (id: string, body: Row) => apiPatch(`/content/topics/${id}`, body),
  closeReport: (id: string) => apiPost(`/moderation/reports/${id}/close`),

  // ---------- 运营 ----------
  createNotice: (body: { title: string; content: string; noticeType: string; status: number }) =>
    apiPost('/ops/notices', body),
  patchNotice: (id: string, body: Row) => apiPatch(`/ops/notices/${id}`, body),

  // ---------- 语聊房 ----------
  closeRoom: (id: string) => apiPost(`/party/rooms/${id}/close`),
  banRoom: (id: string, reason: string) => apiPost(`/party/rooms/${id}/ban`, { reason }),
  patchPartyCategory: (id: string, body: Row) => apiPatch(`/party/categories/${id}`, body),
  roomMembers: (roomId: string) => apiList(`/party/rooms/${roomId}/members`),
  kickRoomMember: (roomId: string, userId: string) =>
    apiPost(`/party/rooms/${roomId}/members/${userId}/kick`),
  roomSeats: (roomId: string) => apiList(`/party/rooms/${roomId}/seats`),
  forceOffSeat: (roomId: string, seatNo: number) =>
    apiPost(`/party/rooms/${roomId}/seats/${seatNo}/force-off`),

  // ---------- 客服 ----------
  csThreads: async () => (await apiList<unknown>('/cs/threads?limit=100')).map(normalizeCsThread),
  csMessagePage: async (key: string, beforeId?: string) => {
    const page = await apiGet<{ items?: unknown[]; hasMore?: boolean }>(
      `/cs/threads/${encodeURIComponent(key)}/messages${qs({ limit: 100, beforeId })}`,
    )
    return { items: (page.items ?? []).map(normalizeCsMessage), hasMore: page.hasMore === true }
  },
  csReply: async (key: string, content: string) =>
    normalizeCsMessage(await apiPost<unknown>(`/cs/threads/${encodeURIComponent(key)}/reply`, { content })),
  csClose: (key: string) => apiPost(`/cs/threads/${encodeURIComponent(key)}/close`),
  csConfig: () => apiGet<Row>('/cs/config'),
  putCsConfig: (body: { hoursJson: unknown; aiEnabled?: boolean }) => apiPut('/cs/config', body),

  // ---------- 虚拟经济 ----------
  createGift: (body: Row) => apiPost('/gift/catalog', body),
  patchGift: (id: string, body: Row) => apiPatch(`/gift/catalog/${id}`, body),
  patchItem: (id: string, body: Row) => apiPatch(`/items/${id}`, body),
  userItems: (userId: string) => apiList(`/user-items${qs({ userId })}`),
  grantUserItem: (body: { userId: number; itemId: number; qty?: number }) =>
    apiPost('/user-items/grant', body),

  // ---------- IM ----------
  imMessages: (conversationId: string) =>
    apiList(`/im/conversations/${encodeURIComponent(conversationId)}/messages`),
  deleteSticker: (id: string) => apiDelete(`/im/stickers/${id}`),

  // ---------- 玩法 ----------
  forceEndGame: (kind: string, id: string) =>
    apiPost(`/games/${encodeURIComponent(kind)}/${id}/force-end`),

  // ---------- 系统 ----------
  admins: () => apiList('/system/admins'),
  createAdmin: (body: { username: string; password: string; displayName: string; roles: string[] }) =>
    apiPost<{ id: number }>('/system/admins', body),
  patchAdmin: (id: string, body: Row) => apiPatch(`/system/admins/${id}`, body),
  resetAdminPassword: (id: string, password: string) =>
    apiPost(`/system/admins/${id}/reset-password`, { password }),
  roles: () =>
    apiGet<{ roles: Array<{ id: string; label: string; permissions: string[] }> }>('/system/roles'),
  dict: () => apiList('/system/dict'),
  putDict: (key: string, body: { dictValue: string; remark?: string }) =>
    apiPut(`/system/dict/${encodeURIComponent(key)}`, body),
  createSensitiveWord: (body: { word: string; level?: number; status?: number }) =>
    apiPost('/system/sensitive-words', body),
  deleteSensitiveWord: (id: string) => apiDelete(`/system/sensitive-words/${id}`),
}
