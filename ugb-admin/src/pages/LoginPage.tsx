import { LockOutlined, MoonOutlined, SafetyOutlined, SunOutlined, UserOutlined } from '@ant-design/icons'
import { Alert, Button, Form, Input, Tooltip } from 'antd'
import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api/admin'
import { ApiError } from '../api/http'
import { useAuthStore } from '../stores/auth'
import type { AdminRole } from '../api/types'
import { systemMode, useThemeStore } from '../theme/themeStore'
import { primeThemeTransition } from '../theme/themeTransition'

type FormValues = { username: string; password: string; mfaCode?: string }

export default function LoginPage() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const signIn = useAuthStore((s) => s.signIn)
  const mode = useThemeStore((s) => s.mode)
  const toggleMode = useThemeStore((s) => s.toggleMode)

  const [loading, setLoading] = useState(false)
  const [needMfa, setNeedMfa] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const effectiveMode = mode === 'system' ? systemMode() : mode

  const onFinish = async (values: FormValues) => {
    setLoading(true)
    setError(null)
    try {
      const result = await api.login(values.username, values.password, values.mfaCode)
      if ('needMfa' in result && result.needMfa) {
        setNeedMfa(true)
        setError(null)
        return
      }
      signIn(result.token, result.displayName, result.roles as AdminRole[], result.expiresIn)
      // 回跳地址有两种写法：路由守卫给的是 basename 已剥掉的路径（/users），
      // 401 拦截器给的是带 basename 的完整 pathname（/admin/users）。
      // 只认带前缀的一种时，非根路径部署登录后一律回工作台、丢掉原来页面（#57）。
      const from = params.get('from') ?? ''
      const base = import.meta.env.BASE_URL.replace(/\/$/, '')
      const stripped =
        base && (from === base || from.startsWith(`${base}/`))
          ? from.slice(base.length) || '/'
          : from
      // 只接受站内绝对路径：不接受 //host 或 http(s):// 这类站外跳转。
      const target =
        stripped.startsWith('/') &&
        !stripped.startsWith('//') &&
        !stripped.startsWith('/login')
          ? stripped
          : '/dashboard'
      navigate(target, { replace: true })
    } catch (e) {
      setError(e instanceof ApiError ? e.message : '登录失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login">
      <div className="login__mode">
        <Tooltip title={effectiveMode === 'dark' ? '切到浅色' : '切到深色'}>
          <button
            type="button"
            className="icon-btn login__mode-toggle"
            onClick={(event) => {
              primeThemeTransition(event.currentTarget)
              toggleMode()
            }}
            aria-label={effectiveMode === 'dark' ? '切到浅色模式' : '切到深色模式'}
          >
            {effectiveMode === 'dark' ? <SunOutlined /> : <MoonOutlined />}
          </button>
        </Tooltip>
      </div>

      <div className="login__card">
        <div className="login__logo" aria-hidden>
          U
        </div>
        <h1 className="login__title">游个伴管理端</h1>
        <p className="login__sub">请使用运营分配的员工账号登录</p>

        {error ? (
          <Alert
            type="error"
            showIcon
            message={error}
            style={{ marginBottom: 16 }}
            closable
            onClose={() => setError(null)}
          />
        ) : null}

        {needMfa ? (
          <Alert
            type="info"
            showIcon
            message="该账号已开启二次验证，请输入动态验证码"
            style={{ marginBottom: 16 }}
          />
        ) : null}

        <Form<FormValues> layout="vertical" onFinish={onFinish} requiredMark={false} size="large">
          <Form.Item
            name="username"
            label="账号"
            rules={[{ required: true, message: '请输入账号' }]}
          >
            <Input prefix={<UserOutlined />} placeholder="员工账号" autoComplete="username" autoFocus />
          </Form.Item>

          <Form.Item
            name="password"
            label="密码"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="密码"
              autoComplete="current-password"
            />
          </Form.Item>

          {needMfa ? (
            <Form.Item
              name="mfaCode"
              label="动态验证码"
              rules={[{ required: true, message: '请输入 6 位验证码' }]}
            >
              <Input
                prefix={<SafetyOutlined />}
                placeholder="6 位验证码"
                inputMode="numeric"
                maxLength={6}
                autoFocus
              />
            </Form.Item>
          ) : null}

          <Button type="primary" htmlType="submit" block size="large" loading={loading}>
            登录
          </Button>
        </Form>

        <div className="login__foot">仅限授权员工访问 · 所有操作均写入审计日志</div>
      </div>
    </div>
  )
}
