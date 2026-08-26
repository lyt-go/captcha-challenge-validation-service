package workflow

import (
	"context"

	"captcha/internal/runtimeflow"
)

func StartRetryDelivery(ctx context.Context, scheduler runtimeflow.RetryScheduler, attempt func()) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		scheduler.Run(context.Background(), attempt)
	}()
	return done
}
