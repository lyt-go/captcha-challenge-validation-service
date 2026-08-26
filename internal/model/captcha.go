package model

import (
	"strings"
	"time"
)

const CaptchaKindText = "text"
const CaptchaKindImage = "image"
const CaptchaKindEmail = "email"
const CaptchaKindSms = "sms"

const CaptchaStatusUnused = "unused"
const CaptchaStatusUsed = "used"
const CaptchaStatusExpired = "expired"

// Captcha 验证码。
type Captcha struct {
	ID string `json:"id"`
	SceneID string `json:"scene_id"`
	Code string `json:"code"`
	Target string `json:"target"`
	AttemptCount int `json:"attempt_count"`
	Kind string `json:"kind"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Captcha) Validate() error {
	x.SceneID = strings.TrimSpace(x.SceneID)
	if x.SceneID == "" {
		return NewValidationError("scene_id", "场景ID不能为空")
	}
	x.Code = strings.TrimSpace(x.Code)
	if x.Code == "" {
		return NewValidationError("code", "验证码值不能为空")
	}
	x.Target = strings.TrimSpace(x.Target)
	if x.Target == "" {
		return NewValidationError("target", "目标(手机/邮箱)不能为空")
	}
	if x.Kind == "" {
		x.Kind = CaptchaKindText
	}
	if x.Kind != CaptchaKindText && x.Kind != CaptchaKindImage && x.Kind != CaptchaKindEmail && x.Kind != CaptchaKindSms {
		return NewValidationError("Kind", "类型不合法")
	}
	if x.Status == "" {
		x.Status = CaptchaStatusUnused
	}
	if x.Status != CaptchaStatusUnused && x.Status != CaptchaStatusUsed && x.Status != CaptchaStatusExpired {
		return NewValidationError("status", "状态不合法")
	}
	if x.AttemptCount < 0 {
		return NewValidationError("attempt_count", "尝试次数不能为负数")
	}
	return nil
}

// CaptchaFilter 列表筛选条件。
type CaptchaFilter struct {
	SceneID string
	Kind string
	Status string
}

func (f CaptchaFilter) Match(x *Captcha) bool {
	if f.SceneID != "" && x.SceneID != f.SceneID {
		return false
	}
	if f.Kind != "" && x.Kind != f.Kind {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

var captchaTransitions = map[string]map[string]bool{
	CaptchaStatusUnused: {CaptchaStatusUsed: true, CaptchaStatusExpired: true},
}

func CanCaptchaTransition(from, to string) bool {
	if m, ok := captchaTransitions[from]; ok {
		return m[to]
	}
	return false
}