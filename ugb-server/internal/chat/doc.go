// Package chat — 会话列表、历史、发消息等聊天 HTTP。
//
// 【Java对照】ChatController；消息台账多在 Nest/IM。
// 【路由】/api/conversations
// 【入口】handler.go → 同包业务文件
// 【表】legacy Conversation / MessageRecord（只读映射）
// 【排查】消息丢失先对 conversationId；审核态看 MessageRecord。
package chat
