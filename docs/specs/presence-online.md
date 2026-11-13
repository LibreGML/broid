# 真实在线状态（presence）

> **状态**: 生效 · 2026-11-12

## 行为

- **在线** = App 进程处于前台且近期成功上报心跳（Redis TTL），不是「最近聊过天」。
- 客户端前台每 ~45s `POST /api/ugb/presence/heartbeat`；退后台 `POST /api/ugb/presence/leave`。
- 服务端 Redis key TTL **90s**；可选节流写 `User.lastActiveAt`（排序用）。
- 资料 / 交友列表 `online` 读 Redis presence，再经 VIP「在线隐身」过滤。
- 私聊顶栏绿点/「在线」读 `userProfile.online` + 轮询 `GET /api/ugb/presence?ids=`；离线显示「离线」。

## 非目标

- 不伪造在线；不把消息时间当在线。
- 隐身会员对他人恒为离线（既有 `ugb_vip_privacy.hide_online`）。
