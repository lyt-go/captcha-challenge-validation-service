package runtimeflow

import "context"

type DeliveryClient interface {
	Send(context.Context, string) error
}

type ContextRelay struct {
	Client DeliveryClient
}

func (r ContextRelay) Deliver(ctx context.Context, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.Client.Send(context.Background(), target)
}
