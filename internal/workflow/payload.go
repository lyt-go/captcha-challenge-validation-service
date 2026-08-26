package workflow

import "captcha/internal/runtimeflow"

type AsyncPayloadRecorder struct {
	gate <-chan struct{}
	out  chan<- string
}

func NewAsyncPayloadRecorder(gate <-chan struct{}, out chan<- string) *AsyncPayloadRecorder {
	return &AsyncPayloadRecorder{gate: gate, out: out}
}

func (r *AsyncPayloadRecorder) Submit(payload runtimeflow.ChallengePayload) {
	target := append([]byte(nil), payload.Target...)
	go func() {
		<-r.gate
		r.out <- string(target)
	}()
}
