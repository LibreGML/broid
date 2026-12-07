import { PlusOutlined } from '@ant-design/icons'
import { Button, Drawer, Form, Input, InputNumber, Modal, Select, Switch } from 'antd'
import { useState, type ReactNode } from 'react'
import { api } from '../api/admin'
import type { ResourceCtx } from '../components/ResourcePage'
import { useIsMobile } from '../hooks/useIsMobile'

/** 「新建」按钮 + 表单弹窗；移动端改为底部 sheet，触控友好 */
function CreateDialog<V extends object>({
  ctx,
  label,
  title,
  width = 520,
  submit,
  children,
}: {
  ctx: ResourceCtx
  label: string
  title: string
  width?: number
  submit: (values: V) => Promise<unknown>
  children: ReactNode
}) {
  const mobile = useIsMobile()
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm<V>()

  const close = () => {
    if (saving) return
    setOpen(false)
  }

  const onOk = async () => {
    const values = await form.validateFields()
    setSaving(true)
    try {
      await ctx.run(() => submit(values), '创建成功')
      form.resetFields()
      setOpen(false)
    } finally {
      setSaving(false)
    }
  }

  const formBody = (
    <Form
      form={form}
      layout="vertical"
      size={mobile ? 'large' : 'middle'}
      requiredMark="optional"
      style={{ marginTop: mobile ? 4 : 16 }}
      onFinish={() => void onOk()}
    >
      {children}
    </Form>
  )

  return (
    <>
      <Button
        type="primary"
        size={mobile ? 'middle' : 'small'}
        icon={<PlusOutlined />}
        onClick={() => setOpen(true)}
        block={mobile}
      >
        {label}
      </Button>
      {mobile ? (
        <Drawer
          open={open}
          title={title}
          placement="bottom"
          height="auto"
          className="mobile-sheet"
          onClose={close}
          destroyOnClose
          maskClosable={!saving}
          styles={{
            body: { maxHeight: 'min(70dvh, 640px)', overflow: 'auto', paddingTop: 4 },
            footer: { borderTop: '1px solid var(--md-sys-color-outline-variant)' },
          }}
          footer={
            <div className="mobile-sheet__actions">
              <Button size="large" onClick={close} disabled={saving}>
                取消
              </Button>
              <Button type="primary" size="large" loading={saving} onClick={() => void onOk()}>
                创建
              </Button>
            </div>
          }
        >
          {formBody}
        </Drawer>
      ) : (
        <Modal
          open={open}
          title={title}
          width={width}
          okText="创建"
          cancelText="取消"
          confirmLoading={saving}
          onOk={onOk}
          onCancel={close}
          destroyOnClose
          maskClosable={!saving}
        >
          {formBody}
        </Modal>
      )}
    </>
  )
}

export function CreateNoticeButton({ ctx }: { ctx: ResourceCtx }) {
  return (
    <CreateDialog
      ctx={ctx}
      label="新建公告"
      title="新建系统公告"
      width={600}
      submit={(v: { title: string; content: string; noticeType: string; published: boolean }) =>
        api.createNotice({
          title: v.title,
          content: v.content ?? '',
          noticeType: v.noticeType,
          status: v.published === false ? 0 : 1,
        })
      }
    >
      <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
        <Input placeholder="公告标题" maxLength={60} showCount autoComplete="off" />
      </Form.Item>
      <Form.Item name="noticeType" label="类型" initialValue="SYSTEM">
        <Select
          options={[
            { label: '系统 SYSTEM', value: 'SYSTEM' },
            { label: '活动 ACTIVITY', value: 'ACTIVITY' },
            { label: '安全 SAFE', value: 'SAFE' },
          ]}
        />
      </Form.Item>
      <Form.Item name="content" label="正文">
        <Input.TextArea rows={5} placeholder="公告正文" maxLength={2000} showCount />
      </Form.Item>
      <Form.Item name="published" label="立即发布" valuePropName="checked" initialValue>
        <Switch />
      </Form.Item>
    </CreateDialog>
  )
}

export function CreateTopicButton({ ctx }: { ctx: ResourceCtx }) {
  return (
    <CreateDialog
      ctx={ctx}
      label="新建话题"
      title="新建话题"
      submit={(v: { name: string; enabled: boolean }) =>
        // 服务端 Status 是 *string：发 0/1 会让整个 body 绑定失败并回「name 必填」。
        api.createTopic({ name: v.name, status: v.enabled === false ? 'INACTIVE' : 'ACTIVE' })
      }
    >
      <Form.Item name="name" label="话题名" rules={[{ required: true, message: '请输入话题名' }]}>
        <Input placeholder="话题名称" maxLength={30} showCount autoComplete="off" />
      </Form.Item>
      <Form.Item name="enabled" label="启用" valuePropName="checked" initialValue>
        <Switch />
      </Form.Item>
    </CreateDialog>
  )
}

export function CreateGiftButton({ ctx }: { ctx: ResourceCtx }) {
  return (
    <CreateDialog
      ctx={ctx}
      label="新建礼物"
      title="新建礼物"
      submit={(v: { name: string; priceDiamond: number; iconUrl?: string; sortOrder?: number }) =>
        api.createGift({
          name: v.name,
          priceDiamond: v.priceDiamond,
          iconUrl: v.iconUrl ?? '',
          sortOrder: v.sortOrder ?? 0,
          status: 1,
        })
      }
    >
      <Form.Item name="name" label="礼物名" rules={[{ required: true, message: '请输入礼物名' }]}>
        <Input placeholder="礼物名称" maxLength={20} autoComplete="off" />
      </Form.Item>
      <Form.Item
        name="priceDiamond"
        label="价格（U 币）"
        rules={[{ required: true, message: '请输入价格' }]}
      >
        <InputNumber min={0} style={{ width: '100%' }} placeholder="如 520" inputMode="numeric" />
      </Form.Item>
      <Form.Item name="iconUrl" label="图标地址">
        <Input placeholder="https://…" inputMode="url" autoComplete="off" />
      </Form.Item>
      <Form.Item name="sortOrder" label="排序" initialValue={0}>
        <InputNumber min={0} style={{ width: '100%' }} inputMode="numeric" />
      </Form.Item>
    </CreateDialog>
  )
}

export function CreateWordButton({ ctx }: { ctx: ResourceCtx }) {
  return (
    <CreateDialog
      ctx={ctx}
      label="新增敏感词"
      title="新增敏感词"
      submit={(v: { word: string; level: number }) =>
        api.createSensitiveWord({ word: v.word, level: v.level ?? 1, status: 1 })
      }
    >
      <Form.Item name="word" label="词条" rules={[{ required: true, message: '请输入词条' }]}>
        <Input placeholder="敏感词" maxLength={32} autoComplete="off" />
      </Form.Item>
      <Form.Item name="level" label="级别" initialValue={1}>
        <Select
          options={[
            { label: '1 · 提示', value: 1 },
            { label: '2 · 替换', value: 2 },
            { label: '3 · 拦截', value: 3 },
          ]}
        />
      </Form.Item>
    </CreateDialog>
  )
}
