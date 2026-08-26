package service

import (
	"sort"
	"time"
	"captcha/internal/model"
	"captcha/pkg/idgen"
)

// CreateVerifyLog 校验并创建校验记录。
func (s *Service) CreateVerifyLog(input model.VerifyLog) (*model.VerifyLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateVerifyLog(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create verifyLog id=%s", input.ID)
	return &input, nil
}

// GetVerifyLog 按 ID 查询校验记录。
func (s *Service) GetVerifyLog(id string) (*model.VerifyLog, error) {
	return s.store.GetVerifyLog(id)
}

// ListVerifyLogs 按筛选条件分页查询校验记录。
func (s *Service) ListVerifyLogs(filter model.VerifyLogFilter, page, size int) ([]*model.VerifyLog, int, error) {
	all := s.store.ListVerifyLogs()
	matched := make([]*model.VerifyLog, 0, len(all))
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
		return []*model.VerifyLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateVerifyLog 更新校验记录可编辑字段。
func (s *Service) UpdateVerifyLog(id string, input model.VerifyLog) (*model.VerifyLog, error) {
	existing, err := s.store.GetVerifyLog(id)
	if err != nil {
		return nil, err
	}
	existing.CaptchaID = input.CaptchaID
	existing.SceneID = input.SceneID
	existing.Target = input.Target
	existing.ErrorMsg = input.ErrorMsg
	existing.VerifyStatus = input.VerifyStatus
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateVerifyLog(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update verifyLog id=%s", id)
	return existing, nil
}

// DeleteVerifyLog 删除校验记录。
func (s *Service) DeleteVerifyLog(id string) error {
	if err := s.store.DeleteVerifyLog(id); err != nil {
		return err
	}
	s.log.Infof("delete verifyLog id=%s", id)
	return nil
}
