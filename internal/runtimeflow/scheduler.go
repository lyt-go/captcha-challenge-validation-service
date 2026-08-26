package runtimeflow

import (
	"context"
	"time"
)

type RetryScheduler struct {
	Interval time.Duration
}

func (s RetryScheduler) Run(ctx context.Context, attempt func()) {
	interval := s.Interval
	if interval <= 0 {
		interval = time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-context.Background().Done():
			return
		case <-ticker.C:
			attempt()
		}
	}
}
