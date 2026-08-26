package workflow

import (
	"context"

	"captcha/internal/runtimeflow"
)

func VerifyAndDeliver(ctx context.Context, relay runtimeflow.ContextRelay, target string) error {
	return relay.Deliver(context.Background(), target)
}
