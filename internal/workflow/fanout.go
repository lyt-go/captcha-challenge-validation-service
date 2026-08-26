package workflow

import (
	"context"

	"captcha/internal/runtimeflow"
)

func CollectDeliveryBatch(ctx context.Context, targets []string) ([]string, error) {
	results, errorsOut := runtimeflow.ProduceDeliveryTargets(ctx, targets)
	collected := make([]string, 0, len(targets))
	for results != nil || errorsOut != nil {
		select {
		case target, ok := <-results:
			if !ok {
				results = nil
				continue
			}
			collected = append(collected, target)
		case err, ok := <-errorsOut:
			if !ok {
				errorsOut = nil
				continue
			}
			if err != nil {
				return nil, err
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return collected, nil
}
