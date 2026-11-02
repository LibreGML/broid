import { useQuery } from '@tanstack/react-query'
import { Skeleton } from 'antd'
import { api } from '../../api/admin'
import { Chip, EmptyState, PageHeader, Surface } from '../../components/ui'

type RoleDef = {
  id: string
  label: string
  permissions: string[]
}

function normalizeRoles(data: unknown): RoleDef[] {
  if (!data || typeof data !== 'object') return []

  const root = data as Record<string, unknown>
  const list = Array.isArray(root.roles)
    ? root.roles
    : Array.isArray(data)
      ? data
      : Object.values(root)

  return list.flatMap((item) => {
    if (!item || typeof item !== 'object') return []
    const row = item as Record<string, unknown>
    const id = String(row.id ?? row.Id ?? '')
    if (!id) return []
    const label = String(row.label ?? row.Label ?? id)
    const raw = row.permissions ?? row.Permissions ?? []
    const permissions = Array.isArray(raw)
      ? raw.map((p) => (typeof p === 'string' ? p : String((p as { id?: string })?.id ?? p)))
      : []
    return [{ id, label, permissions }]
  })
}

export default function SystemRolesPage() {
  const { data, isLoading, isError, error } = useQuery({
    queryKey: ['system-roles'],
    queryFn: api.roles,
  })

  const roles = normalizeRoles(data)

  return (
    <div className="page">
      <PageHeader
        title="角色权限"
        description="角色与权限点由服务端定义；按钮可见性与接口鉴权均以此为准"
      />

      {isLoading ? (
        <Surface>
          <Skeleton active paragraph={{ rows: 6 }} />
        </Surface>
      ) : isError ? (
        <Surface>
          <EmptyState title="角色定义加载失败" hint={(error as Error)?.message || '请稍后重试'} />
        </Surface>
      ) : roles.length === 0 ? (
        <Surface>
          <EmptyState title="服务端未返回角色定义" />
        </Surface>
      ) : (
        <div className="grid grid--half md-stagger">
          {roles.map((role) => (
            <Surface key={role.id} title={role.label}>
              <div className="md-body-small text-variant mono" style={{ marginBottom: 12 }}>
                {role.id}
              </div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                {role.permissions.length === 0 ? (
                  <span className="text-variant">无权限点</span>
                ) : (
                  role.permissions.map((p) => (
                    <Chip key={`${role.id}-${p}`} tone="info">
                      {p}
                    </Chip>
                  ))
                )}
              </div>
            </Surface>
          ))}
        </div>
      )}
    </div>
  )
}
