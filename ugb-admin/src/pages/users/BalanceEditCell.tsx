import { useState } from 'react'
import type { Row } from '../../api/http'
import { Money, str } from '../../components/cells'
import { useIsMobile } from '../../hooks/useIsMobile'
import { WalletAdjustSheet } from './WalletAdjustSheet'
import type { WalletPool } from './walletAdjustAuth'

/** 余额调账入口：移动端点按打开 sheet；桌面双击同样打开统一面板 */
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
    e.stopPropagation()
    setOpen(true)
  }

  return (
    <>
      <button
        type="button"
        className={`dt__money-edit${mobile ? ' dt__money-edit--tap' : ''}`}
        title={mobile ? '点按调账' : '双击调账'}
        onClick={mobile ? openSheet : undefined}
        onDoubleClick={!mobile ? openSheet : undefined}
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
