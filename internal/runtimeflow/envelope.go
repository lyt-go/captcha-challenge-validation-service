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

func (p *EnvelopePool) Release(envelope *RequestEnvelope) {
	envelope.RequestID = ""
	envelope.Target = ""
	p.mu.Lock()
	p.cached = envelope
	p.mu.Unlock()
}
