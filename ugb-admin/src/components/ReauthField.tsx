import { Input } from 'antd'
import { KeyOutlined, SafetyCertificateOutlined } from '@ant-design/icons'

/**
 * ReauthField —— 高风险操作的二次校验输入（密码或动态码）。
 *
 * 为什么需要它：调账与改价都是资金操作，后端 verifyReauth 会要求
 * 「已绑 MFA → 6 位动态码；未绑 → 登录密码」。但两个面板此前都只把
 * 密码留在前端做假校验，请求里根本不带任何二次校验，于是必然 403。
 *
 * 这里按账号是否已绑 MFA 二选一：绑了就给动态码输入，
 * 没绑才给密码输入。前端不做任何比对，全部交给服务端判定。
 */
export function ReauthField({
  mfaEnabled,
  password,
  onPasswordChange,
  code,
  onCodeChange,
  hint,
}: {
  mfaEnabled: boolean
  password: string
  onPasswordChange: (v: string) => void
  code: string
  onCodeChange: (v: string) => void
  hint?: string
}) {
  if (mfaEnabled) {
    return (
      <div className="reauth">
        <div className="reauth__label">
          <SafetyCertificateOutlined /> 动态验证码
        </div>
        <Input
          value={code}
          onChange={(e) => onCodeChange(e.target.value.replace(/\D/g, '').slice(0, 6))}
          placeholder="验证器上的 6 位动态码"
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={6}
          size="large"
          className="reauth__code"
        />
        <p className="reauth__hint">{hint ?? '资金操作每次都需要输入手机验证器上的动态码'}</p>
      </div>
    )
  }
  return (
    <div className="reauth">
      <div className="reauth__label">
        <KeyOutlined /> 登录密码
      </div>
      <Input.Password
        value={password}
        onChange={(e) => onPasswordChange(e.target.value)}
        placeholder="输入当前管理员的登录密码"
        autoComplete="current-password"
        size="large"
      />
      <p className="reauth__hint">
        {hint ?? '资金操作需要确认是本人；绑定动态验证器后可改用动态码'}
      </p>
    </div>
  )
}

/** 二次校验是否已填写（用于禁用提交按钮，不做任何本地比对） */
export function reauthReady(mfaEnabled: boolean, password: string, code: string): boolean {
  return mfaEnabled ? /^\d{6}$/.test(code.trim()) : password.trim().length > 0
}

/** 组出请求体里的二次校验字段：只传一种，避免后端拿到用不上的那个 */
export function reauthPayload(
  mfaEnabled: boolean,
  password: string,
  code: string,
): { password: string; mfaCode: string } {
  return mfaEnabled
    ? { password: '', mfaCode: code.trim() }
    : { password: password, mfaCode: '' }
}
