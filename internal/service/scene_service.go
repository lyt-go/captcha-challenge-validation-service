package service

import (
	"fmt"
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateScene 校验并创建场景。
func (s *Service) CreateScene(input model.Scene) (*model.Scene, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateScene(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create scene id=%s", input.ID)
	return &input, nil
}

// GetScene 按 ID 查询场景。
func (s *Service) GetScene(id string) (*model.Scene, error) {
	return s.store.GetScene(id)
}

// ListScenes 按筛选条件分页查询场景。
func (s *Service) ListScenes(filter model.SceneFilter, page, size int) ([]*model.Scene, int, error) {
	all := s.store.ListScenes()
	matched := make([]*model.Scene, 0, len(all))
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
		return []*model.Scene{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateScene 更新场景可编辑字段。
func (s *Service) UpdateScene(id string, input model.Scene) (*model.Scene, error) {
	existing, err := s.store.GetScene(id)
	if err != nil {
		return nil, err
	}
	existing.Code = input.Code
	existing.Name = input.Name
	existing.Description = input.Description
	existing.TTLSeconds = input.TTLSeconds
	existing.Length = input.Length
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateScene(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update scene id=%s", id)
	return existing, nil
}

// DeleteScene 删除场景。
func (s *Service) DeleteScene(id string) error {
	if err := s.store.DeleteScene(id); err != nil {
		return err
	}
	s.log.Infof("delete scene id=%s", id)
	return nil
}

// TransitionScene 执行状态流转。
func (s *Service) TransitionScene(id, target string) (*model.Scene, error) {
	x, err := s.store.GetScene(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanSceneTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateScene(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition scene id=%s to=%s", id, target)
	return x, nil
}