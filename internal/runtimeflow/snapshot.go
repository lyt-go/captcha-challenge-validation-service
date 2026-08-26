package runtimeflow

import "sync"

type StatusRegistry struct {
	mu    sync.RWMutex
	items map[string]string
}

func NewStatusRegistry() *StatusRegistry {
	return &StatusRegistry{items: make(map[string]string)}
}

func (r *StatusRegistry) Set(id, status string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[id] = status
}

func (r *StatusRegistry) Snapshot() map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.items
}
