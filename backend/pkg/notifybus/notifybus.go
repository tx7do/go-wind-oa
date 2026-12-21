// Package notifybus OA 站内信通知总线的频道命名。
//
// 总线本体已提炼为通用库 github.com/tx7do/go-utils/pubsub（Redis Pub/Sub
// 跨进程事件总线，Event{Key,ID,Type,Payload}），本包仅保留 OA 侧的频道
// 常量与文档：core 落库后按客户端类型向对应频道扇出，admin/app 边缘服务
// 各自订阅并向本服务的 SSE 会话投递（流名 = 访问令牌本体）。
package notifybus

// admin/app 两个边缘服务的订阅频道。
const (
	ChannelAdmin = "oa:notify:admin"
	ChannelApp   = "oa:notify:app"
)
