package workflow

import "captcha/internal/runtimeflow"

type AccessEntry struct {
	RequestID string
	Target    string
}

func RecordAccessLater(envelope *runtimeflow.RequestEnvelope, gate <-chan struct{}, out chan<- AccessEntry) {
	go func() {
		<-gate
		out <- AccessEntry{RequestID: envelope.RequestID, Target: envelope.Target}
	}()
}
