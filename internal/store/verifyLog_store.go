package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateVerifyLog(x *model.VerifyLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifyLogs[x.ID] = x
	return nil
}

func (s *MemoryStore) GetVerifyLog(id string) (*model.VerifyLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.verifyLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListVerifyLogs() []*model.VerifyLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.VerifyLog, 0, len(s.verifyLogs))
	for _, x := range s.verifyLogs {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateVerifyLog(x *model.VerifyLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.verifyLogs[x.ID]; !ok {
		return ErrNotFound
	}
	s.verifyLogs[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteVerifyLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.verifyLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.verifyLogs, id)
	return nil
}