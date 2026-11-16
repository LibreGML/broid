// Package user — 用户资料、主页、形象照、社交资料接口。
//
// 【Java对照】UserController + UserService。
// 【路由】/api/users 、/api/ugb/users 、/api/blocks 等
// 【入口】handler.go → service.go → types.go
// 【表】legacy.User；ugb_user_photo / ugb_user_avatar / ugb_user_ext
// 【排查】主页异常查 PublicProfile；更新空字段查 updateInput 二级指针语义。
package user
// LOC: ugb-server/internal/user/doc.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
