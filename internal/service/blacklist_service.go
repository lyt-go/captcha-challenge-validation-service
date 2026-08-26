package service

import (
	"fmt"
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateBlacklist 校验并创建黑名单。
func (s *Service) CreateBlacklist(input model.Blacklist) (*model.Blacklist, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateBlacklist(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create blacklist id=%s", input.ID)
	return &input, nil
}

// GetBlacklist 按 ID 查询黑名单。
func (s *Service) GetBlacklist(id string) (*model.Blacklist, error) {
	return s.store.GetBlacklist(id)
}

// ListBlacklists 按筛选条件分页查询黑名单。
func (s *Service) ListBlacklists(filter model.BlacklistFilter, page, size int) ([]*model.Blacklist, int, error) {
	all := s.store.ListBlacklists()
	matched := make([]*model.Blacklist, 0, len(all))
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
		return []*model.Blacklist{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateBlacklist 更新黑名单可编辑字段。
func (s *Service) UpdateBlacklist(id string, input model.Blacklist) (*model.Blacklist, error) {
	existing, err := s.store.GetBlacklist(id)
	if err != nil {
		return nil, err
	}
	existing.Target = input.Target
	existing.Reason = input.Reason
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBlacklist(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update blacklist id=%s", id)
	return existing, nil
}

// DeleteBlacklist 删除黑名单。
func (s *Service) DeleteBlacklist(id string) error {
	if err := s.store.DeleteBlacklist(id); err != nil {
		return err
	}
	s.log.Infof("delete blacklist id=%s", id)
	return nil
}

// TransitionBlacklist 执行状态流转。
func (s *Service) TransitionBlacklist(id, target string) (*model.Blacklist, error) {
	x, err := s.store.GetBlacklist(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanBlacklistTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateBlacklist(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition blacklist id=%s to=%s", id, target)
	return x, nil
}