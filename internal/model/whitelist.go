package model

import (
	"strings"
	"time"
)

const WhitelistStatusActive = "active"
const WhitelistStatusDisabled = "disabled"

// Whitelist 白名单。
type Whitelist struct {
	ID string `json:"id"`
	Target string `json:"target"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Whitelist) Validate() error {
	x.Target = strings.TrimSpace(x.Target)
	if x.Target == "" {
		return NewValidationError("target", "目标不能为空")
	}
	if x.Status == "" {
		x.Status = WhitelistStatusActive
	}
	if x.Status != WhitelistStatusActive && x.Status != WhitelistStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

// WhitelistFilter 列表筛选条件。
type WhitelistFilter struct {
	Status string
	Keyword string
}

func (f WhitelistFilter) Match(x *Whitelist) bool {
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

var whitelistTransitions = map[string]map[string]bool{
	WhitelistStatusActive: {WhitelistStatusDisabled: true},
	WhitelistStatusDisabled: {WhitelistStatusActive: true},
}

func CanWhitelistTransition(from, to string) bool {
	if m, ok := whitelistTransitions[from]; ok {
		return m[to]
	}
	return false
}