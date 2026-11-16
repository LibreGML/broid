// Package minigame：双人小游戏公共能力（邀请、行锁、revision、错误码）。
// 对 Java：小游戏基类/模板方法所在包。
package minigame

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
