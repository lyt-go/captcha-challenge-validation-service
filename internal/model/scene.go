package model

import (
	"strings"
	"time"
)

const SceneStatusActive = "active"
const SceneStatusDisabled = "disabled"

// Scene 场景。
type Scene struct {
	ID string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Description string `json:"description"`
	TTLSeconds int `json:"ttl_seconds"`
	Length int `json:"length"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Scene) Validate() error {
	x.Code = strings.TrimSpace(x.Code)
	if x.Code == "" {
		return NewValidationError("code", "编码不能为空")
	}
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	if x.Status == "" {
		x.Status = SceneStatusActive
	}
	if x.Status != SceneStatusActive && x.Status != SceneStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	if x.TTLSeconds < 0 {
		return NewValidationError("ttl_seconds", "有效期(秒)不能为负数")
	}
	if x.Length < 0 {
		return NewValidationError("length", "码长度不能为负数")
	}
	return nil
}

// SceneFilter 列表筛选条件。
type SceneFilter struct {
	Status string
	Keyword string
}

func (f SceneFilter) Match(x *Scene) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if !strings.Contains(strings.ToLower(x.Name), k) && !strings.Contains(strings.ToLower(x.Code), k) {
			return false
		}
	}
	return true
}

var sceneTransitions = map[string]map[string]bool{
	SceneStatusActive: {SceneStatusDisabled: true},
	SceneStatusDisabled: {SceneStatusActive: true},
}

func CanSceneTransition(from, to string) bool {
	if m, ok := sceneTransitions[from]; ok {
		return m[to]
	}
	return false
}