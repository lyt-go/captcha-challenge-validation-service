package workflow

import (
	"context"

	"captcha/internal/runtimeflow"
)

func CollectDeliveryBatch(ctx context.Context, targets []string) ([]string, error) {
	results, _ := runtimeflow.ProduceDeliveryTargets(ctx, targets)
	collected := make([]string, 0, len(targets))
	for target := range results {
		collected = append(collected, target)
	}
	return collected, nil
}
