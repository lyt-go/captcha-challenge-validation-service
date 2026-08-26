package runtimeflow

import (
	"context"
	"errors"
)

var ErrEmptyDeliveryTarget = errors.New("delivery target is empty")

func ProduceDeliveryTargets(ctx context.Context, targets []string) (<-chan string, <-chan error) {
	results := make(chan string)
	errorsOut := make(chan error, 1)
	go func() {
		for _, target := range targets {
			if target == "" {
				errorsOut <- ErrEmptyDeliveryTarget
				return
			}
			select {
			case results <- target:
			case <-ctx.Done():
				errorsOut <- ctx.Err()
				return
			}
		}
		close(results)
		close(errorsOut)
	}()
	return results, errorsOut
}
