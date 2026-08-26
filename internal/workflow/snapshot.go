package workflow

import "captcha/internal/runtimeflow"

func BeginStatusCount(registry *runtimeflow.StatusRegistry, captured chan<- struct{}, release <-chan struct{}) <-chan map[string]int {
	snapshot := registry.Snapshot()
	owned := make(map[string]string, len(snapshot))
	for id, status := range snapshot {
		owned[id] = status
	}
	result := make(chan map[string]int, 1)
	close(captured)
	go func() {
		<-release
		counts := make(map[string]int)
		for _, status := range owned {
			counts[status]++
		}
		result <- counts
		close(result)
	}()
	return result
}
