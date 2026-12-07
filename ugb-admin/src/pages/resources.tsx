import { Button } from 'antd'
import { api } from '../api/admin'
import type { Row } from '../api/http'
import {
  colDate,
  colMono,
  colNum,
  colStatus,
  colText,
  colThumb,
  fen,
  num,
  str,
} from '../components/cells'
import type { ResourceDef } from '../components/ResourcePage'
import { Chip } from '../components/ui'
import { CreateGiftButton, CreateNoticeButton, CreateTopicButton, CreateWordButton } from './forms'
import { MALL_RESOURCES } from './mall/mallResources'

const idCol = colMono('id', 'ID', 88)
const userCol = colMono('userId', '用户 ID', 104, ['userId', 'ownerUserId', 'user_id'])

/** 资源页注册表：路由、列、动作全部声明式，统一由 ResourcePage 渲染 */
export const RESOURCES: ResourceDef[] = [
{
    path: 'finance/ledgers',
    // 导出走 GET /finance/ledgers/export，后端要求 finance
    actionPerm: 'finance',
    title: 'U 币流水',
    description: '只追加的资产分录；支持按用户检索与 CSV 导出',
    endpoint: '/finance/ledgers',
    userFilter: true,
    limit: 200,
    scrollX: 1080,
    columns: [
      idCol,
      userCol,
      colText('phone', '手机号', { width: 130 }),
      colNum('delta', '变动', { width: 110, signed: true }),
      colNum('deltaWelfare', '福利池', { width: 104, signed: true }),
      colNum('deltaPaid', '充值池', { width: 104, signed: true }),
      colText('bizType', '业务类型', { width: 150 }),
      colText('bizId', '业务单号', { width: 190 }),
      colDate(),
    ],
    toolbar: (ctx) => (
      <Button size="small" onClick={() => void ctx.run(() => api.exportLedgers(), '导出已开始')}>
        导出 CSV
      </Button>
    ),
  },
{
    path: 'finance/orders',
    // 关单 POST /finance/orders/:orderNo/close 要求 finance
    actionPerm: 'finance',
    title: '充值 / VIP 现金单',
    description: '已支付金额不可修改；冲正请走调账',
    endpoint: '/finance/orders',
    userFilter: true,
    scrollX: 1000,
    statusOptions: [
      { label: '待支付 CREATED', value: 'CREATED' },
      { label: '已支付 PAID', value: 'PAID' },
      { label: '已关闭 CLOSED', value: 'CLOSED' },
    ],
    rowKey: (r) => str(r, 'orderNo') || str(r, 'id'),
    columns: [
      colMono('orderNo', '订单号', 210),
      userCol,
      colText('productKind', '类型', { width: 110 }),
      {
        key: 'amountFen',
        title: '金额',
        width: 120,
        align: 'right',
        sorter: (a: Row, b: Row) => num(a, 'amountFen') - num(b, 'amountFen'),
        render: (_: unknown, r: Row) => (
          <span className="dt__money">{fen(num(r, 'amountFen'))}</span>
        ),
      },
      colStatus(),
      colText('channel', '渠道', { width: 110 }),
      colDate(),
    ],
    actions: (r, ctx) =>
      str(r, 'status') === 'CREATED' ? (
        <Button
          size="small"
          type="text"
          danger
          onClick={() =>
            ctx.confirmRun({
              title: `人工关闭订单 ${str(r, 'orderNo')}`,
              content: '关单后用户需重新下单。此操作不可逆并写入审计。',
              okText: '关闭订单',
              danger: true,
              fn: () => api.closeOrder(str(r, 'orderNo')),
            })
          }
        >
          关单
        </Button>
      ) : null,
  },
{
    path: 'vip/members',
    title: '会员资格',
    description: '档位 NONE / BLUE / RED / GOLD / PURPLE；到期为空表示永久',
    endpoint: '/vip/members',
    userFilter: true,
    rowKey: (r) => str(r, 'userId'),
    columns: [
      userCol,
      colText('phone', '手机号', { width: 140 }),
      {
        key: 'tier',
        title: '档位',
        width: 110,
        render: (_: unknown, r: Row) => <Chip tone="accent">{str(r, 'tier') || 'NONE'}</Chip>,
      },
      colDate('expireAt', '到期时间'),
      colText('source', '来源', { width: 110 }),
    ],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `撤销用户 ${str(r, 'userId')} 的会员资格`,
            content: `当前档位 ${str(r, 'tier')}。撤销后权益立即失效，不自动退款。`,
            okText: '撤销会员',
            danger: true,
            fn: () => api.revokeVip(Number(str(r, 'userId'))),
          })
        }
      >
        撤销
      </Button>
    ),
  },
{
    path: 'vip/orders',
    title: 'U 币购会员单',
    description: '以 U 币购买会员的订单记录',
    endpoint: '/vip/orders',
    userFilter: true,
    columns: [
      idCol,
      userCol,
      colText('tier', '档位', { width: 100 }),
      colNum('amount', '扣减 U 币', { width: 120 }),
      colStatus(),
      colDate(),
    ],
  },
{
    path: 'vip/gift-claims',
    title: '开通赠币领取',
    description: '会员开通赠送 U 币的领取记录',
    endpoint: '/vip/gift-claims',
    userFilter: true,
    columns: [
      idCol,
      userCol,
      colText('tier', '档位', { width: 100 }),
      colNum('amount', '赠币', { width: 120 }),
      colDate('claimedAt', '领取时间'),
    ],
  },
{
    path: 'vip/privacy',
    title: '在线隐身',
    description: '会员在线隐身开关；可运营强制关闭',
    endpoint: '/vip/privacy',
    userFilter: true,
    rowKey: (r) => str(r, 'userId'),
    columns: [
      userCol,
      {
        key: 'hideOnline',
        title: '隐身状态',
        width: 130,
        render: (_: unknown, r: Row) =>
          r.hideOnline || r.HideOnline ? (
            <Chip tone="warning">隐身中</Chip>
          ) : (
            <Chip tone="neutral">正常</Chip>
          ),
      },
      colDate('updatedAt', '更新时间'),
    ],
    actions: (r, ctx) =>
      r.hideOnline || r.HideOnline ? (
        <Button
          size="small"
          type="text"
          onClick={() =>
            ctx.confirmRun({
              title: `强制关闭用户 ${str(r, 'userId')} 的在线隐身`,
              okText: '关闭隐身',
              fn: () => api.setVipPrivacy(Number(str(r, 'userId')), false),
            })
          }
        >
          强制关闭
        </Button>
      ) : null,
  },
{
    path: 'content/audits',
    title: '图片审核队列',
    description: 'COS 机审回调 + 人审；PENDING/REVIEW → PASS / BLOCK',
    endpoint: '/content/audits',
    statusOptions: [
      { label: '待审 PENDING', value: 'PENDING' },
      { label: '通过 PASS', value: 'PASS' },
      { label: '复审 REVIEW', value: 'REVIEW' },
      { label: '拦截 BLOCK', value: 'BLOCK' },
    ],
    scrollX: 1280,
    columns: [
      idCol,
      colThumb('url'),
      colText('biz', '业务', { width: 100 }),
      userCol,
      colStatus(),
      colText('label', '标签', { width: 100 }),
      colText('score', '分数', { width: 72 }),
      colText('objectKey', 'COS Key', { width: 220 }),
      colText('suggestion', '机审建议', { width: 140 }),
      colDate(),
    ],
    actions: (r, ctx) => (
      <>
        <Button
          size="small"
          type="text"
          onClick={() => void ctx.run(() => api.decideAudit(str(r, 'id'), 'PASS'), '已通过')}
        >
          通过
        </Button>
        <Button
          size="small"
          type="text"
          danger
          onClick={() =>
            ctx.confirmRun({
              title: `拦截审核记录 ${str(r, 'id')}`,
              content: '拦截后该素材将按业务规则下架。',
              okText: '拦截',
              danger: true,
              fn: () => api.decideAudit(str(r, 'id'), 'BLOCK'),
            })
          }
        >
          拦截
        </Button>
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () =>
                api.enqueueAudit({
                  userId: Number(str(r, 'userId') || 0),
                  biz: str(r, 'biz') || 'trend',
                  url: str(r, 'url'),
                  objectKey: str(r, 'objectKey') || undefined,
                  mediaId: str(r, 'mediaId') ? Number(str(r, 'mediaId')) : undefined,
                }),
              '已重送审',
            )
          }
        >
          重送审
        </Button>
      </>
    ),
  },
{
    path: 'moderation/reports',
    title: '举报工单',
    description: 'OPEN → IN_REVIEW → CLOSED；结案后可在用户页继续处罚',
    endpoint: '/moderation/reports',
    scrollX: 980,
    columns: [
      idCol,
      colMono('reporterId', '举报人', 104),
      colMono('targetUserId', '被举报人', 110),
      colText('reason', '理由', { width: 170 }),
      colText('detail', '详情'),
      colStatus(),
      colDate(),
    ],
    actions: (r, ctx) =>
      str(r, 'status') !== 'CLOSED' ? (
        <Button
          size="small"
          type="text"
          onClick={() =>
            ctx.confirmRun({
              title: `结案举报工单 ${str(r, 'id')}`,
              content: '结案不会自动处罚被举报人，如需处罚请到用户档案执行。',
              okText: '结案',
              fn: () => api.closeReport(str(r, 'id')),
            })
          }
        >
          结案
        </Button>
      ) : null,
  },
{
    path: 'content/trends',
    title: '动态',
    description: 'NORMAL ↔ DELETED 软删，不物理删除',
    endpoint: '/content/trends',
    userFilter: true,
    scrollX: 960,
    columns: [
      idCol,
      userCol,
      colText('content', '正文'),
      colText('city', '城市', { width: 110 }),
      colStatus(),
      colNum('likeCount', '赞', { width: 80 }),
      colDate(),
    ],
    actions: (r, ctx) =>
      str(r, 'status') !== 'DELETED' ? (
        <Button
          size="small"
          type="text"
          danger
          onClick={() =>
            ctx.confirmRun({
              title: `删除动态 ${str(r, 'id')}`,
              content: '软删后用户端不可见，记录保留以备申诉。',
              okText: '删除',
              danger: true,
              fn: () => api.deleteTrend(str(r, 'id')),
            })
          }
        >
          删除
        </Button>
      ) : null,
  },
{
    path: 'content/comments',
    title: '动态评论',
    endpoint: '/content/comments',
    description: '动态下的评论内容治理',
    columns: [
      idCol,
      colMono('trendId', '动态 ID', 104),
      userCol,
      colText('content', '内容'),
      colStatus(),
      colDate(),
    ],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `删除评论 ${str(r, 'id')}`,
            okText: '删除',
            danger: true,
            fn: () => api.deleteComment(str(r, 'id')),
          })
        }
      >
        删除
      </Button>
    ),
  },
{
    path: 'content/topics',
    title: '话题',
    description: '话题目录与启停',
    endpoint: '/content/topics',
    localSearchKeys: ['name'],
    columns: [
      idCol,
      colText('name', '话题名'),
      colStatus(),
      colNum('trendCount', '动态数', { width: 110 }),
      colDate(),
    ],
    toolbar: (ctx) => <CreateTopicButton ctx={ctx} />,
    actions: (r, ctx) => {
      const on = String(r.status ?? r.Status) === '1'
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () => api.patchTopic(str(r, 'id'), { status: on ? 0 : 1 }),
              on ? '已停用' : '已启用',
            )
          }
        >
          {on ? '停用' : '启用'}
        </Button>
      )
    },
  },
{
    path: 'content/media',
    title: '媒体文件',
    description: '上传产物台账；可隔离违规文件',
    endpoint: '/content/media',
    userFilter: true,
    columns: [
      idCol,
      colThumb('path'),
      userCol,
      colText('kind', '类型', { width: 110 }),
      colText('path', '路径'),
      colStatus(),
      colDate(),
    ],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `隔离媒体 ${str(r, 'id')}`,
            content: '隔离后该文件在客户端不可访问。',
            okText: '隔离',
            danger: true,
            fn: () => api.quarantineMedia(str(r, 'id')),
          })
        }
      >
        隔离
      </Button>
    ),
  },
{
    path: 'content/avatars',
    title: '头像',
    description: '用户头像与审核状态；驳回会重置为默认头像',
    endpoint: '/content/avatars',
    userFilter: true,
    columns: [idCol, colThumb('url'), userCol, colStatus('auditStatus', '审核状态'), colDate()],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `驳回用户 ${str(r, 'userId')} 的头像`,
            content: '驳回后将重置为平台默认头像。',
            okText: '驳回',
            danger: true,
            fn: () => api.rejectAvatar(str(r, 'id')),
          })
        }
      >
        驳回
      </Button>
    ),
  },
{
    path: 'content/photos',
    title: '相册',
    description: '用户相册图片治理',
    endpoint: '/content/photos',
    userFilter: true,
    columns: [idCol, colThumb('url'), userCol, colStatus('auditStatus', '审核状态'), colDate()],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `下架相册图片 ${str(r, 'id')}`,
            okText: '下架',
            danger: true,
            fn: () => api.rejectPhoto(str(r, 'id')),
          })
        }
      >
        下架
      </Button>
    ),
  },
{
    path: 'content/backgrounds',
    title: '主页背景',
    description: '用户个人主页背景图',
    endpoint: '/content/backgrounds',
    userFilter: true,
    columns: [idCol, colThumb('url'), userCol, colStatus(), colDate()],
  },
{
    path: 'ops/notices',
    title: '系统公告',
    description: '类型 ACTIVITY / SYSTEM / SAFE；状态 1 已发布、0 下架',
    endpoint: '/ops/notices',
    localSearchKeys: ['title'],
    scrollX: 900,
    columns: [
      idCol,
      colText('noticeType', '类型', { width: 120 }),
      colText('title', '标题', { width: 260 }),
      colText('content', '正文'),
      colStatus(),
      colDate('publishAt', '发布时间'),
    ],
    toolbar: (ctx) => <CreateNoticeButton ctx={ctx} />,
    actions: (r, ctx) => {
      const published = String(r.status ?? r.Status) === '1'
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () => api.patchNotice(str(r, 'id'), { status: published ? 0 : 1 }),
              published ? '已下架' : '已发布',
            )
          }
        >
          {published ? '下架' : '发布'}
        </Button>
      )
    },
  },
{
    path: 'ops/banners',
    title: '首页 Banner',
    description: '首页轮播位；排序值小的靠前',
    endpoint: '/ops/banners',
    columns: [
      idCol,
      colThumb('imageUrl'),
      colText('slot', '位置', { width: 120 }),
      colNum('sort', '排序', { width: 90 }),
      colText('action', '跳转'),
      colStatus(),
    ],
    actions: (r, ctx) => {
      const on = String(r.status ?? r.Status) === '1'
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () => api.patchBanner(str(r, 'id'), { status: on ? 0 : 1 }),
              on ? '已下架' : '已上架',
            )
          }
        >
          {on ? '下架' : '上架'}
        </Button>
      )
    },
  },
{
    path: 'ops/user-notices',
    title: '个人通知扇出',
    description: '用户维度的通知投递记录（只读）',
    endpoint: '/ops/user-notices',
    userFilter: true,
    columns: [
      idCol,
      userCol,
      colText('eventType', '事件类型', { width: 170 }),
      colText('payload', '载荷'),
      colDate('readAt', '已读时间'),
      colDate(),
    ],
  },
{
    path: 'ops/splash',
    title: '版本 / 启屏',
    description: '客户端版本与启屏配置',
    endpoint: '/ops/splash',
    rowKey: (r, i) => str(r, 'key') || `splash-${i}`,
    columns: [
      colText('key', '配置键', { width: 220 }),
      colText('value', '值'),
      colDate('updatedAt', '更新时间'),
    ],
  },
{
    path: 'party/rooms',
    title: '语聊房间',
    description: '强制关闭会立即踢出房内用户；封禁额外写入禁开记录',
    endpoint: '/party/rooms',
    localSearchKeys: ['title'],
    scrollX: 920,
    columns: [
      idCol,
      colText('title', '房间标题', { width: 240 }),
      colStatus(),
      colText('visibility', '可见性', { width: 110 }),
      colMono('ownerUserId', '房主', 104),
      {
        key: 'banned',
        title: '封禁',
        width: 96,
        render: (_: unknown, r: Row) =>
          r.banned || r.Banned ? (
            <Chip tone="error">已封禁</Chip>
          ) : (
            <span className="text-variant">—</span>
          ),
      },
    ],
    actions: (r, ctx) => (
      <>
        {str(r, 'status') === 'OPEN' ? (
          <Button
            size="small"
            type="text"
            onClick={() =>
              ctx.confirmRun({
                title: `强制关闭房间 ${str(r, 'id')}`,
                content: `「${str(r, 'title')}」内的用户会被立即请出。`,
                okText: '强制关闭',
                danger: true,
                fn: () => api.closeRoom(str(r, 'id')),
              })
            }
          >
            强关
          </Button>
        ) : null}
        <Button
          size="small"
          type="text"
          danger
          onClick={() =>
            ctx.confirmRun({
              title: `封禁房间 ${str(r, 'id')}`,
              content: `「${str(r, 'title')}」将被关闭并禁止再次开启。`,
              okText: '封禁',
              danger: true,
              fn: () => api.banRoom(str(r, 'id'), '运营封禁'),
            })
          }
        >
          封禁
        </Button>
      </>
    ),
  },
{
    path: 'party/categories',
    title: '房间分类',
    description: '分类显隐与排序',
    endpoint: '/party/categories',
    columns: [
      idCol,
      colText('name', '分类名'),
      colNum('sort', '排序', { width: 90 }),
      colStatus('visible', '显示'),
    ],
    actions: (r, ctx) => {
      const visible = String(r.visible ?? r.Visible) === '1' || r.visible === true
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () => api.patchPartyCategory(str(r, 'id'), { visible: !visible }),
              visible ? '已隐藏' : '已显示',
            )
          }
        >
          {visible ? '隐藏' : '显示'}
        </Button>
      )
    },
  },
{
    path: 'party/members',
    title: '房间成员',
    description: '全站房间成员记录',
    endpoint: '/party/members',
    rowKey: (r, i) => `${str(r, 'roomId')}-${str(r, 'userId')}-${i}`,
    columns: [
      colMono('roomId', '房间 ID', 110),
      userCol,
      colText('role', '角色', { width: 120 }),
      colStatus(),
      colDate(),
    ],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `将用户 ${str(r, 'userId')} 移出房间 ${str(r, 'roomId')}`,
            okText: '踢出',
            danger: true,
            fn: () => api.kickRoomMember(str(r, 'roomId'), str(r, 'userId')),
          })
        }
      >
        踢出
      </Button>
    ),
  },
{
    path: 'party/seats',
    title: '麦位',
    description: '全站麦位状态；可强制下麦',
    endpoint: '/party/seats',
    rowKey: (r, i) => `${str(r, 'roomId')}-${str(r, 'seatNo')}-${i}`,
    columns: [
      colMono('roomId', '房间 ID', 110),
      colNum('seatNo', '麦位', { width: 90 }),
      userCol,
      colStatus('muted', '静音'),
      colStatus('locked', '锁定'),
    ],
    actions: (r, ctx) =>
      str(r, 'userId') ? (
        <Button
          size="small"
          type="text"
          danger
          onClick={() =>
            ctx.confirmRun({
              title: `强制房间 ${str(r, 'roomId')} 的 ${str(r, 'seatNo')} 号麦下麦`,
              okText: '强制下麦',
              danger: true,
              fn: () => api.forceOffSeat(str(r, 'roomId'), Number(str(r, 'seatNo'))),
            })
          }
        >
          下麦
        </Button>
      ) : null,
  },
{
    path: 'party/audits',
    title: '房审计事件',
    description: '房间内的管理动作留痕（只读）',
    endpoint: '/party/audits',
    columns: [
      idCol,
      colMono('roomId', '房间 ID', 110),
      colText('event', '事件', { width: 180 }),
      colMono('actor', '操作人', 110),
      colDate(),
    ],
  },
{
    path: 'virtual/gifts',
    title: '礼物目录',
    endpoint: '/gift/catalog',
    description: '礼物上下架与定价',
    localSearchKeys: ['name'],
    columns: [
      idCol,
      colThumb('iconUrl'),
      colText('name', '礼物名'),
      colNum('priceDiamond', '价格 U 币', { width: 130 }),
      colNum('sortOrder', '排序', { width: 90 }),
      colStatus(),
    ],
    toolbar: (ctx) => <CreateGiftButton ctx={ctx} />,
    actions: (r, ctx) => {
      const on = String(r.status ?? r.Status) === '1'
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () => api.patchGift(str(r, 'id'), { status: on ? 0 : 1 }),
              on ? '已下架' : '已上架',
            )
          }
        >
          {on ? '下架' : '上架'}
        </Button>
      )
    },
  },
{
    path: 'virtual/gift-records',
    title: '送礼记录',
    endpoint: '/gift/records',
    description: '只追加的送礼流水（只读）',
    scrollX: 980,
    columns: [
      idCol,
      colMono('recordNo', '流水号', 200),
      colMono('senderId', '送礼人', 104),
      colMono('receiverId', '收礼人', 104),
      colMono('roomId', '房间', 100),
      colNum('totalPrice', '总价', { width: 110 }),
      colDate(),
    ],
  },
{
    path: 'virtual/items',
    title: '道具目录',
    endpoint: '/items',
    description: '道具目录与启停',
    localSearchKeys: ['name'],
    columns: [
      idCol,
      colText('name', '道具名'),
      colText('type', '类型', { width: 130 }),
      colNum('price', '价格', { width: 110 }),
      colStatus(),
    ],
    actions: (r, ctx) => {
      const on = String(r.status ?? r.Status) === '1'
      return (
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              // patchItem 的 Status 是 *string：发 0/1 会 400「参数错误」。
              () => api.patchItem(str(r, 'id'), { status: on ? 'INACTIVE' : 'ACTIVE' }),
              on ? '已停用' : '已启用',
            )
          }
        >
          {on ? '停用' : '启用'}
        </Button>
      )
    },
  },
{
    path: 'virtual/backpacks',
    title: '用户背包',
    endpoint: '/user-items',
    description: '按用户 ID 查询持有道具',
    userFilter: true,
    rowKey: (r, i) => `${str(r, 'userId')}-${str(r, 'itemId')}-${i}`,
    columns: [
      userCol,
      colMono('itemId', '道具 ID', 104),
      colNum('qty', '数量', { width: 100 }),
      colStatus('wear', '穿戴'),
      colDate('updatedAt', '更新时间'),
    ],
  },
{
    path: 'social/fate',
    title: '随缘匹配',
    endpoint: '/social/fate',
    description: '每日匹配配额与日志',
    userFilter: true,
    rowKey: (_r, i) => `fate-${i}`,
    columns: [
      userCol,
      colText('dayKey', '日期', { width: 130 }),
      colNum('quota', '配额', { width: 100 }),
      colNum('used', '已用', { width: 100 }),
      colDate(),
    ],
  },
{
    path: 'im/conversations',
    title: 'IM 会话',
    endpoint: '/im/conversations',
    description: '私聊会话索引（只读）',
    columns: [idCol, colText('members', '成员'), colStatus(), colDate('lastMessageAt', '最后消息')],
  },
{
    path: 'im/messages',
    title: 'IM 消息',
    endpoint: '/im/messages',
    description: '最近消息记录（只读）',
    scrollX: 900,
    columns: [
      idCol,
      colMono('conversationId', '会话 ID', 180),
      colMono('senderId', '发送者', 110),
      colText('content', '内容'),
      colStatus('auditStatus', '审核'),
      colDate(),
    ],
  },
{
    path: 'im/stickers',
    title: '表情贴纸',
    endpoint: '/im/stickers',
    description: '聊天贴纸目录',
    columns: [idCol, colThumb('url'), colText('name', '名称'), colStatus()],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `删除贴纸 ${str(r, 'id')}`,
            okText: '删除',
            danger: true,
            fn: () => api.deleteSticker(str(r, 'id')),
          })
        }
      >
        删除
      </Button>
    ),
  },
{
    path: 'im/tim-health',
    title: 'TIM 运维',
    endpoint: '/im/tim-ops',
    description: '腾讯 IM 探针状态（只读）',
    rowKey: (_r, i) => `tim-${i}`,
    columns: [
      colText('sdkAppId', 'SDKAppID', { width: 180 }),
      colStatus('ok', '连通'),
      colText('message', '说明'),
    ],
  },
{
    path: 'games/sessions',
    title: '对局列表',
    endpoint: '/games/sessions',
    description: '六类小游戏对局；可强制结束卡住的局',
    scrollX: 900,
    rowKey: (r, i) => `${str(r, 'kind')}-${str(r, 'id')}-${i}`,
    columns: [
      colText('kind', '玩法', { width: 140 }),
      idCol,
      colMono('playerA', '玩家 A', 110),
      colMono('playerB', '玩家 B', 110),
      colStatus(),
      colNum('revision', '版本', { width: 90 }),
      colDate(),
    ],
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `强制结束对局 ${str(r, 'kind')} / ${str(r, 'id')}`,
            content: '对局将立即判定结束，双方会收到结算。',
            okText: '强制结束',
            danger: true,
            fn: () => api.forceEndGame(str(r, 'kind'), str(r, 'id')),
          })
        }
      >
        强制结束
      </Button>
    ),
  },
{
    path: 'system/staff',
    title: '员工账号',
    endpoint: '/system/admins',
    description: '管理端员工账号与角色',
    localSearchKeys: ['username', 'displayName'],
    columns: [
      idCol,
      colText('username', '登录名', { width: 160 }),
      colText('displayName', '显示名', { width: 160 }),
      {
        key: 'roles',
        title: '角色',
        render: (_: unknown, r: Row) => {
          const roles = (r.roles ?? r.Roles) as string[] | undefined
          if (!Array.isArray(roles) || !roles.length) return <span className="text-variant">—</span>
          return (
            <span style={{ display: 'inline-flex', gap: 6, flexWrap: 'wrap' }}>
              {roles.map((role) => (
                <Chip key={role} tone="info">
                  {role}
                </Chip>
              ))}
            </span>
          )
        },
      },
      colStatus(),
    ],
    actions: (r, ctx) => {
      const active = str(r, 'status') === 'ACTIVE'
      return (
        <Button
          size="small"
          type="text"
          danger={active}
          onClick={() =>
            ctx.confirmRun({
              title: `${active ? '停用' : '启用'}员工账号 ${str(r, 'username')}`,
              content: active ? '停用后该账号无法登录管理端。' : undefined,
              okText: active ? '停用' : '启用',
              danger: active,
              fn: () => api.patchAdmin(str(r, 'id'), { status: active ? 'DISABLED' : 'ACTIVE' }),
            })
          }
        >
          {active ? '停用' : '启用'}
        </Button>
      )
    },
  },
{
    path: 'system/audits',
    title: '审计日志',
    endpoint: '/system/audits',
    description: '只追加、不可删除；保留不少于 365 天',
    localSearchKeys: ['action', 'actorName', 'target'],
    scrollX: 960,
    limit: 300,
    columns: [
      idCol,
      colText('actorName', '操作人', { width: 140 }),
      colText('action', '动作', { width: 190 }),
      colText('target', '对象', { width: 170 }),
      colText('detail', '详情'),
      colMono('ip', 'IP', 130),
      colDate(),
    ],
  },
{
    path: 'system/sensitive-words',
    title: '敏感词',
    endpoint: '/system/sensitive-words',
    description: '命中后按级别处理；删除立即生效',
    localSearchKeys: ['word'],
    columns: [
      idCol,
      colText('word', '词条', { width: 240 }),
      colNum('level', '级别', { width: 100 }),
      colStatus(),
      colDate(),
    ],
    toolbar: (ctx) => <CreateWordButton ctx={ctx} />,
    actions: (r, ctx) => (
      <Button
        size="small"
        type="text"
        danger
        onClick={() =>
          ctx.confirmRun({
            title: `删除敏感词「${str(r, 'word')}」`,
            okText: '删除',
            danger: true,
            fn: () => api.deleteSensitiveWord(str(r, 'id')),
          })
        }
      >
        删除
      </Button>
    ),
  },
{
    path: 'system/dict',
    title: '系统参数字典',
    endpoint: '/system/dict',
    description: '运行期可调参数；修改即时生效',
    localSearchKeys: ['dictKey'],
    rowKey: (r) => str(r, 'dictKey'),
    columns: [
      colText('dictKey', '键', { width: 260 }),
      colText('dictValue', '值'),
      colText('remark', '备注', { width: 200 }),
      colDate('updatedAt', '更新时间'),
    ],
  },
{
    path: 'system/risk',
    title: '客户端风险上报',
    endpoint: '/system/risk',
    description: '客户端 RASP 上报（只读）',
    userFilter: true,
    columns: [idCol, userCol, colText('flags', '风险标记'), colMono('deviceId', '设备', 180), colDate()],
  },
  ...MALL_RESOURCES,
]
