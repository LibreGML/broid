package trend

import "github.com/yougeban/ugb-server/internal/sensitive"

// 文件 ugb-server/internal/trend/checkcontent.go — 动态/评论统一内容检查。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/trend/checkcontent.go
// 搜: 内容检查 敏感词 CheckContent 发布 评论 编辑
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
//
// 为什么单独抽：发布原先只查 sensitive，评论完全没查；一旦评论入口漏掉，
// 敏感词可以直接从评论区发出去。发布/评论/编辑都走这一个入口。
func CheckContent(text string) error {
	if sensitive.ContainsDefault(text) {
		return errTrendSensitive
	}
	return nil
}
