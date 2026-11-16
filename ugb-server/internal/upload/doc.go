// Package upload — 媒体上传、审核门禁、视频转码。
//
// 【Java对照】UploadController + 对象存储。
// 【路由】/api/ugb/media
// 【入口】upload.go → audit.go / private.go / stream_video.go
// 【表】ugb_media ；审核 ugb_media_audit
// 【排查】看图 403：GatedImageKind / 审核状态；转码查 needsMobileEncode。
package upload
// LOC: ugb-server/internal/upload/doc.go
// 搜: 上传 媒体 审核 看图 403 转码 Media GatedImageKind 转码超时 ffprobe HDR needsMobileEncode 草稿预览 已焚毁
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
