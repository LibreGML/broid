import { useCallback } from 'react'
import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import type { AdminRole } from '../api/types'

/**
 * 前端权限点：与后端 `ugb-server/internal/admin/auth.go` 的 `HasPerm` / `requireSuperAdmin`
 * 一一对应（同名同义），只用于菜单/路由/按钮的展示层收敛；真正的鉴权由后端裁决。
 * - read    只读查看（auditor / ops / finance / cs）
 * - write   一般写操作（ops / finance / cs）
 * - finance 资金类（finance）
 * - cs      客服台（cs / ops）
 * - staff   员工与角色管理（仅 super_admin）
 * - super   要求超级管理员（requireSuperAdmin）
 * super_admin 拥有全部权限点。
 */
export type AdminPerm = 'read' | 'write' | 'finance' | 'cs' | 'staff' | 'super'

const PERM_ROLES: Record<AdminPerm, AdminRole[]> = {
  read: ['auditor', 'ops_admin', 'finance_admin', 'cs_agent'],
  write: ['ops_admin', 'finance_admin', 'cs_agent'],
  finance: ['finance_admin'],
  cs: ['cs_agent', 'ops_admin'],
  staff: [],
  super: [],
}

/** 纯函数版本：给定角色是否具备权限点（未知权限点一律拒绝） */
export function rolesHavePerm(roles: readonly AdminRole[], perm: AdminPerm): boolean {
  if (!roles.length) return false
  if (roles.includes('super_admin')) return true
  const allowed = PERM_ROLES[perm]
  if (!allowed) return false
  return roles.some((r) => allowed.includes(r))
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
  hasPerm: (perm: AdminPerm) => boolean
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
      hasPerm: (perm) => rolesHavePerm(get().roles, perm),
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

/**
 * 组件内用：订阅 roles，角色变化（登录/登出/切号）时自动重渲染。
 * 返回 `can(perm)`；不传 perm 视为无需权限。
 */
export function usePermissions(): (perm?: AdminPerm) => boolean {
  const roles = useAuthStore((s) => s.roles)
  return useCallback((perm?: AdminPerm) => (perm ? rolesHavePerm(roles, perm) : true), [roles])
}

/** 组件内用：单个权限点 */
export function usePerm(perm?: AdminPerm): boolean {
  const roles = useAuthStore((s) => s.roles)
  return perm ? rolesHavePerm(roles, perm) : true
}

queueMicrotask(() => {
  const store = useAuthStore
  if (store.persist.hasHydrated()) store.getState().setHydrated(true)
  store.persist.onFinishHydration(() => store.getState().setHydrated(true))
})
