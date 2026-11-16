// Package minigame — 双人小游戏公共能力。
//
// 【Java对照】小游戏基类/模板（锁、revision、邀请、错误）。
// 【路由】（被 gomoku/mines/drawguess/… 引用）
// 【入口】lock.go / peer.go / invite.go / errors.go
// 【表】各游戏 ugb_*_game 表
// 【排查】并发冲突：WithGameLock + revision；错误类型 minigame.Error。
package minigame

// 文件 ugb-server/internal/minigame/errors.go — 本域错误类型/哨兵错误。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// Error 小游戏域错误：自带 HTTP 状态、业务 code、文案。
// 对 Java：像自定义 BusinessException，但用返回值而不是 throw。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// Failure 构造小游戏域错误。
func Failure(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}
