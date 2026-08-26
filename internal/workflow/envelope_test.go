package workflow

import (
	"testing"

	"captcha/internal/runtimeflow"
)

func TestPooledRequestIdentityStaysIsolated(t *testing.T) {
	pool := &runtimeflow.EnvelopePool{}
	first := pool.Acquire()
	first.RequestID = "request-a"
	first.Target = "first@example.com"
	gate := make(chan struct{})
	out := make(chan AccessEntry, 1)
	RecordAccessLater(first, gate, out)
	pool.Release(first)

	second := pool.Acquire()
	if second.RequestID != "" || second.Target != "" {
		t.Fatalf("reused request envelope kept the previous identity: %#v", second)
	}
	second.RequestID = "request-b"
	second.Target = "other@example.com"
	close(gate)
	entry := <-out
	if entry.RequestID != "request-a" || entry.Target != "first@example.com" {
		t.Fatalf("earlier access log changed to the next request identity: %#v", entry)
	}
}
