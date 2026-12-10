// 二次校验（密码 / MFA 动态码）一律交服务端判定，前端不再持有任何口令：
// 早先这里硬编码了一个「操作密码」并在 sessionStorage 里记一个解锁标记，
// 那既挡不住任何人（密码就在 bundle 里），也让后端完全不知情。
// 现在由 ReauthField 收集输入、随请求发给服务端 verifyReauth。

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
