package workflow

import (
	"sync"

	"captcha/internal/runtimeflow"
)

type ChallengeCache struct {
	mu      sync.RWMutex
	items   map[string]*runtimeflow.ChallengeRecord
	builder *runtimeflow.ChallengeBuilder
}

func NewChallengeCache(builder *runtimeflow.ChallengeBuilder) *ChallengeCache {
	return &ChallengeCache{items: make(map[string]*runtimeflow.ChallengeRecord), builder: builder}
}

func (c *ChallengeCache) LoadOrBuild(key, target string) (*runtimeflow.ChallengeRecord, error) {
	record, err := c.builder.Build(key, target)
	if record != nil {
		c.mu.Lock()
		c.items[key] = record
		c.mu.Unlock()
	}
	if err != nil {
		return record, err
	}
	return record, nil
}

func (c *ChallengeCache) Get(key string) (*runtimeflow.ChallengeRecord, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	record, ok := c.items[key]
	return record, ok
}
