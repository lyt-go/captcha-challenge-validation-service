package service

import (
	"fmt"
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateRateRule 校验并创建频控规则。
func (s *Service) CreateRateRule(input model.RateRule) (*model.RateRule, error) {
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
	if err := s.store.CreateRateRule(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create rateRule id=%s", input.ID)
	return &input, nil
}

// GetRateRule 按 ID 查询频控规则。
func (s *Service) GetRateRule(id string) (*model.RateRule, error) {
	return s.store.GetRateRule(id)
}

// ListRateRules 按筛选条件分页查询频控规则。
func (s *Service) ListRateRules(filter model.RateRuleFilter, page, size int) ([]*model.RateRule, int, error) {
	all := s.store.ListRateRules()
	matched := make([]*model.RateRule, 0, len(all))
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
		return []*model.RateRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateRateRule 更新频控规则可编辑字段。
func (s *Service) UpdateRateRule(id string, input model.RateRule) (*model.RateRule, error) {
	existing, err := s.store.GetRateRule(id)
	if err != nil {
		return nil, err
	}
	existing.SceneID = input.SceneID
	existing.WindowSeconds = input.WindowSeconds
	existing.MaxCount = input.MaxCount
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRateRule(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update rateRule id=%s", id)
	return existing, nil
}

// DeleteRateRule 删除频控规则。
func (s *Service) DeleteRateRule(id string) error {
	if err := s.store.DeleteRateRule(id); err != nil {
		return err
	}
	s.log.Infof("delete rateRule id=%s", id)
	return nil
}

// TransitionRateRule 执行状态流转。
func (s *Service) TransitionRateRule(id, target string) (*model.RateRule, error) {
	x, err := s.store.GetRateRule(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanRateRuleTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateRateRule(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition rateRule id=%s to=%s", id, target)
	return x, nil
}