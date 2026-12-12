import { SearchOutlined } from '@ant-design/icons'
import { Modal } from 'antd'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ALL_NAV_ITEMS } from './nav'
import { usePermissions } from '../stores/auth'

type Entry = {
  key: string
  perm: (typeof ALL_NAV_ITEMS)[number]['perm']
  label: string
  group: string
  path: string
  hue: number
  haystack: string
}

const ENTRIES: Entry[] = ALL_NAV_ITEMS.map((i) => ({
  key: i.path,
  perm: i.perm,
  label: i.label,
  group: i.group,
  path: i.path,
  hue: i.hue,
  haystack: `${i.label} ${i.group} ${i.keywords ?? ''} ${i.path}`.toLowerCase(),
}))

/** 空输入时只给「常用页」，不把 54 个全铺出来 —— 面板是搜索用的，不是目录 */
const SUGGEST_PATHS = [
  '/dashboard',
  '/users',
  '/content/audits',
  '/moderation/reports',
  '/vip/plans',
  '/finance/ledgers',
  '/mall/orders',
  '/system/audits',
]

/**
 * 命令面板 —— 紧凑搜索（⌘K）。
 *
 * 不做「全屏瓦片目录」：它是用来搜的，不是用来翻的。
 * 结构只有三行：搜索框 / 最多 7 条结果 / 一行快捷键提示。
 * 高度最大 440，宽最大 620；手机上宽满、高不超过 70vh，列表内部滚。
 */
export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [cursor, setCursor] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const can = usePermissions()
  const entries = useMemo(() => ENTRIES.filter((e) => can(e.perm)), [can])

  const results = useMemo(() => {
    const needle = query.trim().toLowerCase()
    if (!needle) {
      const picks = entries.filter((e) => SUGGEST_PATHS.includes(e.path))
      return (picks.length ? picks : entries).slice(0, 7)
    }
    const tokens = needle.split(/\s+/)
    return entries.filter((e) => tokens.every((t) => e.haystack.includes(t))).slice(0, 20)
  }, [query, entries])

  useEffect(() => {
    if (!open) return
    setQuery('')
    setCursor(0)
    const id = window.setTimeout(() => inputRef.current?.focus(), 60)
    return () => window.clearTimeout(id)
  }, [open])

  useEffect(() => setCursor(0), [query])

  useEffect(() => {
    listRef.current?.querySelector('.palette__row--active')?.scrollIntoView({ block: 'nearest' })
  }, [cursor])

  const go = (path: string) => {
    navigate(path)
    onClose()
  }

  return (
    <Modal
      open={open}
      onCancel={onClose}
      maskClosable
      keyboard
      footer={null}
      closable={false}
      width={620}
      destroyOnClose
      styles={{ body: { padding: 0 }, content: { padding: 0, overflow: 'hidden' } }}
      className="palette-modal"
    >
      <div
        onKeyDown={(e) => {
          if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
            e.preventDefault()
            setCursor((c) => Math.min(c + 1, results.length - 1))
          } else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
            e.preventDefault()
            setCursor((c) => Math.max(c - 1, 0))
          } else if (e.key === 'Enter' && results[cursor]) {
            e.preventDefault()
            go(results[cursor].path)
          } else if (e.key === 'Escape') {
            e.preventDefault()
            onClose()
          }
        }}
      >
        <div className="palette__search">
          <SearchOutlined />
          <input
            ref={inputRef}
            value={query}
            placeholder="搜索页面…"
            onChange={(e) => setQuery(e.target.value)}
            aria-label="搜索页面"
          />
          {query ? (
            <button
              type="button"
              className="palette__clear"
              onClick={() => {
                setQuery('')
                inputRef.current?.focus()
              }}
              aria-label="清空"
            >
              ✕
            </button>
          ) : null}
        </div>

        <div className="palette__list" ref={listRef} role="listbox">
          {results.length === 0 ? (
            <div className="palette__empty">没有匹配「{query}」的页面</div>
          ) : (
            results.map((e, i) => (
              <button
                key={e.key}
                type="button"
                role="option"
                aria-selected={i === cursor}
                className={`palette__row${i === cursor ? ' palette__row--active' : ''}`}
                style={{ ['--rail-hue' as string]: String(e.hue) }}
                onMouseEnter={() => setCursor(i)}
                onClick={() => go(e.path)}
              >
                <span className="palette__dot" aria-hidden />
                <span className="palette__label">{e.label}</span>
                <span className="palette__group">{e.group}</span>
              </button>
            ))
          )}
        </div>

        <div className="palette__foot">
          <span>↑↓ 选择</span>
          <span>⏎ 进入</span>
          <span>Esc 关闭</span>
        </div>
      </div>
    </Modal>
  )
}
