package redis

import "fmt"

// Message 是发布订阅收到的消息。
type Message struct {
	Channel      string   // 消息所属频道
	Pattern      string   // 按模式订阅时匹配到的模式
	Payload      string   // 消息内容
	PayloadSlice []string // 消息内容切片形式
}

// Subscription 是订阅成功后的信息。
type Subscription struct {
	Kind    string // subscribe、unsubscribe、psubscribe 或 punsubscribe
	Channel string // 订阅的频道或模式
	Count   int    // 当前订阅的频道数量
}

// String 返回可读的订阅信息。
//
// 示例：
//
//	fmt.Println(subscription.String()) // subscribe: news
func (s *Subscription) String() string {
	return fmt.Sprintf("%s: %s", s.Kind, s.Channel)
}
