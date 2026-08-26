package store

import (
	"sync"

	"captcha/internal/model"
)

type MemoryStore struct {
	mu sync.RWMutex
	captchas map[string]*model.Captcha
	scenes map[string]*model.Scene
	verifyLogs map[string]*model.VerifyLog
	rateRules map[string]*model.RateRule
	blacklists map[string]*model.Blacklist
	whitelists map[string]*model.Whitelist
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		captchas: make(map[string]*model.Captcha),
		scenes: make(map[string]*model.Scene),
		verifyLogs: make(map[string]*model.VerifyLog),
		rateRules: make(map[string]*model.RateRule),
		blacklists: make(map[string]*model.Blacklist),
		whitelists: make(map[string]*model.Whitelist),
	}
}

var _ Store = (*MemoryStore)(nil)