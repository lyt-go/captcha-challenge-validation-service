package workflow

import "captcha/internal/runtimeflow"

type AccessEntry struct {
	RequestID string
	Target    string
}

// RecordAccessLater 在 gate 关闭后异步写出一条访问记录。
// 必须在启动 goroutine 之前快照信封的编号与目标：信封来自可复用的对象池，
// 若延迟 goroutine 内部才读取指针字段，信封可能已被下一个请求复用并覆盖，
// 导致前一个请求延迟写出的记录变成第二个请求的身份。
func RecordAccessLater(envelope *runtimeflow.RequestEnvelope, gate <-chan struct{}, out chan<- AccessEntry) {
	entry := AccessEntry{RequestID: envelope.RequestID, Target: envelope.Target}
	go func() {
		<-gate
		out <- entry
	}()
}
