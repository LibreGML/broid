import { DeleteOutlined, KeyOutlined, StopOutlined, UnlockOutlined, WalletOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App,
  Button,
  Descriptions,
  Drawer,
  Form,
  Input,
  Radio,
  Skeleton,
  Space,
  Tabs,
  Tag,
} from 'antd'
import { useState } from 'react'
import { api } from '../../api/admin'
import { ApiError, type Row } from '../../api/http'
import { DataTable, type DataColumn } from '../../components/DataTable'
import { DateCell, str } from '../../components/cells'
import { Chip, EmptyState } from '../../components/ui'
import { useIsMobile } from '../../hooks/useIsMobile'
import { usePerm } from '../../stores/auth'
import { WalletAdjustSheet } from './WalletAdjustSheet'

function useUserMutation(userId: string) {
  const { message } = App.useApp()
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (fn: () => Promise<unknown>) => fn(),
    onSuccess: () => {
      message.success('操作成功')
      void qc.invalidateQueries({ queryKey: ['user', userId] })
      void qc.invalidateQueries({ queryKey: ['resource', '/users'] })
      void qc.invalidateQueries({ queryKey: ['user-sessions', userId] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '操作失败'),
  })
}

function ProfileTab({ userId, detail }: { userId: string; detail: Row }) {
  const { modal } = App.useApp()
  const qc = useQueryClient()
  const mobile = useIsMobile()
  const run = useUserMutation(userId)
  const [adjustOpen, setAdjustOpen] = useState(false)
  // 封禁/禁言走 write；调账 POST /users/:id/wallet-adjust 要求 finance
  const canWrite = usePerm('write')
  const canFinance = usePerm('finance')
  const banned = str(detail, 'status') !== 'ACTIVE'
  const mutedUntil = str(detail, 'mutedUntil')
  const muted = !!mutedUntil && new Date(mutedUntil).getTime() > Date.now()

  const confirmBan = () => {
    let reason = ''
    modal.confirm({
      title: `封禁用户 ${userId}`,
      content: (
        <div>
          <p className="text-variant" style={{ marginBottom: 12 }}>
            封禁后该账号将无法登录。此操作写入不可删除的审计日志。
          </p>
          <Input.TextArea
            rows={3}
            placeholder="封禁原因（必填）"
            onChange={(e) => {
              reason = e.target.value
            }}
          />
        </div>
      ),
      okText: '确认封禁',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => {
        if (!reason.trim()) return Promise.reject(new Error('请填写封禁原因'))
        return run.mutateAsync(() => api.banUser(userId, reason.trim()))
      },
    })
  }

  const confirmMute = () => {
    let hours = 24
    modal.confirm({
      title: `禁言用户 ${userId}`,
      content: (
        <div style={{ marginTop: 12 }}>
          <Radio.Group
            defaultValue={24}
            onChange={(e) => {
              hours = e.target.value
            }}
            options={[
              { label: '1 小时', value: 1 },
              { label: '24 小时', value: 24 },
              { label: '7 天', value: 168 },
              { label: '30 天', value: 720 },
            ]}
            optionType="button"
            buttonStyle="solid"
            style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}
          />
        </div>
      ),
      okText: '确认禁言',
      cancelText: '取消',
      onOk: () => run.mutateAsync(() => api.muteUser(userId, hours)),
    })
  }

  return (
    <>
      <Descriptions
        className="dt-desc"
        column={mobile ? 1 : 2}
        size="small"
        bordered
        items={[
          { key: 'id', label: '用户 ID', children: <span className="mono">{userId}</span> },
          { key: 'phone', label: '手机号', children: str(detail, 'phone') || '—' },
          { key: 'nick', label: '昵称', children: str(detail, 'nickname') || '—' },
          { key: 'city', label: '城市', children: str(detail, 'city') || '—' },
          {
            key: 'status',
            label: '账号状态',
            children: banned ? <Chip tone="error">已封禁</Chip> : <Chip tone="success">正常</Chip>,
          },
          {
            key: 'mute',
            label: '禁言',
            children: muted ? (
              <Chip tone="warning">至 {mutedUntil.slice(0, 16).replace('T', ' ')}</Chip>
            ) : (
              <span className="text-variant">未禁言</span>
            ),
          },
          {
            key: 'ban-reason',
            label: '封禁原因',
            span: mobile ? 1 : 2,
            children: str(detail, 'banReason') || '—',
          },
          {
            key: 'welfare',
            label: '福利 U 币',
            children: (
              <span className="num">{Number(detail.balanceWelfare ?? 0).toLocaleString('zh-CN')}</span>
            ),
          },
          {
            key: 'paid',
            label: '充值 U 币',
            children: (
              <span className="num">{Number(detail.balancePaid ?? 0).toLocaleString('zh-CN')}</span>
            ),
          },
          {
            key: 'vip',
            label: '会员',
            children: detail.vipTier ? (
              <Tag color="gold">{String(detail.vipTier)}</Tag>
            ) : (
              <span className="text-variant">非会员</span>
            ),
          },
          {
            key: 'vipexp',
            label: '会员到期',
            children: detail.vipExpireAt ? <DateCell value={detail.vipExpireAt} /> : '—',
          },
          {
            key: 'pwd',
            label: '登录密码',
            children: detail.hasPassword ? '已设置' : <span className="text-variant">未设置</span>,
          },
          {
            key: 'sess',
            label: '活跃会话',
            children: <span className="num">{Number(detail.activeSessionCount ?? 0)}</span>,
          },
        ]}
      />

      {canWrite || canFinance ? (
        <div className={mobile ? 'user-drawer-actions' : undefined} style={{ marginTop: 20 }}>
          <Space wrap={!mobile} direction={mobile ? 'vertical' : 'horizontal'} style={{ width: '100%' }}>
            {canWrite ? (
              <>
                {banned ? (
                  <Button
                    block={mobile}
                    size={mobile ? 'large' : 'middle'}
                    icon={<UnlockOutlined />}
                    onClick={() => run.mutate(() => api.unbanUser(userId))}
                    loading={run.isPending}
                  >
                    解除封禁
                  </Button>
                ) : (
                  <Button
                    block={mobile}
                    size={mobile ? 'large' : 'middle'}
                    danger
                    icon={<StopOutlined />}
                    onClick={confirmBan}
                  >
                    封禁账号
                  </Button>
                )}
                {muted ? (
                  <Button
                    block={mobile}
                    size={mobile ? 'large' : 'middle'}
                    onClick={() => run.mutate(() => api.unmuteUser(userId))}
                    loading={run.isPending}
                  >
                    解除禁言
                  </Button>
                ) : (
                  <Button block={mobile} size={mobile ? 'large' : 'middle'} onClick={confirmMute}>
                    禁言
                  </Button>
                )}
              </>
            ) : null}
            {canFinance ? (
              <Button
                block={mobile}
                size={mobile ? 'large' : 'middle'}
                icon={<WalletOutlined />}
                onClick={() => setAdjustOpen(true)}
              >
                调账
              </Button>
            ) : null}
          </Space>
        </div>
      ) : null}
      <WalletAdjustSheet
        open={adjustOpen}
        target={
          adjustOpen
            ? {
                userId,
                nickname: str(detail, 'nickname') || undefined,
                pool: 'welfare',
                current: Number(detail.balanceWelfare ?? 0),
                allowPoolSwitch: true,
                currentWelfare: Number(detail.balanceWelfare ?? 0),
                currentPaid: Number(detail.balancePaid ?? 0),
              }
            : null
        }
        onClose={() => setAdjustOpen(false)}
        onSaved={() => {
          void qc.invalidateQueries({ queryKey: ['user', userId] })
          void qc.invalidateQueries({ queryKey: ['resource', '/users'] })
        }}
      />
    </>
  )
}

function SessionsTab({ userId }: { userId: string }) {
  const { modal } = App.useApp()
  const run = useUserMutation(userId)
  // 吊销会话要求 write；只读角色仅可查看
  const canWrite = usePerm('write')
  const { data, isLoading } = useQuery({
    queryKey: ['user-sessions', userId],
    queryFn: () => api.userSessions(userId),
  })

  const rows = (data ?? []) as Row[]
  const baseColumns: Array<DataColumn<Row>> = [
    {
      key: 'id',
      title: '会话 ID',
      width: 120,
      align: 'center',
      render: (_, r) => <span className="dt__id">{str(r, 'id', 'sessionId')}</span>,
    },
    {
      key: 'device',
      title: '设备',
      ellipsis: true,
      render: (_, r) => str(r, 'device', 'userAgent') || '未知设备',
    },
    {
      key: 'createdAt',
      title: '创建',
      width: 120,
      render: (_, r) => <DateCell value={r.createdAt ?? r.CreatedAt} />,
    },
    {
      key: 'state',
      title: '状态',
      width: 96,
      render: (_, r) =>
        r.revokedAt ?? r.RevokedAt ? <Chip tone="neutral">已吊销</Chip> : <Chip tone="success">活跃</Chip>,
    },
  ]
  const actionColumn: DataColumn<Row> = {
    key: '__actions',
    title: '操作',
    width: 88,
    locked: true,
    render: (_, r) =>
      r.revokedAt ?? r.RevokedAt ? null : (
        <div className="dt__row-actions">
          <Button
            size="small"
            type="text"
            danger
            onClick={() => run.mutate(() => api.revokeSession(userId, str(r, 'id', 'sessionId')))}
          >
            吊销
          </Button>
        </div>
      ),
  }
  const columns = canWrite ? [...baseColumns, actionColumn] : baseColumns

  if (isLoading) return <Skeleton active />
  if (!rows.length) return <EmptyState title="没有活跃会话" />

  return (
    <DataTable
      variant="embedded"
      columns={columns}
      data={rows}
      rowKey={(r) => str(r, 'id', 'sessionId')}
      loading={isLoading}
      storageKey={`user-drawer-sessions-${userId}`}
      scrollX={560}
      pageSize={20}
      title="会话"
      actions={
        canWrite ? (
          <Button
            size="small"
            danger
            onClick={() =>
              modal.confirm({
                title: `吊销用户 ${userId} 的全部会话`,
                content: '该用户所有设备将被强制下线，需要重新登录。',
                okText: '全部吊销',
                okButtonProps: { danger: true },
                cancelText: '取消',
                onOk: () => run.mutateAsync(() => api.revokeAllSessions(userId)),
              })
            }
          >
            全部吊销
          </Button>
        ) : undefined
      }
    />
  )
}

function SecurityTab({ userId, detail }: { userId: string; detail: Row }) {
  const { modal } = App.useApp()
  const run = useUserMutation(userId)
  // 重置/清空密码、解锁域锁均要求 write
  const canWrite = usePerm('write')
  const locks = (detail.domainLocks as Array<{ domain: string; createdAt: string }>) ?? []

  const resetPassword = () => {
    let pwd = ''
    modal.confirm({
      title: `重置用户 ${userId} 的登录密码`,
      content: (
        <div style={{ marginTop: 12 }}>
          <Input.Password
            placeholder="新的临时密码（至少 8 位）"
            onChange={(e) => {
              pwd = e.target.value
            }}
          />
        </div>
      ),
      okText: '确认重置',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => {
        if (pwd.length < 8) return Promise.reject(new Error('密码至少 8 位'))
        return run.mutateAsync(() => api.resetPassword(userId, pwd))
      },
    })
  }

  return (
    <>
      {canWrite ? (
        <Space wrap>
          <Button icon={<KeyOutlined />} onClick={resetPassword}>
            重置密码
          </Button>
          <Button
            danger
            icon={<DeleteOutlined />}
            onClick={() =>
              modal.confirm({
                title: `清空用户 ${userId} 的登录密码`,
                content: '清空后该用户只能通过短信验证码登录。',
                okText: '确认清空',
                okButtonProps: { danger: true },
                cancelText: '取消',
                onOk: () => run.mutateAsync(() => api.clearPassword(userId)),
              })
            }
          >
            清空密码
          </Button>
        </Space>
      ) : null}

      <h4 className="md-title-small" style={{ margin: '24px 0 8px' }}>
        域锁
      </h4>
      {locks.length === 0 ? (
        <p className="text-variant md-body-small">该用户当前没有域锁。</p>
      ) : (
        locks.map((lk) => (
          <div
            key={lk.domain}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 12,
              padding: '10px 0',
              borderBottom: '1px solid var(--md-sys-color-outline-variant)',
            }}
          >
            <span style={{ flex: 1, fontWeight: 500 }}>{lk.domain}</span>
            <DateCell value={lk.createdAt} />
            {canWrite ? (
              <Button size="small" onClick={() => run.mutate(() => api.unlockDomain(userId, lk.domain))}>
                解锁
              </Button>
            ) : null}
          </div>
        ))
      )}
    </>
  )
}

function EditTab({ userId, detail }: { userId: string; detail: Row }) {
  const { message } = App.useApp()
  const qc = useQueryClient()
  const [form] = Form.useForm()
  const mutation = useMutation({
    mutationFn: (values: { nickname?: string; city?: string; phone?: string }) =>
      api.patchUser(userId, values),
    onSuccess: () => {
      message.success('资料已更新')
      void qc.invalidateQueries({ queryKey: ['user', userId] })
      void qc.invalidateQueries({ queryKey: ['resource', '/users'] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '更新失败'),
  })

  return (
    <Form
      form={form}
      layout="vertical"
      size="large"
      initialValues={{
        nickname: str(detail, 'nickname'),
        city: str(detail, 'city'),
        phone: str(detail, 'phone'),
      }}
      onFinish={(v) => mutation.mutate(v)}
      style={{ maxWidth: 520, width: '100%' }}
    >
      <Form.Item name="nickname" label="昵称">
        <Input placeholder="昵称" autoComplete="off" />
      </Form.Item>
      <Form.Item name="city" label="城市">
        <Input placeholder="城市" autoComplete="off" />
      </Form.Item>
      <Form.Item
        name="phone"
        label="手机号"
        extra="改绑需保证全站唯一，提交后该用户下次登录使用新号码。"
      >
        <Input placeholder="手机号" inputMode="numeric" autoComplete="tel" />
      </Form.Item>
      <Button type="primary" htmlType="submit" block loading={mutation.isPending} size="large">
        保存资料
      </Button>
    </Form>
  )
}

export function UserDrawer({ userId, onClose }: { userId: string | null; onClose: () => void }) {
  // 编辑资料 PATCH /users/:id 要求 write，无权限时整个标签页隐藏
  const canWrite = usePerm('write')
  const mobile = useIsMobile()
  const [tab, setTab] = useState('profile')
  const { data, isLoading } = useQuery({
    queryKey: ['user', userId],
    queryFn: () => api.user(userId!),
    enabled: !!userId,
  })

  return (
    <Drawer
      open={!!userId}
      onClose={onClose}
      width={mobile ? '100%' : 720}
      placement="right"
      destroyOnClose
      title={
        <span>
          用户详情 <span className="mono text-variant">#{userId}</span>
        </span>
      }
    >
      {isLoading || !data ? (
        <Skeleton active paragraph={{ rows: 8 }} />
      ) : (
        <Tabs
          activeKey={tab}
          onChange={setTab}
          items={[
            {
              key: 'profile',
              label: '档案与处置',
              children: <ProfileTab userId={userId!} detail={data} />,
            },
            ...(canWrite
              ? [{ key: 'edit', label: '编辑资料', children: <EditTab userId={userId!} detail={data} /> }]
              : []),
            { key: 'sessions', label: '会话与设备', children: <SessionsTab userId={userId!} /> },
            {
              key: 'security',
              label: '密码与域锁',
              children: <SecurityTab userId={userId!} detail={data} />,
            },
          ]}
        />
      )}
    </Drawer>
  )
}
