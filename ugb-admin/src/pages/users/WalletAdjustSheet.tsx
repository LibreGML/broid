import { LockOutlined } from '@ant-design/icons'
import { App, Button, Drawer, Input, InputNumber, Modal, Segmented } from 'antd'
import { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api/admin'
import { ApiError } from '../../api/http'
import { useIsMobile } from '../../hooks/useIsMobile'
import {
  isWalletUnlocked,
  markWalletUnlocked,
  newIdempotencyKey,
  poolLabel,
  WALLET_EDIT_PASSWORD,
  type WalletPool,
} from './walletAdjustAuth'

const QUICK_DELTAS = [10, 100, 1000, -10, -100] as const

export type WalletAdjustTarget = {
  userId: string
  nickname?: string
  pool: WalletPool
  current: number
  /** 若未指定池，sheet 内可切换；有 currentPaid 时用于切换后展示 */
  allowPoolSwitch?: boolean
  currentPaid?: number
  currentWelfare?: number
}

type Props = {
  open: boolean
  target: WalletAdjustTarget | null
  onClose: () => void
  onSaved: () => void
}

/**
 * 调账面板：移动端底部 sheet，桌面居中 Modal。
 *
 * 布局按「行组」排，不再一行一个控件：
 *   ① 身份行（ID + 昵称 + 池切换）
 *   ② 余额行（当前 → 调整后，左右并列，中间箭头）
 *   ③ 变动行（实时变动徽章，与余额同一块）
 *   ④ 快捷行（+10 +100 +1000 -10 -100 清零，一行排完）
 *   ⑤ 授权行（仅未解锁时出现）
 * 这样在任何屏幕上都不会撑出视口：总高约 320，桌面与手机都能完整显示。
 */
export function WalletAdjustSheet({ open, target, onClose, onSaved }: Props) {
  const { message } = App.useApp()
  const mobile = useIsMobile()
  const [pool, setPool] = useState<WalletPool>('welfare')
  const [draft, setDraft] = useState(0)
  const [pwd, setPwd] = useState('')
  const [needUnlock, setNeedUnlock] = useState(false)
  const [saving, setSaving] = useState(false)
  const idemRef = useRef<string | null>(null)

  const current = useMemo(() => {
    if (!target) return 0
    if (target.allowPoolSwitch) {
      if (pool === 'welfare') return Number(target.currentWelfare ?? target.current ?? 0)
      return Number(target.currentPaid ?? target.current ?? 0)
    }
    return Number(target.current ?? 0)
  }, [target, pool])

  useEffect(() => {
    if (!open || !target) return
    setPool(target.pool)
    setDraft(Number(target.current ?? 0))
    setPwd('')
    setNeedUnlock(!isWalletUnlocked())
    idemRef.current = null
    // 仅在打开/切换用户时重置；勿依赖 target 对象引用（父组件每帧可能新建）
  }, [open, target?.userId, target?.pool, target?.current]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!open || !target?.allowPoolSwitch) return
    setDraft(current)
    idemRef.current = null
  }, [pool]) // eslint-disable-line react-hooks/exhaustive-deps -- only re-sync when pool toggles

  const delta = Math.trunc(Number(draft)) - current
  const validDraft = Number.isFinite(draft) && draft >= 0

  const tryUnlock = () => {
    if (pwd !== WALLET_EDIT_PASSWORD) {
      message.error('密码错误')
      return false
    }
    markWalletUnlocked()
    setNeedUnlock(false)
    setPwd('')
    message.success('已解锁本会话调账')
    return true
  }

  const applyQuick = (d: number) => {
    setDraft((v) => Math.max(0, Math.trunc(Number(v)) + d))
    idemRef.current = null
  }

  const submit = async () => {
    if (!target || saving) return
    if (needUnlock && !tryUnlock()) return
    if (!validDraft) {
      message.error('请输入非负整数')
      return
    }
    const next = Math.trunc(Number(draft))
    const d = next - current
    if (d === 0) {
      message.info('余额未变化')
      onClose()
      return
    }
    if (!idemRef.current) idemRef.current = newIdempotencyKey()
    const key = idemRef.current
    setSaving(true)
    try {
      const res = await api.adjustWallet(target.userId, pool, d, key)
      const note = res?.replayed ? '（幂等重放）' : ''
      message.success(
        `已将${poolLabel(pool)}调整为 ${next.toLocaleString('zh-CN')}（${d > 0 ? '+' : ''}${d}）${note}`,
      )
      idemRef.current = null
      onSaved()
      onClose()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '调账失败')
    } finally {
      setSaving(false)
    }
  }

  const body = target ? (
    <div className="was">
      {/* ① 身份行：ID / 昵称 + 池切换 */}
      <div className="was__head">
        <div className="was__who">
          <span className="was__who-id">#{target.userId}</span>
          {target.nickname ? <span className="was__who-name">{target.nickname}</span> : null}
        </div>
        {target.allowPoolSwitch ? (
          <Segmented
            size="small"
            className="was__pool"
            value={pool}
            onChange={(v) => setPool(v as WalletPool)}
            options={[
              { label: '福利 U 币', value: 'welfare' },
              { label: '充值 U 币', value: 'paid' },
            ]}
          />
        ) : (
          <span className="was__pool-tag">{poolLabel(pool)}</span>
        )}
      </div>

      {/* ② 余额行：当前 → 调整后，左右并列；变动贴在下方同一块 */}
      <div className="was__balance">
        <div className="was__col">
          <span className="was__col-k">当前余额</span>
          <span className="was__col-v num">{current.toLocaleString('zh-CN')}</span>
        </div>
        <span className="was__arrow" aria-hidden>
          →
        </span>
        <div className="was__col was__col--edit">
          <span className="was__col-k">调整为</span>
          <InputNumber
            className="was__input"
            min={0}
            precision={0}
            value={draft}
            disabled={saving}
            controls={false}
            inputMode="numeric"
            keyboard
            onChange={(v) => {
              setDraft(Number(v ?? 0))
              idemRef.current = null
            }}
          />
        </div>
      </div>

      {/* ③ 变动行：与余额同块，紧跟其后 */}
      <div
        className={`was__delta${delta > 0 ? ' was__delta--pos' : delta < 0 ? ' was__delta--neg' : ''}`}
      >
        {delta === 0 ? '余额不变' : `变动 ${delta > 0 ? '+' : ''}${delta.toLocaleString('zh-CN')}`}
      </div>

      {/* ④ 快捷行：一行排完，不再换行零散 */}
      <div className="was__quick" role="group" aria-label="快捷调整">
        {QUICK_DELTAS.map((d) => (
          <button
            key={d}
            type="button"
            className={`was__chip${d < 0 ? ' was__chip--neg' : ''}`}
            disabled={saving}
            onClick={() => applyQuick(d)}
          >
            {d > 0 ? `+${d}` : d}
          </button>
        ))}
        <button
          type="button"
          className="was__chip was__chip--muted"
          disabled={saving || current === 0}
          onClick={() => {
            setDraft(0)
            idemRef.current = null
          }}
        >
          清零
        </button>
      </div>

      {/* ⑤ 授权行：仅未解锁时出现，与输入框同行 */}
      {needUnlock ? (
        <div className="was__unlock">
          <span className="was__unlock-title">
            <LockOutlined />
            操作密码
          </span>
          <Input.Password
            size="middle"
            placeholder="输入后可确认"
            value={pwd}
            autoComplete="current-password"
            onChange={(e) => setPwd(e.target.value)}
            onPressEnter={() => void submit()}
          />
        </div>
      ) : null}

      <p className="was__note">写入资产流水与审计；不可撤销，冲正请反向再调。</p>
    </div>
  ) : null

  const footer = (
    <div className="was__actions">
      <Button onClick={onClose} disabled={saving}>
        取消
      </Button>
      <Button
        type="primary"
        danger={delta < 0}
        loading={saving}
        disabled={!target || !validDraft || (delta === 0 && !needUnlock)}
        onClick={() => void submit()}
      >
        {needUnlock ? '解锁并确认' : delta === 0 ? '无需调整' : '确认调账'}
      </Button>
    </div>
  )

  const title = target
    ? target.allowPoolSwitch
      ? '调账'
      : `调账 · ${poolLabel(pool)}`
    : '调账'

  if (mobile) {
    return (
      <Drawer
        open={open}
        title={title}
        placement="bottom"
        height="auto"
        rootClassName="was-drawer"
        className="mobile-sheet was-drawer"
        onClose={onClose}
        destroyOnClose
        maskClosable={!saving}
        footer={footer}
      >
        {body}
      </Drawer>
    )
  }

  return (
    <Modal
      open={open}
      title={title}
      width={420}
      centered
      className="was-modal"
      rootClassName="was-modal-root"
      onCancel={onClose}
      destroyOnClose
      maskClosable={!saving}
      footer={footer}
    >
      {body}
    </Modal>
  )
}
