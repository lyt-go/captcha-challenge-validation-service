package workflow

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"captcha/internal/runtimeflow"
)

func TestCancellationStopsRetryScheduler(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int64
	done := StartRetryDelivery(ctx, runtimeflow.RetryScheduler{Interval: time.Millisecond}, func() {
		calls.Add(1)
	})
	deadline := time.Now().Add(100 * time.Millisecond)
	for calls.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("retry scheduler did not stop after request cancellation")
	}
	stoppedAt := calls.Load()
	time.Sleep(15 * time.Millisecond)
	if calls.Load() != stoppedAt {
		t.Fatalf("background delivery calls kept growing after cancellation: before=%d after=%d", stoppedAt, calls.Load())
	}
}
