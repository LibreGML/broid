// Package gift — 礼物目录与赠送。
//
// 【Java对照】GiftService。
// 【路由】/api/ugb （礼物相关子路径）
// 【入口】handler.go
// 【表】ugb gift / gift_record / wallet
// 【排查】扣费失败：钱包余额；会员折扣走 membership。
package gift
// LOC: ugb-server/internal/gift/doc.go
// 搜: 礼物 赠送 gift tim custom send failed chat persist 房间成员 GIFT_ROOM_MEMBER_REQUIRED
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
