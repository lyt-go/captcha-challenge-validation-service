package workflow

import (
	"testing"

	"captcha/internal/runtimeflow"
)

func TestAsyncPayloadOwnershipAcrossRequests(t *testing.T) {
	decoder := &runtimeflow.PayloadDecoder{}
	first := decoder.Decode([]byte("first@example.com"))
	gate := make(chan struct{})
	out := make(chan string, 1)
	recorder := NewAsyncPayloadRecorder(gate, out)
	recorder.Submit(first)
	_ = decoder.Decode([]byte("other@example.com"))
	if string(first.Target) != "first@example.com" {
		t.Fatalf("second decode rewrote the first request target: %q", first.Target)
	}
	close(gate)
	if recorded := <-out; recorded != "first@example.com" {
		t.Fatalf("delayed record used another request target: %q", recorded)
	}
}
