package runtimeflow

import (
	"fmt"
	"sync"
)

type ChallengeRecord struct {
	Key    string
	Target string
	Ready  bool
}

type ChallengeBuilder struct {
	mu      sync.Mutex
	current *ChallengeRecord
}

func (b *ChallengeBuilder) Build(key, target string) (record *ChallengeRecord, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			record = b.current
			err = fmt.Errorf("build challenge: %v", recovered)
		}
	}()
	b.current = &ChallengeRecord{Key: key}
	if target == "panic" {
		panic("target encoder failed")
	}
	b.current.Target = target
	b.current.Ready = true
	return b.current, nil
}
