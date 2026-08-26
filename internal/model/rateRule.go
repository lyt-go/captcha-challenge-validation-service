package model

import (
	"strings"
	"time"
)

const RateRuleStatusEnabled = "enabled"
const RateRuleStatusDisabled = "disabled"

// RateRule 频控规则。
type RateRule struct {
	ID string `json:"id"`
	SceneID string `json:"scene_id"`
	WindowSeconds int `json:"window_seconds"`
	MaxCount int `json:"max_count"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *RateRule) Validate() error {
	x.SceneID = strings.TrimSpace(x.SceneID)
	if x.SceneID == "" {
		return NewValidationError("scene_id", "场景ID不能为空")
	}
	if x.Status == "" {
		x.Status = RateRuleStatusEnabled
	}
	if x.Status != RateRuleStatusEnabled && x.Status != RateRuleStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	if x.WindowSeconds < 0 {
		return NewValidationError("window_seconds", "窗口(秒)不能为负数")
	}
	if x.MaxCount < 0 {
		return NewValidationError("max_count", "最大次数不能为负数")
	}
	return nil
}

// RateRuleFilter 列表筛选条件。
type RateRuleFilter struct {
	SceneID string
	Status string
}

func (f RateRuleFilter) Match(x *RateRule) bool {
	if f.SceneID != "" && x.SceneID != f.SceneID {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

var rateRuleTransitions = map[string]map[string]bool{
	RateRuleStatusEnabled: {RateRuleStatusDisabled: true},
	RateRuleStatusDisabled: {RateRuleStatusEnabled: true},
}

func CanRateRuleTransition(from, to string) bool {
	if m, ok := rateRuleTransitions[from]; ok {
		return m[to]
	}
	return false
}