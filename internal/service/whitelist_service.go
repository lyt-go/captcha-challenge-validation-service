package service

import (
	"fmt"
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateWhitelist 校验并创建白名单。
func (s *Service) CreateWhitelist(input model.Whitelist) (*model.Whitelist, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateWhitelist(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create whitelist id=%s", input.ID)
	return &input, nil
}

// GetWhitelist 按 ID 查询白名单。
func (s *Service) GetWhitelist(id string) (*model.Whitelist, error) {
	return s.store.GetWhitelist(id)
}

// ListWhitelists 按筛选条件分页查询白名单。
func (s *Service) ListWhitelists(filter model.WhitelistFilter, page, size int) ([]*model.Whitelist, int, error) {
	all := s.store.ListWhitelists()
	matched := make([]*model.Whitelist, 0, len(all))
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
		return []*model.Whitelist{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateWhitelist 更新白名单可编辑字段。
func (s *Service) UpdateWhitelist(id string, input model.Whitelist) (*model.Whitelist, error) {
	existing, err := s.store.GetWhitelist(id)
	if err != nil {
		return nil, err
	}
	existing.Target = input.Target
	existing.Remark = input.Remark
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateWhitelist(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update whitelist id=%s", id)
	return existing, nil
}

// DeleteWhitelist 删除白名单。
func (s *Service) DeleteWhitelist(id string) error {
	if err := s.store.DeleteWhitelist(id); err != nil {
		return err
	}
	s.log.Infof("delete whitelist id=%s", id)
	return nil
}

// TransitionWhitelist 执行状态流转。
func (s *Service) TransitionWhitelist(id, target string) (*model.Whitelist, error) {
	x, err := s.store.GetWhitelist(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanWhitelistTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateWhitelist(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition whitelist id=%s to=%s", id, target)
	return x, nil
}