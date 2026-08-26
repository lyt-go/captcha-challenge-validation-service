package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateRateRule(x *model.RateRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rateRules[x.ID] = x
	return nil
}

func (s *MemoryStore) GetRateRule(id string) (*model.RateRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.rateRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListRateRules() []*model.RateRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RateRule, 0, len(s.rateRules))
	for _, x := range s.rateRules {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateRateRule(x *model.RateRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rateRules[x.ID]; !ok {
		return ErrNotFound
	}
	s.rateRules[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteRateRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rateRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.rateRules, id)
	return nil
}