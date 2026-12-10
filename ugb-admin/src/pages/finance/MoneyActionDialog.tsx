import { App, Button, Form, Modal } from 'antd'
import { useState, type ReactNode } from 'react'
import type { MoneyReauth } from '../../api/admin'
import { ReauthField } from '../../components/ReauthField'
import { useIsMobile } from '../../hooks/useIsMobile'
import { moneyErrorMessage, useMoneyReauth } from './moneyReauth'
import './money-action.css'

/**
 * 资金写操作的统一确认弹窗（#73）。
 *
 * 为什么做成一个共用弹窗：关单 / 商城退款 / 商家结算 / 福利池调整四个入口
 * 都要「确认文案 + 附加字段（原因、流水号、凭证号）+ 二次校验」这一套，
 * 各写一份必然在错误处理与动态码清空上走样。这里一次收敛：
 *   ① 必填的附加字段由调用方管 state，用 fields/fieldsReady 传进来；
 *   ② 二次校验用 ReauthField（按 me.mfaEnabled 自动切动态码/密码）；
 *   ③ 失败按 moneyErrorMessage 分三种（未绑 MFA / 输入错误 / 尝试过多）说清楚，
 *      并清空动态码——动态码一次性，拿旧码重试只会继续 403。
 */
export type MoneyActionDialogProps = {
  open: boolean
  title: ReactNode
  /** 弹窗顶部的风险说明（会原样展示，请写清不可逆后果） */
  intro?: ReactNode
  okText: string
  danger?: boolean
  /** 附加字段（Form.Item / 受控 Input…），由调用方管理取值 */
  fields?: ReactNode
  /** 附加字段是否已填写完整；false 时提交按钮禁用并展示 fieldsHint */
  fieldsReady?: boolean
  fieldsHint?: ReactNode
  /** 二次校验输入框下方的说明（默认值与 ReauthField 一致） */
  reauthHint?: string
  /** 成功提示；给出即由弹窗统一提示 */
  successText?: string
  /** 成功后的回调（一般用来刷新列表） */
  onDone?: () => void
  onCancel: () => void
  /** 真正的写请求：拿组好的二次校验字段，失败请直接抛错（弹窗负责文案与清空） */
  onSubmit: (reauth: MoneyReauth) => Promise<unknown>
}

export function MoneyActionDialog({
  open,
  title,
  intro,
  okText,
  danger,
  fields,
  fieldsReady = true,
  fieldsHint,
  reauthHint,
  successText = '已提交',
  onDone,
  onCancel,
  onSubmit,
}: MoneyActionDialogProps) {
  const { message } = App.useApp()
  const mobile = useIsMobile()
  const auth = useMoneyReauth(open)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // 关闭动画结束后再清空：上一次的密码/动态码/错误绝不能带进下一次资金操作。
  // 用 afterOpenChange 而不是 useEffect —— effect 里的同步 setState 会多一轮渲染，
  // 而且「打开时清空」会把用户刚敲进去的内容擦掉。
  const afterOpenChange = (opened: boolean) => {
    if (opened || saving) return
    auth.reset()
    setError('')
  }

  const close = () => {
    if (saving) return
    onCancel()
  }

  const submit = async () => {
    if (saving) return
    if (!fieldsReady) {
      message.error(typeof fieldsHint === 'string' ? fieldsHint : '请先补全必填项')
      return
    }
    if (!auth.ready) {
      message.error(
        auth.mfaEnabled ? '请输入验证器上的 6 位动态码' : '请输入当前管理员的登录密码',
      )
      return
    }
    setSaving(true)
    setError('')
    try {
      await onSubmit(auth.payload())
      message.success(successText)
      onDone?.()
      onCancel()
    } catch (e) {
      const text = moneyErrorMessage(e, auth.mfaEnabled)
      setError(text)
      message.error(text)
      // 动态码是一次性的：失败后必须清空，逼用户重新取码（#73）
      if (auth.mfaEnabled) auth.clearCode()
    } finally {
      setSaving(false)
    }
  }

  const canSubmit = fieldsReady && auth.ready && !saving

  return (
    <Modal
      open={open}
      title={title}
      width={480}
      centered
      className="money-dialog"
      okText={okText}
      cancelText="取消"
      confirmLoading={saving}
      okButtonProps={{ danger, disabled: !canSubmit }}
      onOk={() => void submit()}
      onCancel={close}
      afterOpenChange={afterOpenChange}
      destroyOnClose
      maskClosable={!saving}
    >
      {intro ? <div className="money-dialog__intro">{intro}</div> : null}

      <Form
        layout="vertical"
        size={mobile ? 'large' : 'middle'}
        requiredMark="optional"
        className="money-dialog__form"
      >
        {fields}
        <ReauthField
          mfaEnabled={auth.mfaEnabled}
          password={auth.password}
          onPasswordChange={auth.setPassword}
          code={auth.code}
          onCodeChange={auth.setCode}
          hint={reauthHint}
        />
      </Form>

      {!fieldsReady && fieldsHint ? (
        <p className="money-dialog__hint">{fieldsHint}</p>
      ) : null}

      {error ? (
        <div className="money-dialog__error" role="alert">
          {error}
        </div>
      ) : null}

      <p className="money-dialog__foot">
        资金类操作写入审计且不可撤销；提交前请核对金额与对象。
      </p>
    </Modal>
  )
}

/** 行内触发按钮：与各页现有 size="small" type="text" 的行内风格一致 */
export function MoneyActionTrigger({
  label,
  danger,
  primary,
  onClick,
}: {
  label: string
  danger?: boolean
  /** 主操作（如「确认打款」）用 primary，其余保持行内 text 风格 */
  primary?: boolean
  onClick: () => void
}) {
  return (
    <Button size="small" type={primary ? 'primary' : 'text'} danger={danger} onClick={onClick}>
      {label}
    </Button>
  )
}
