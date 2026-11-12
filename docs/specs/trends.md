# Spec · 广场动态

> **ROLE**: 动态流/发帖/杂志卡改动前必读  
> **READ_WHEN**: 改 `feature/trend`、trend API、我的/主页动态列表  
> **FACT_CHECK**: 2026-10-23

## 0. INDEX

| 锚点 | 内容 |
|---|---|
| §1 | 范围 |
| §2 | 当前行为 |
| §3 | 验证 |
| §4 | 权威源码 |

## 1. 范围

关注/动态/同城；发帖；我的与他人主页动态杂志卡（`UgbTrendCardAdapter`）。圈子（Family）已下线。

## 2. 当前行为（摘自 PROGRESS）

| 项 | 状态 |
|---|---|
| 动态发布/详情/话题 | DONE；MP4≤64MiB；发帖可附 `trend_voice`（与视频互斥；图+语音合计≤9） |
| 发帖城市 | GPS 本地逆地理优先（不写资料、≤4s）；失败回退资料城；RegionSession 按 uid，登出清理；服务端空 city 回退+Sanitize；旧帖 81/82 回填+归一化 |
| 同城 Tab | 标题默认资料城市；箭头选城（prefs 按账号，切换账号重绑）；`GET /api/ugb/trends?city=`（脏筛→空列表，不扩全站）；选城必刷新 |
| 公开发帖删除 | DONE；详情⋮/我的卡删除；服务端硬删+级联 likes/comments/notice/media |
| 头像 | feed JOIN `ugb_user_avatar`+`ugb_media`，与资料/语聊房对齐 |
| 杂志卡 | `item_mine_trend_card`；`NewMineFragment` / `UserProfileActivity` 共用；城市为青系定位芯片（`bg_trend_city_chip`+图钉） |
| 广场卡城市 | `item_trend` 独立 `cityChip`，不再拼进 meta 纯文本 |
| 列表卡动作 | 关注↔已关注（`following`）；自己的动态隐藏 Hi/关注；评论进详情并聚焦；分享直接系统分享文案 |

## 3. 验证

相关 `MineTrend*` 仪器测；真机广场/我的→动态（闭环截图）。

## 4. 权威源码

| 侧 | 指针 |
|---|---|
| Android | `feature/trend/**` · `TrendFeedAdapter` · `TrendMediaSourcePolicy` |
| 杂志卡 | `UgbTrendCardAdapter` / `item_mine_trend_card`（以仓库实际类名为准） |
| Go | `ugb-server/internal/trend/` |

媒体类型与大小校验 / 圈子协议：**读 trend handlers 与客户端上传策略**，不在本 spec 复制数值表。
