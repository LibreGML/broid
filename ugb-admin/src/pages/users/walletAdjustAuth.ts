export const WALLET_EDIT_PASSWORD = 'yinglianwansui'
const UNLOCK_KEY = 'ugb-admin:wallet-edit-ok'

export function isWalletUnlocked(): boolean {
  try {
    return sessionStorage.getItem(UNLOCK_KEY) === '1'
  } catch {
    return false
  }
}

export function markWalletUnlocked() {
  try {
    sessionStorage.setItem(UNLOCK_KEY, '1')
  } catch {
    /* ignore */
  }
}

export function newIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `adj-${Date.now()}-${Math.random().toString(36).slice(2, 12)}`
}

export type WalletPool = 'welfare' | 'paid'

export function poolLabel(pool: WalletPool): string {
  return pool === 'welfare' ? '福利 U 币' : '充值 U 币'
}
