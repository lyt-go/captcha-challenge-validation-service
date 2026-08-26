package workflow

import "captcha/internal/runtimeflow"

type AsyncPayloadRecorder struct {
	gate <-chan struct{}
	out  chan<- string
}

func NewAsyncPayloadRecorder(gate <-chan struct{}, out chan<- string) *AsyncPayloadRecorder {
	return &AsyncPayloadRecorder{gate: gate, out: out}
}

// Submit schedules payload.Target to be recorded once the gate opens. The
// target is snapshotted to a string at submission time, so the delayed record
// is unaffected by any later reuse of the decoder's scratch buffer by another
// request. Each request's data therefore stays its own.
func (r *AsyncPayloadRecorder) Submit(payload runtimeflow.ChallengePayload) {
	target := string(payload.Target)
	go func() {
		<-r.gate
		r.out <- target
	}()
}
