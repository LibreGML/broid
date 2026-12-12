import {
  ArrowLeftOutlined,
  CheckCircleOutlined,
  CloseOutlined,
  ReloadOutlined,
  SendOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Avatar, Button, Empty, Input, Segmented, Skeleton, Tag } from 'antd'
import dayjs from 'dayjs'
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api/admin'
import { ApiError } from '../../api/http'
import type { CsMessage, CsMessagePage, CsThread } from '../../api/types'
import { Chip, EmptyState, PageHeader } from '../../components/ui'
import { resolveMediaUrl } from '../../components/cells'
import { useIsMobile } from '../../hooks/useIsMobile'
import './cs.css'

type ThreadFilter = 'all' | 'open' | 'closed'
type MessagePayload =
  | { kind: 'text'; text: string }
  | { kind: 'image'; url: string }
  | { kind: 'voice'; url: string; seconds: number }

const IMAGE_PREFIX = '[cs:image]\n'
const VOICE_PATTERN = /^\[cs:voice:(\d+)]\n([\s\S]+)$/
const IMAGE_HOSTS = new Set(['pic.jsxzygb.com', 'minip.jsxzygb.com'])
const EMPTY_THREADS: CsThread[] = []
const EMPTY_MESSAGES: CsMessage[] = []

function isNearTimelineBottom(element: HTMLDivElement | null): boolean {
  return !element || element.scrollHeight - element.scrollTop - element.clientHeight < 96
}

function safeMediaUrl(raw: string): string | null {
  const resolved = resolveMediaUrl(raw)
  if (!resolved) return null
  try {
    const parsed = new URL(resolved, window.location.origin)
    const sameOrigin = parsed.origin === window.location.origin
    const allowlisted = parsed.protocol === 'https:' && IMAGE_HOSTS.has(parsed.hostname)
    return sameOrigin || allowlisted ? parsed.href : null
  } catch {
    return null
  }
}

function parseMessageContent(rawValue: unknown): MessagePayload {
  const raw = typeof rawValue === 'string' ? rawValue : String(rawValue ?? '')
  const trimmed = raw.trim()
  if (trimmed.startsWith(IMAGE_PREFIX)) {
    const url = safeMediaUrl(trimmed.slice(IMAGE_PREFIX.length).trim())
    if (url) return { kind: 'image', url }
  }
  const voice = VOICE_PATTERN.exec(trimmed)
  if (voice) {
    const url = safeMediaUrl(voice[2].trim())
    if (url) return { kind: 'voice', url, seconds: Number(voice[1]) || 1 }
  }
  return { kind: 'text', text: raw }
}

function formatDateTime(value: string): string {
  const parsed = dayjs(value)
  return parsed.isValid() ? parsed.format('MM-DD HH:mm') : '时间未知'
}

function messageId(value: CsMessage['id']): string {
  return String(value)
}

function compareMessages(a: CsMessage, b: CsMessage): number {
  const leftId = Number(messageId(a.id))
  const rightId = Number(messageId(b.id))
  if (Number.isFinite(leftId) && Number.isFinite(rightId) && leftId !== rightId) return leftId - rightId
  const leftTime = dayjs(a.createdAt).valueOf()
  const rightTime = dayjs(b.createdAt).valueOf()
  if (Number.isFinite(leftTime) && Number.isFinite(rightTime) && leftTime !== rightTime) return leftTime - rightTime
  return messageId(a.id).localeCompare(messageId(b.id))
}

function mergeMessages(...groups: CsMessage[][]): CsMessage[] {
  const byId = new Map<string, CsMessage>()
  groups.flat().forEach((item) => byId.set(messageId(item.id), item))
  return [...byId.values()].sort(compareMessages)
}

function displayName(thread: CsThread): string {
  const nickname = thread.nickname?.trim()
  if (nickname) return nickname
  return thread.userId ? `用户 ${thread.userId}` : `访客 ${thread.guestId || '匿名'}`
}

function avatarUrl(thread: CsThread): string | undefined {
  return thread.avatarUrl ? safeMediaUrl(thread.avatarUrl) ?? undefined : undefined
}

function MessageBody({ content }: { content: string }) {
  const payload = parseMessageContent(content)
  if (payload.kind === 'image') {
    return (
      <a className="cs__media-link" href={payload.url} target="_blank" rel="noreferrer" aria-label="打开用户发送的图片">
        <img className="cs__message-image" src={payload.url} alt="用户发送的图片" loading="lazy" />
      </a>
    )
  }
  if (payload.kind === 'voice') {
    return (
      <div className="cs__voice-message">
        <div className="cs__voice-caption"><span>语音消息</span><span>{payload.seconds} 秒</span></div>
        <audio controls preload="metadata" src={payload.url} aria-label={`用户发送的 ${payload.seconds} 秒语音`} />
      </div>
    )
  }
  return <div className="cs__message-text">{payload.text || '（空消息）'}</div>
}

export default function CsInboxPage() {
  const { message, modal } = App.useApp()
  const qc = useQueryClient()
  const mobile = useIsMobile()
  const [activeKey, setActiveKey] = useState<string | null>(null)
  const activeKeyRef = useRef<string | null>(null)
  const [mobileConversationOpen, setMobileConversationOpen] = useState(false)
  const [drafts, setDrafts] = useState<Record<string, string>>({})
  const [filter, setFilter] = useState('')
  const [threadFilter, setThreadFilter] = useState<ThreadFilter>('all')
  const [olderMessages, setOlderMessages] = useState<CsMessage[]>([])
  const [olderHasMore, setOlderHasMore] = useState<boolean | null>(null)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const [newMessagesCount, setNewMessagesCount] = useState(0)
  const scrollRef = useRef<HTMLDivElement>(null)
  const endRef = useRef<HTMLDivElement>(null)
  const pendingOlderAnchorRef = useRef<{ key: string; height: number; top: number } | null>(null)
  const wasNearBottomRef = useRef(true)
  const previousCountRef = useRef(0)
  const previousLastMessageIdRef = useRef<string | null>(null)
  const loadingOlderRef = useRef(false)

  const threads = useQuery({
    queryKey: ['cs-threads'],
    queryFn: api.csThreads,
    staleTime: 2_000,
    refetchInterval: 8_000,
    refetchIntervalInBackground: false,
    refetchOnWindowFocus: true,
  })

  const latestMessages = useQuery({
    queryKey: ['cs-messages', activeKey],
    queryFn: () => api.csMessagePage(activeKey!),
    enabled: !!activeKey,
    staleTime: 0,
    refetchInterval: 4_000,
    refetchIntervalInBackground: false,
    refetchOnWindowFocus: true,
  })

  const reply = useMutation({
    mutationFn: ({ key, content }: { key: string; content: string }) => api.csReply(key, content),
    onSuccess: (saved, variables) => {
      const queryKey = ['cs-messages', variables.key]
      qc.setQueryData<CsMessagePage>(queryKey, (current) => ({
        items: mergeMessages(current?.items ?? [], [saved]),
        hasMore: current?.hasMore ?? false,
      }))
      setDrafts((current) => current[variables.key] === variables.content
        ? { ...current, [variables.key]: '' }
        : current)
      void qc.invalidateQueries({ queryKey: ['cs-threads'] })
    },
    onError: (error) => message.error(error instanceof ApiError ? error.message : '发送失败，回复内容已保留，可重试'),
  })

  const close = useMutation({
    mutationFn: (key: string) => api.csClose(key),
    onSuccess: (_result, key) => {
      message.success('会话已结束')
      qc.setQueryData<CsThread[]>(['cs-threads'], (current) =>
        current?.map((thread) => thread.key === key ? { ...thread, open: false } : thread),
      )
      void qc.invalidateQueries({ queryKey: ['cs-threads'] })
      void qc.invalidateQueries({ queryKey: ['cs-messages', key] })
    },
    onError: (error) => message.error(error instanceof ApiError ? error.message : '结束会话失败'),
  })

  const allThreads = threads.data ?? EMPTY_THREADS
  const filteredThreads = useMemo(() => {
    const needle = filter.trim().toLocaleLowerCase()
    return allThreads.filter((thread) => {
      if (threadFilter === 'open' && !thread.open) return false
      if (threadFilter === 'closed' && thread.open) return false
      if (!needle) return true
      return `${thread.userId ?? ''} ${thread.guestId ?? ''} ${thread.lastContent ?? ''} ${thread.category ?? ''}`
        .toLocaleLowerCase()
        .includes(needle)
    })
  }, [allThreads, filter, threadFilter])

  const activeThread = allThreads.find((thread) => thread.key === activeKey)
  const draft = activeKey ? drafts[activeKey] ?? '' : ''
  const liveItems = latestMessages.data?.items ?? EMPTY_MESSAGES
  const allMessages = useMemo(() => mergeMessages(olderMessages, liveItems), [olderMessages, liveItems])
  const canLoadOlder = olderHasMore ?? latestMessages.data?.hasMore ?? false
  const openCount = allThreads.filter((thread) => thread.open).length
  const lastMessageId = allMessages.length ? messageId(allMessages[allMessages.length - 1].id) : null

  useEffect(() => {
    activeKeyRef.current = activeKey
  }, [activeKey])

  // Desktop keeps a useful initial reading state; mobile first presents the inbox list.
  useEffect(() => {
    if (!mobile && !activeKey && filteredThreads.length > 0) {
      activeKeyRef.current = filteredThreads[0].key
      setActiveKey(filteredThreads[0].key)
    }
  }, [mobile, activeKey, filteredThreads])

  useLayoutEffect(() => {
    const anchor = pendingOlderAnchorRef.current
    const viewport = scrollRef.current
    if (!anchor || anchor.key !== activeKey || !viewport) return
    viewport.scrollTop = anchor.top + (viewport.scrollHeight - anchor.height)
    pendingOlderAnchorRef.current = null
  }, [activeKey, olderMessages])

  useLayoutEffect(() => {
    if (!activeKey || latestMessages.isLoading || latestMessages.isError) return
    const count = allMessages.length
    const previousCount = previousCountRef.current
    const previousLastId = previousLastMessageIdRef.current
    const latestChanged = lastMessageId != null && lastMessageId !== previousLastId

    if (previousCount === 0 || previousLastId == null) {
      endRef.current?.scrollIntoView({ behavior: 'auto', block: 'end' })
      setNewMessagesCount(0)
      wasNearBottomRef.current = true
    } else if (loadingOlderRef.current) {
      // Prepending old pages changes the item count, not the latest-message cursor.
      wasNearBottomRef.current = isNearTimelineBottom(scrollRef.current)
    } else if (latestChanged && wasNearBottomRef.current) {
      endRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
      setNewMessagesCount(0)
    } else if (latestChanged) {
      setNewMessagesCount((current) => current + Math.max(1, count - previousCount))
    }

    previousCountRef.current = count
    previousLastMessageIdRef.current = lastMessageId
  }, [activeKey, allMessages.length, lastMessageId, latestMessages.isError, latestMessages.isLoading])

  const updateDraft = useCallback((value: string) => {
    const key = activeKeyRef.current
    if (!key) return
    setDrafts((current) => ({ ...current, [key]: value }))
  }, [])

  const selectThread = useCallback((key: string) => {
    activeKeyRef.current = key
    setActiveKey(key)
    setOlderMessages([])
    setOlderHasMore(null)
    pendingOlderAnchorRef.current = null
    setNewMessagesCount(0)
    previousCountRef.current = 0
    previousLastMessageIdRef.current = null
    wasNearBottomRef.current = true
    if (mobile) setMobileConversationOpen(true)
  }, [mobile])

  const returnToList = useCallback(() => setMobileConversationOpen(false), [])

  const loadOlder = async () => {
    if (!activeKey || loadingOlder || loadingOlderRef.current || !canLoadOlder || allMessages.length === 0) return
    const key = activeKey
    const beforeId = messageId(allMessages[0].id)
    const viewport = scrollRef.current
    const anchor = { key, height: viewport?.scrollHeight ?? 0, top: viewport?.scrollTop ?? 0 }
    loadingOlderRef.current = true
    setLoadingOlder(true)
    try {
      const page = await api.csMessagePage(key, beforeId)
      if (activeKeyRef.current !== key) return
      setOlderHasMore(page.hasMore)
      pendingOlderAnchorRef.current = anchor
      setOlderMessages((current) => mergeMessages(page.items, current))
    } catch (error) {
      message.error(error instanceof ApiError ? error.message : '加载更早消息失败')
    } finally {
      loadingOlderRef.current = false
      setLoadingOlder(false)
    }
  }

  const send = () => {
    const text = draft.trim()
    if (!text || !activeKey || !activeThread?.open || reply.isPending) return
    reply.mutate({ key: activeKey, content: text })
  }

  const handleClose = () => {
    if (!activeKey || !activeThread?.open || close.isPending) return
    const key = activeKey
    modal.confirm({
      title: `结束 ${displayName(activeThread)} 的会话？`,
      content: '结束后用户仍可继续发送消息，届时会重新出现在待处理列表。',
      okText: '结束会话',
      cancelText: '继续处理',
      okButtonProps: { danger: true },
      onOk: () => close.mutateAsync(key),
    })
  }

  const threadFilterOptions: Array<{ label: string; value: ThreadFilter }> = [
    { label: `全部 ${allThreads.length}`, value: 'all' },
    { label: `待处理 ${openCount}`, value: 'open' },
    { label: '已结束', value: 'closed' },
  ]

  return (
    <div className={`page page--fill cs-page${mobile && mobileConversationOpen ? ' cs-page--mobile-conversation' : ''}`}>
      <PageHeader title="客服工作台" description="真实收发用户消息 · 会话记录自动同步" />

      <div className={`cs${mobile ? ' cs--mobile' : ''}${mobileConversationOpen ? ' cs--conversation' : ''}`}>
        <aside className="cs__list" aria-label="客服会话列表">
          <div className="cs__list-head">
            <div className="cs__list-title">
              <div>
                <h2>会话</h2>
                <span className="cs__list-subtitle">共 {allThreads.length} 个 · 每 8 秒同步</span>
              </div>
              <Button
                type="text"
                shape="circle"
                className="cs__refresh"
                icon={<ReloadOutlined spin={threads.isFetching} />}
                aria-label="刷新会话列表"
                onClick={() => void threads.refetch()}
              />
            </div>
            <Input.Search
              allowClear
              value={filter}
              placeholder="搜索用户、访客或消息"
              aria-label="搜索会话"
              onChange={(event) => setFilter(event.target.value)}
              onSearch={(value) => setFilter(value.trim())}
            />
            <Segmented<ThreadFilter>
              block
              value={threadFilter}
              options={threadFilterOptions}
              onChange={setThreadFilter}
              aria-label="筛选会话状态"
            />
          </div>

          <div className="cs__scroll">
            {threads.isLoading ? (
              <div className="cs__loading"><Skeleton active avatar paragraph={{ rows: 3 }} /></div>
            ) : threads.isError ? (
              <div className="cs__list-error">
                <Alert
                  type="error"
                  showIcon
                  message="会话列表加载失败"
                  description={threads.error instanceof ApiError ? threads.error.message : '检查网络后重试'}
                  action={<Button size="small" onClick={() => void threads.refetch()}>重试</Button>}
                />
              </div>
            ) : filteredThreads.length === 0 ? (
              <EmptyState
                title={filter || threadFilter !== 'all' ? '没有匹配的会话' : '暂时没有会话'}
                hint={filter || threadFilter !== 'all' ? '更改关键词或状态筛选条件' : '用户发来消息后会显示在这里'}
              />
            ) : (
              filteredThreads.map((thread) => (
                <button
                  key={thread.key}
                  type="button"
                  className={`cs__thread${thread.key === activeKey ? ' cs__thread--active' : ''}`}
                  onClick={() => selectThread(thread.key)}
                  aria-current={thread.key === activeKey ? 'true' : undefined}
                >
                  <Avatar size={44} src={avatarUrl(thread)} icon={<UserOutlined />} className="cs__avatar" />
                  <span className="cs__thread-main">
                    <span className="cs__thread-top">
                      <b>{displayName(thread)}</b>
                      <time className="cs__time" dateTime={thread.lastAt}>{formatDateTime(thread.lastAt)}</time>
                    </span>
                    <span className="cs__thread-meta">
                      <span className="cs__category">{thread.category || '未分类'}</span>
                      {!thread.open ? <Chip tone="neutral">已结束</Chip> : <Chip tone="success">待处理</Chip>}
                    </span>
                    <span className="cs__preview">{thread.lastContent || '用户发送了消息'}</span>
                  </span>
                </button>
              ))
            )}
          </div>
        </aside>

        <section className="cs__panel" aria-label="客服消息时间线">
          {!activeThread ? (
            <div className="cs__panel-empty"><Empty description="选择一个会话查看完整消息并回复" /></div>
          ) : (
            <>
              <header className="cs__panel-head">
                {mobile ? (
                  <Button
                    type="text"
                    shape="circle"
                    className="cs__back"
                    icon={<ArrowLeftOutlined />}
                    aria-label="返回会话列表"
                    onClick={returnToList}
                  />
                ) : null}
                <Avatar size={44} src={avatarUrl(activeThread)} icon={<UserOutlined />} className="cs__avatar cs__panel-avatar" />
                <div className="cs__panel-title">
                  <div className="cs__identity-line">
                    <h2>{displayName(activeThread)}</h2>
                    {!activeThread.open ? <Tag>已结束</Tag> : <Tag color="processing">处理中</Tag>}
                  </div>
                  <div className="cs__thread-details">
                    <span>分类：{activeThread.category || '未分类'}</span>
                    <span className="cs__thread-key" title={activeThread.key}>{activeThread.key}</span>
                  </div>
                </div>
                <Button
                  type="text"
                  shape="circle"
                  className="cs__refresh"
                  icon={<ReloadOutlined spin={latestMessages.isFetching} />}
                  aria-label="刷新消息"
                  onClick={() => void latestMessages.refetch()}
                />
                {activeThread.open ? (
                  <Button danger loading={close.isPending} onClick={handleClose} className="cs__close" title="结束会话" aria-label="结束会话">
                    <CloseOutlined />
                    <span>结束会话</span>
                  </Button>
                ) : null}
              </header>

              <div className="cs__timeline">
                <div
                  className="cs__messages"
                  ref={scrollRef}
                  onScroll={() => {
                    wasNearBottomRef.current = isNearTimelineBottom(scrollRef.current)
                    if (wasNearBottomRef.current) setNewMessagesCount(0)
                  }}
                >
                  {canLoadOlder ? (
                    <Button type="text" className="cs__load-older" loading={loadingOlder} onClick={() => void loadOlder()}>
                      加载更早消息
                    </Button>
                  ) : null}
                  {latestMessages.isLoading ? (
                    <div className="cs__loading"><Skeleton active paragraph={{ rows: 5 }} /></div>
                  ) : latestMessages.isError ? (
                    <div className="cs__message-error">
                      <Alert
                        type="error"
                        showIcon
                        message="消息加载失败"
                        description={latestMessages.error instanceof ApiError ? latestMessages.error.message : '检查网络后重试'}
                        action={<Button size="small" onClick={() => void latestMessages.refetch()}>重试</Button>}
                      />
                    </div>
                  ) : allMessages.length === 0 ? (
                    <EmptyState title="暂无消息" hint="会话消息会显示在这里" />
                  ) : (
                    <div className="cs__message-list">
                      {allMessages.map((item) => {
                        const systemMessage = item.category === 'system'
                        const agent = item.role === 'agent'
                        if (systemMessage) {
                          return (
                            <div className="cs__system-message" key={messageId(item.id)}>
                              <span><CheckCircleOutlined /> {item.content}</span>
                              <time dateTime={item.createdAt}>{formatDateTime(item.createdAt)}</time>
                            </div>
                          )
                        }
                        return (
                          <div key={messageId(item.id)} className={`cs__bubble-row${agent ? ' cs__bubble-row--agent' : ''}`}>
                            {!agent ? (
                              <Avatar size={30} src={avatarUrl(activeThread)} icon={<UserOutlined />} className="cs__bubble-avatar" />
                            ) : null}
                            <div className={`cs__bubble-wrap${agent ? ' cs__bubble-wrap--agent' : ''}`}>
                              <div className="cs__sender">{agent ? '客服坐席' : displayName(activeThread)}</div>
                              <article className={`cs__bubble${agent ? ' cs__bubble--agent' : ' cs__bubble--user'}`}>
                                <MessageBody content={item.content} />
                              </article>
                              <time className="cs__bubble-time" dateTime={item.createdAt}>{formatDateTime(item.createdAt)}</time>
                            </div>
                            {agent ? <Avatar size={30} className="cs__bubble-avatar cs__bubble-avatar--agent">客</Avatar> : null}
                          </div>
                        )
                      })}
                      <div ref={endRef} />
                    </div>
                  )}
                </div>
                {newMessagesCount > 0 ? (
                  <Button
                    type="primary"
                    size="small"
                    className="cs__new-messages"
                    onClick={() => {
                      endRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
                      wasNearBottomRef.current = true
                      setNewMessagesCount(0)
                    }}
                  >
                    {newMessagesCount} 条新消息 · 回到底部
                  </Button>
                ) : null}
              </div>

              <footer className="cs__composer">
                {activeThread.open ? (
                  <>
                    <Input.TextArea
                      value={draft}
                      maxLength={1800}
                      showCount={!mobile}
                      aria-label="输入客服回复"
                      placeholder={mobile ? '输入回复内容…' : '输入回复内容，Ctrl/⌘ + Enter 发送'}
                      autoSize={{ minRows: 1, maxRows: mobile ? 4 : 6 }}
                      onChange={(event) => updateDraft(event.target.value)}
                      onKeyDown={(event) => {
                        if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
                          event.preventDefault()
                          send()
                        }
                      }}
                    />
                    <Button
                      type="primary"
                      icon={<SendOutlined />}
                      loading={reply.isPending}
                      disabled={!draft.trim() || reply.isPending}
                      onClick={send}
                      className="cs__send"
                    >
                      <span>发送</span>
                    </Button>
                  </>
                ) : (
                  <div className="cs__closed-note">
                    <CheckCircleOutlined />
                    <span>会话已结束 · 用户再次发送消息后会重新进入待处理列表</span>
                  </div>
                )}
              </footer>
            </>
          )}
        </section>
      </div>
    </div>
  )
}
