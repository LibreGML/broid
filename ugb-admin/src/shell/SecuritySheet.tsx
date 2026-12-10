import { App, Alert, Button, Input, Modal, Skeleton } from 'antd'
import {
  CheckCircleFilled,
  CopyOutlined,
  LockOutlined,
  ReloadOutlined,
  SafetyOutlined,
} from '@ant-design/icons'
import { useCallback, useEffect, useRef, useState } from 'react'
import QRCode from 'qrcode'
import { api } from '../api/admin'

/**
 * SecuritySheet —— 安全设置（动态验证器 / MFA 绑定）。
 *
 * 为什么必须有这个界面：#74 起资金类角色（finance_admin / super_admin）
 * 未绑定 MFA 时一律拒绝调账与改价（403 ADMIN_MFA_REQUIRED），
 * 但管理端此前只有后端接口、没有绑定入口，运营在界面上根本绑不了，
 * 只能去命令行调 curl —— 等于把安全能力锁在了运维之外。
 *
 * 绑定分两步且必须一次做完：
 * 1. setup 生成 secret 并落库（此时登录就会开始要求动态码）
 * 2. 扫码后把 App 显示的 6 位码提交 enable
 * 半途停在 setup 会把自己的账号卡在门外（登录要码、验证器里却没 secret），
 * 所以这里把 secret 同时给二维码和可复制的文本，随时能补录。
 */
export function SecuritySheet({
  open,
  onClose,
  mfaEnabled,
  moneyRole,
  onBound,
}: {
  open: boolean
  onClose: () => void
  mfaEnabled: boolean
  moneyRole: boolean
  onBound: () => void
}) {
  const { message } = App.useApp()
  const [otpauthUrl, setOtpauthUrl] = useState('')
  const [secret, setSecret] = useState('')
  const [qr, setQr] = useState('')
  const [code, setCode] = useState('')
  const [busy, setBusy] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  // 已经 setup 过就不再重复生成：重复 setup 会把之前扫进验证器的 secret 换掉，
  // 用户手里那个码立刻失效，等于自己把自己锁在外面。
  const setupDone = useRef(false)

  const reset = useCallback(() => {
    setOtpauthUrl('')
    setSecret('')
    setQr('')
    setCode('')
    setError('')
    setupDone.current = false
  }, [])

  useEffect(() => {
    if (!open) {
      reset()
      return
    }
    if (mfaEnabled || setupDone.current) return
    let alive = true
    setLoading(true)
    api
      .mfaSetup()
      .then(async (res) => {
        if (!alive) return
        const url = res.otpauthUrl ?? ''
        setOtpauthUrl(url)
        // secret 从 otpauthUrl 里取出来，给「扫码失败」的用户手动录入用
        const m = /[?&]secret=([^&]+)/.exec(url)
        setSecret(m ? decodeURIComponent(m[1]) : '')
        setupDone.current = true
        if (url) {
          try {
            const dataUrl = await QRCode.toDataURL(url, { margin: 1, width: 220 })
            if (alive) setQr(dataUrl)
          } catch {
            if (alive) setQr('')
          }
        }
      })
      .catch(() => {
        if (alive) setError('生成绑定信息失败，请重试')
      })
      .finally(() => {
        if (alive) setLoading(false)
      })
    return () => {
      alive = false
    }
  }, [open, mfaEnabled, reset])

  const submit = async () => {
    const trimmed = code.trim()
    if (!/^\d{6}$/.test(trimmed)) {
      setError('请输入验证器上的 6 位动态码')
      return
    }
    setBusy(true)
    setError('')
    try {
      await api.mfaEnable(trimmed)
      message.success('动态验证器已绑定，资金操作可用')
      onBound()
      onClose()
    } catch {
      setError('动态码不正确或已失效，请用最新一码重试')
    } finally {
      setBusy(false)
    }
  }

  const copySecret = async () => {
    try {
      await navigator.clipboard.writeText(secret)
      message.success('已复制密钥')
    } catch {
      message.error('复制失败，请手动选择文本')
    }
  }

  const footer = mfaEnabled
    ? [
        <Button key="close" onClick={onClose}>
          关闭
        </Button>,
      ]
    : [
        <Button key="cancel" onClick={onClose} disabled={busy}>
          稍后再说
        </Button>,
        <Button
          key="ok"
          type="primary"
          loading={busy}
          disabled={loading || !otpauthUrl}
          onClick={() => {
            void submit()
          }}
        >
          完成绑定
        </Button>,
      ]

  return (
    <Modal
      open={open}
      title={
        <span className="sec__title">
          <SafetyOutlined /> 安全设置
        </span>
      }
      width={440}
      centered
      rootClassName="sec-modal-root"
      className="sec-modal"
      onCancel={onClose}
      destroyOnClose
      maskClosable={!busy}
      footer={footer}
    >
      {mfaEnabled ? (
        <div className="sec__done">
          <CheckCircleFilled className="sec__done-icon" />
          <b>动态验证器已绑定</b>
          <p>
            调账、改价等资金操作已可用。每次资金操作会要求输入验证器上的 6 位动态码。
          </p>
        </div>
      ) : (
        <div className="sec__flow">
          {moneyRole ? (
            <Alert
              type="warning"
              showIcon
              className="sec__alert"
              message="资金类角色需要绑定动态验证器"
              description="未绑定前，调账与改价会直接返回 403。绑定只需一次。"
            />
          ) : (
            <Alert
              type="info"
              showIcon
              className="sec__alert"
              message="可选：绑定动态验证器"
              description="绑定后登录与高风险操作会多一道动态码校验。"
            />
          )}

          {loading ? (
            <Skeleton active paragraph={{ rows: 4 }} />
          ) : (
            <>
              <ol className="sec__steps">
                <li>用验证器 App 扫码，或手动输入下方密钥</li>
                <li>把 App 显示的 6 位动态码填进来</li>
              </ol>

              <div className="sec__qr-wrap">
                {qr ? (
                  <img src={qr} alt="动态验证器二维码" className="sec__qr" />
                ) : (
                  <div className="sec__qr sec__qr--empty">二维码生成失败，请用下方密钥手动录入</div>
                )}
              </div>

              {secret ? (
                <div className="sec__secret">
                  <span className="sec__secret-label">密钥</span>
                  <code className="sec__secret-value">{secret}</code>
                  <Button
                    type="text"
                    size="small"
                    icon={<CopyOutlined />}
                    onClick={() => {
                      void copySecret()
                    }}
                    title="复制密钥"
                  />
                </div>
              ) : null}

              <div className="sec__input">
                <LockOutlined className="sec__input-icon" />
                <Input
                  value={code}
                  onChange={(e) => setCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
                  onPressEnter={() => {
                    void submit()
                  }}
                  placeholder="6 位动态码"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  maxLength={6}
                  size="large"
                  className="sec__input-field"
                />
              </div>

              {error ? <p className="sec__error">{error}</p> : null}

              <p className="sec__hint">
                <ReloadOutlined /> 提交前请勿刷新：这一步会写入密钥，中断后需要用上方密钥手动补录。
              </p>
            </>
          )}
        </div>
      )}
    </Modal>
  )
}
