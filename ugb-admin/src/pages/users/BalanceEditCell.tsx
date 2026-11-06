import { useState } from 'react'
import type { Row } from '../../api/http'
import { Money, str } from '../../components/cells'
import { useIsMobile } from '../../hooks/useIsMobile'
import { WalletAdjustSheet } from './WalletAdjustSheet'
import type { WalletPool } from './walletAdjustAuth'

/** 余额调账入口：单击/双击均可打开统一面板（桌面与移动一致）。 */
export function BalanceEditCell({
  row,
  pool,
  value,
  onSaved,
}: {
  row: Row
  pool: WalletPool
  value: number
  onSaved: () => void
}) {
  const mobile = useIsMobile()
  const [open, setOpen] = useState(false)

  const openSheet = (e: React.SyntheticEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setOpen(true)
  }

  return (
    <>
      <button
        type="button"
        className={`dt__money-edit${mobile ? ' dt__money-edit--tap' : ' dt__money-edit--desk'}`}
        title="点按或双击调账"
        aria-label={`调账 ${pool === 'welfare' ? '福利' : '充值'} U币`}
        onClick={openSheet}
        onDoubleClick={openSheet}
      >
        <Money value={value} />
        {mobile ? <span className="dt__money-edit-hint">调</span> : null}
      </button>
      <WalletAdjustSheet
        open={open}
        target={
          open
            ? {
                userId: str(row, 'id'),
                nickname: str(row, 'nickname') || undefined,
                pool,
                current: value,
              }
            : null
        }
        onClose={() => setOpen(false)}
        onSaved={onSaved}
      />
    </>
  )
}
