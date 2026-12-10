import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Button, Input, Skeleton, Switch, TimePicker } from 'antd'
import dayjs, { type Dayjs } from 'dayjs'
import { useEffect, useState } from 'react'
import { api } from '../../api/admin'
import { ApiError } from '../../api/http'
import { PageHeader, Surface } from '../../components/ui'

type Hours = { start?: string; end?: string; tz?: string }

function parseHours(raw: unknown): Hours {
  if (!raw) return {}
  if (typeof raw === 'object') return raw as Hours
  try {
    return JSON.parse(String(raw)) as Hours
  } catch {
    return {}
  }
}

export default function CsConfigPage() {
  const { message } = App.useApp()
  const qc = useQueryClient()
  const { data, isLoading } = useQuery({ queryKey: ['cs-config'], queryFn: api.csConfig })

  const [range, setRange] = useState<[Dayjs, Dayjs] | null>(null)
  const [tz, setTz] = useState('Asia/Shanghai')
  const [aiEnabled, setAiEnabled] = useState(true)

  useEffect(() => {
    if (!data) return
    const hours = parseHours(data.hoursJson ?? data.HoursJSON)
    setRange([
      dayjs(hours.start ?? '09:00', 'HH:mm'),
      dayjs(hours.end ?? '21:00', 'HH:mm'),
    ])
    setTz(hours.tz ?? 'Asia/Shanghai')
    const ai = data.aiEnabled ?? data.AIEnabled
    setAiEnabled(ai === true || ai === 1 || ai === '1')
  }, [data])

  const save = useMutation({
    mutationFn: () =>
      api.putCsConfig({
        hoursJson: {
          start: range?.[0]?.format('HH:mm') ?? '09:00',
          end: range?.[1]?.format('HH:mm') ?? '21:00',
          tz,
        },
        aiEnabled,
      }),
    onSuccess: () => {
      message.success('配置已保存')
      void qc.invalidateQueries({ queryKey: ['cs-config'] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '保存失败'),
  })

  return (
    <div className="page">
      <PageHeader title="客服时段与 AI 配置" description="控制人工在线时段与 AI 助手开关" />

      {isLoading ? (
        <Surface>
          <Skeleton active paragraph={{ rows: 4 }} />
        </Surface>
      ) : (
        <>
          <Surface title="人工在线时段">
            <p className="md-body-medium text-variant" style={{ marginBottom: 16 }}>
              时段外用户仍可留言，消息会在坐席上线后出现在工作台。
            </p>
            <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', alignItems: 'center' }}>
              <TimePicker.RangePicker
                format="HH:mm"
                value={range}
                onChange={(v) => setRange(v as [Dayjs, Dayjs])}
                minuteStep={30}
              />
              <Input
                value={tz}
                onChange={(e) => setTz(e.target.value)}
                prefix={<span className="field-unit field-unit--lead">时区</span>}
                style={{ width: 260 }}
              />
            </div>
          </Surface>

          <Surface title="AI 助手">
            <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
              <Switch checked={aiEnabled} onChange={setAiEnabled} />
              <div>
                <div className="md-title-small">{aiEnabled ? '已启用' : '已关闭'}</div>
                <div className="md-body-small text-variant">
                  启用后，用户在人工接入前由 AI 助手先行应答并自动分类。
                </div>
              </div>
            </div>
          </Surface>

          <div>
            <Button type="primary" loading={save.isPending} onClick={() => save.mutate()}>
              保存配置
            </Button>
          </div>
        </>
      )}
    </div>
  )
}
