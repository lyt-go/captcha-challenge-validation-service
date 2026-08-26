package model

import (
	"strings"
	"time"
)

const VerifyLogVerifyStatusSuccess = "success"
const VerifyLogVerifyStatusFailure = "failure"

// VerifyLog 校验记录。
type VerifyLog struct {
	ID string `json:"id"`
	CaptchaID string `json:"captcha_id"`
	SceneID string `json:"scene_id"`
	Target string `json:"target"`
	ErrorMsg string `json:"error_msg"`
	VerifyStatus string `json:"verify_status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *VerifyLog) Validate() error {
	x.CaptchaID = strings.TrimSpace(x.CaptchaID)
	if x.CaptchaID == "" {
		return NewValidationError("captcha_id", "验证码ID不能为空")
	}
	x.SceneID = strings.TrimSpace(x.SceneID)
	if x.SceneID == "" {
		return NewValidationError("scene_id", "场景ID不能为空")
	}
	x.Target = strings.TrimSpace(x.Target)
	if x.Target == "" {
		return NewValidationError("target", "目标不能为空")
	}
	if x.VerifyStatus == "" {
		x.VerifyStatus = VerifyLogVerifyStatusSuccess
	}
	if x.VerifyStatus != VerifyLogVerifyStatusSuccess && x.VerifyStatus != VerifyLogVerifyStatusFailure {
		return NewValidationError("VerifyStatus", "校验状态不合法")
	}
	return nil
}

// VerifyLogFilter 列表筛选条件。
type VerifyLogFilter struct {
	CaptchaID string
	SceneID string
	VerifyStatus string
}

func (f VerifyLogFilter) Match(x *VerifyLog) bool {
	if f.CaptchaID != "" && x.CaptchaID != f.CaptchaID {
		return false
	}
	if f.SceneID != "" && x.SceneID != f.SceneID {
		return false
	}
	if f.VerifyStatus != "" && x.VerifyStatus != f.VerifyStatus {
		return false
	}
	return true
}
