package model

import (
	"strings"
	"time"
)

const BlacklistStatusActive = "active"
const BlacklistStatusExpired = "expired"

// Blacklist 黑名单。
type Blacklist struct {
	ID string `json:"id"`
	Target string `json:"target"`
	Reason string `json:"reason"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Blacklist) Validate() error {
	x.Target = strings.TrimSpace(x.Target)
	if x.Target == "" {
		return NewValidationError("target", "目标不能为空")
	}
	if x.Status == "" {
		x.Status = BlacklistStatusActive
	}
	if x.Status != BlacklistStatusActive && x.Status != BlacklistStatusExpired {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

// BlacklistFilter 列表筛选条件。
type BlacklistFilter struct {
	Status string
	Keyword string
}

func (f BlacklistFilter) Match(x *Blacklist) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if !strings.Contains(strings.ToLower(x.Target), k) {
			return false
		}
	}
	return true
}

var blacklistTransitions = map[string]map[string]bool{
	BlacklistStatusActive: {BlacklistStatusExpired: true},
}

func CanBlacklistTransition(from, to string) bool {
	if m, ok := blacklistTransitions[from]; ok {
		return m[to]
	}
	return false
}