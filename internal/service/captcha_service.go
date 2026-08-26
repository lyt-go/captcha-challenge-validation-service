package service

import (
	"fmt"
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateCaptcha 校验并创建验证码。
func (s *Service) CreateCaptcha(input model.Captcha) (*model.Captcha, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetScene(input.SceneID); err != nil {
		return nil, model.NewValidationError("scene_id", "场景ID不存在")
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateCaptcha(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create captcha id=%s", input.ID)
	return &input, nil
}

// GetCaptcha 按 ID 查询验证码。
func (s *Service) GetCaptcha(id string) (*model.Captcha, error) {
	return s.store.GetCaptcha(id)
}

// ListCaptchas 按筛选条件分页查询验证码。
func (s *Service) ListCaptchas(filter model.CaptchaFilter, page, size int) ([]*model.Captcha, int, error) {
	all := s.store.ListCaptchas()
	matched := make([]*model.Captcha, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Captcha{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateCaptcha 更新验证码可编辑字段。
func (s *Service) UpdateCaptcha(id string, input model.Captcha) (*model.Captcha, error) {
	existing, err := s.store.GetCaptcha(id)
	if err != nil {
		return nil, err
	}
	existing.SceneID = input.SceneID
	existing.Code = input.Code
	existing.Target = input.Target
	existing.AttemptCount = input.AttemptCount
	existing.Kind = input.Kind
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCaptcha(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update captcha id=%s", id)
	return existing, nil
}

// DeleteCaptcha 删除验证码。
func (s *Service) DeleteCaptcha(id string) error {
	if err := s.store.DeleteCaptcha(id); err != nil {
		return err
	}
	s.log.Infof("delete captcha id=%s", id)
	return nil
}

// TransitionCaptcha 执行状态流转。
func (s *Service) TransitionCaptcha(id, target string) (*model.Captcha, error) {
	x, err := s.store.GetCaptcha(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanCaptchaTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateCaptcha(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition captcha id=%s to=%s", id, target)
	return x, nil
}