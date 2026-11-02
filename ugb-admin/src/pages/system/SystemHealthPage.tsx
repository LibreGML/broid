import { ReloadOutlined } from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import { Button, Skeleton } from 'antd'
import { api } from '../../api/admin'
import { Chip, PageHeader, Surface } from '../../components/ui'

function Dep({ name, ok, note }: { name: string; ok: boolean; note?: string }) {
  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 16,
        padding: '14px 0',
        borderBottom: '1px solid var(--md-sys-color-outline-variant)',
      }}
    >
      <div style={{ flex: 1, minWidth: 0 }}>
        <div className="md-title-small">{name}</div>
        {note ? <div className="md-body-small text-variant">{note}</div> : null}
      </div>
      <Chip tone={ok ? 'success' : 'error'}>{ok ? '正常' : '异常'}</Chip>
    </div>
  )
}

export default function SystemHealthPage() {
  const { data, isLoading, refetch, isFetching } = useQuery({
    queryKey: ['health'],
    queryFn: api.systemHealth,
  })

  return (
    <div className="page">
      <PageHeader
        title="第三方健康"
        description="管理端探针结果，反映服务端当前连通性与关键环境变量注入情况"
        actions={
          <Button icon={<ReloadOutlined />} loading={isFetching} onClick={() => void refetch()}>
            重新探测
          </Button>
        }
      />

      <Surface title="依赖状态">
        {isLoading ? (
          <Skeleton active paragraph={{ rows: 5 }} />
        ) : (
          <>
            <Dep name="MySQL" ok={!!data?.mysql} note="主库连接 Ping" />
            <Dep
              name="Redis"
              ok={!!data?.redis?.ok}
              note={data?.redis?.skipped ? '未配置 Redis，探测已跳过' : '缓存连接 Ping'}
            />
            <Dep
              name="微信支付"
              ok={!!data?.envPresent?.wechatPayEnabled}
              note="UGB_WECHAT_PAY_ENABLED 开关"
            />
            <Dep
              name="腾讯云内容安全"
              ok={!!data?.envPresent?.tencentSecretId}
              note="TENCENT_SECRET_ID 是否注入（不展示值）"
            />
            <Dep
              name="审核回调验签"
              ok={!!data?.envPresent?.imageAuditCallbackSecret}
              note="IMAGE_AUDIT_CALLBACK_SECRET 是否注入（不展示值）"
            />
          </>
        )}
      </Surface>
    </div>
  )
}
