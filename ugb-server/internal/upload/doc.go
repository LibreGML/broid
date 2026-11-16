// Package upload — 媒体上传、审核门禁、视频转码。
//
// 【Java对照】UploadController + 对象存储。
// 【路由】/api/ugb/media
// 【入口】upload.go → audit.go / private.go / stream_video.go
// 【表】ugb_media ；审核 ugb_media_audit
// 【排查】看图 403：GatedImageKind / 审核状态；转码查 needsMobileEncode。
package upload
