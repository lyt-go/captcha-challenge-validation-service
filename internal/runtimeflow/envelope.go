package runtimeflow

import "sync"

type RequestEnvelope struct {
	RequestID string
	Target    string
}

type EnvelopePool struct {
	mu     sync.Mutex
	cached *RequestEnvelope
}

func (p *EnvelopePool) Acquire() *RequestEnvelope {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cached == nil {
		return &RequestEnvelope{}
	}
	envelope := p.cached
	p.cached = nil
	return envelope
}

// Release 把信封归还到池中以便复用。
// 归还时必须清空字段，否则下一次 Acquire 会复用到上一个请求残留的编号与目标，
// 造成连续请求之间的身份串号。
func (p *EnvelopePool) Release(envelope *RequestEnvelope) {
	envelope.RequestID = ""
	envelope.Target = ""
	p.mu.Lock()
	p.cached = envelope
	p.mu.Unlock()
}
