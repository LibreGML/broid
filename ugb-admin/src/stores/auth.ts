import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import type { AdminRole } from '../api/types'

/** 角色 → 权限点前缀；super_admin 通配 */
const ROLE_PERMS: Record<AdminRole, string[] | '*'> = {
  super_admin: '*',
  ops_admin: [
    'admin.user.',
    'admin.content.',
    'admin.moderation.',
    'admin.ops.',
    'admin.party.',
    'admin.cs.',
    'admin.vip.',
    'admin.mall.',
    'admin.social.',
    'admin.im.',
    'admin.virtual.',
    'admin.games.',
  ],
  finance_admin: ['admin.finance.', 'admin.wallet.', 'admin.vip.order'],
  cs_agent: ['admin.cs.'],
  auditor: ['admin.system.audit', 'admin.finance.ledger', 'admin.finance.dashboard'],
}

/** 本地会话比 JWT 早一分钟作废，避免带着将过期的 token 发请求 */
const EXPIRY_SKEW_MS = 60_000

type AuthState = {
  token: string | null
  displayName: string | null
  roles: AdminRole[]
  expiresAt: number | null
  hydrated: boolean
  signIn: (token: string, displayName: string, roles: AdminRole[], expiresInSec?: number) => void
  logout: () => void
  isAuthenticated: () => boolean
  hasPerm: (perm: string) => boolean
  setHydrated: (v: boolean) => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      displayName: null,
      roles: [],
      expiresAt: null,
      hydrated: false,
      setHydrated: (hydrated) => set({ hydrated }),
      signIn: (token, displayName, roles, expiresInSec) => {
        const ttl = expiresInSec && expiresInSec > 0 ? expiresInSec : 7 * 24 * 3600
        set({ token, displayName, roles, expiresAt: Date.now() + ttl * 1000 })
      },
      logout: () => set({ token: null, displayName: null, roles: [], expiresAt: null }),
      isAuthenticated: () => {
        const { token, expiresAt } = get()
        if (!token) return false
        if (expiresAt != null && Date.now() >= expiresAt - EXPIRY_SKEW_MS) {
          set({ token: null, displayName: null, roles: [], expiresAt: null })
          return false
        }
        return true
      },
      hasPerm: (perm) => {
        const { roles } = get()
        if (!roles.length) return false
        return roles.some((role) => {
          const rules = ROLE_PERMS[role]
          if (rules === '*') return true
          return rules?.some((p) => perm === p || perm.startsWith(p) || p.startsWith(perm)) ?? false
        })
      },
    }),
    {
      name: 'ugb-admin-auth',
      storage: createJSONStorage(() => localStorage),
      partialize: (s) => ({
        token: s.token,
        displayName: s.displayName,
        roles: s.roles,
        expiresAt: s.expiresAt,
      }),
      // 注意：回调内不可引用 useAuthStore（create 同步 rehydrate 时仍在 TDZ）
      onRehydrateStorage: () => (state) => {
        if (state?.expiresAt != null && Date.now() >= state.expiresAt - EXPIRY_SKEW_MS) {
          state.logout()
        }
        state?.setHydrated(true)
      },
    },
  ),
)

queueMicrotask(() => {
  const store = useAuthStore
  if (store.persist.hasHydrated()) store.getState().setHydrated(true)
  store.persist.onFinishHydration(() => store.getState().setHydrated(true))
})
