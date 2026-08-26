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
	mu sync.Mutex
}

func (b *ChallengeBuilder) Build(key, target string) (record *ChallengeRecord, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			record = nil
			err = fmt.Errorf("build challenge: %v", recovered)
		}
	}()
	candidate := &ChallengeRecord{Key: key}
	if target == "panic" {
		panic("target encoder failed")
	}
	candidate.Target = target
	candidate.Ready = true
	return candidate, nil
}
