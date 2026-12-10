import { useQuery } from '@tanstack/react-query'
import { useCallback, useState } from 'react'
import { api, type MoneyReauth } from '../../api/admin'
import { ApiError } from '../../api/http'
import { reauthPayload, reauthReady } from '../../components/ReauthField'

/**
 * 资金写操作的二次校验状态（#72 / #73）。
 *
 * 与 components/ReauthField 的分工：ReauthField 只负责「按 me.mfaEnabled 画哪种输入」，
 * 这里负责拿 me、存输入、算是否可提交、以及组装请求体字段。
 * 前端不做任何比对——密码/动态码是否有效只由服务端 moneyGate 判定。
 */
export type MoneyReauthState = {
  /** 账号是否已绑动态验证器：决定弹窗画动态码还是密码 */
  mfaEnabled: boolean
  password: string
  setPassword: (v: string) => void
  code: string
  setCode: (v: string) => void
  /** 是否已填到可提交（不做本地校验，只判长度/6 位数字） */
  ready: boolean
  /** 打开/关闭弹窗时清空，避免上一个操作的输入残留 */
  reset: () => void
  /** 动态码是一次性的：任何一次失败都要清掉，逼用户重新取码 */
  clearCode: () => void
  /** 组出请求体字段：已绑 MFA 只发 mfaCode，未绑只发 password */
  payload: () => MoneyReauth
}

export function useMoneyReauth(active: boolean): MoneyReauthState {
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  // 与会员定价/调账面板共用 ['admin-me'] 缓存：登录后已有一份，不必重复拉
  const me = useQuery({
    queryKey: ['admin-me'],
    queryFn: () => api.me(),
    staleTime: 60_000,
    enabled: active,
  })
  const mfaEnabled = me.data?.mfaEnabled === true

  const reset = useCallback(() => {
    setPassword('')
    setCode('')
  }, [])

  const clearCode = useCallback(() => setCode(''), [])

  const payload = useCallback(
    () => reauthPayload(mfaEnabled, password, code),
    [mfaEnabled, password, code],
  )

  return {
    mfaEnabled,
    password,
    setPassword,
    code,
    setCode,
    ready: reauthReady(mfaEnabled, password, code),
    reset,
    clearCode,
    payload,
  }
}

/**
 * 资金写接口失败的统一文案（#73）。
 *
 * 后端 moneyGate 的三种拒绝必须分开说，否则用户只会看到笼统的「失败」：
 * - ADMIN_MFA_REQUIRED：账号没绑动态验证器 → 让他先去绑，而不是反复输密码
 * - ADMIN_REAUTH_REQUIRED / FAILED：输入错误 → 提示重输（动态码已清空）
 * - 429：尝试过多 → 稍后再试
 */
export function moneyErrorMessage(e: unknown, mfaEnabled: boolean): string {
  if (!(e instanceof ApiError)) {
    return e instanceof Error && e.message ? e.message : '操作失败，请稍后重试'
  }
  const code = (e.code || '').toUpperCase()
  if (e.status === 429 || code === 'TOO_MANY_REQUESTS') {
    return '尝试次数过多，请稍后再试'
  }
  if (e.status === 403 || code.startsWith('ADMIN_')) {
    if (code.includes('ADMIN_MFA_REQUIRED')) {
      return '资金类操作需先绑定动态验证器：请先在「我的 → 安全」绑定后再操作'
    }
    if (code.includes('ADMIN_REAUTH_REQUIRED') || code.includes('ADMIN_REAUTH_FAILED')) {
      return mfaEnabled
        ? '动态码不正确或已过期，请重新输入验证器上最新的 6 位码'
        : '登录密码不正确，请重新输入'
    }
    return '当前账号没有该资金操作的权限（需要财务权限）'
  }
  return e.message || '操作失败，请稍后重试'
}
