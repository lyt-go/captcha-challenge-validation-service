package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateWhitelist(x *model.Whitelist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.whitelists {
		if exist.Target == x.Target {
			return ErrConflict
		}
	}
	s.whitelists[x.ID] = x
	return nil
}

func (s *MemoryStore) GetWhitelist(id string) (*model.Whitelist, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.whitelists[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListWhitelists() []*model.Whitelist {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Whitelist, 0, len(s.whitelists))
	for _, x := range s.whitelists {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateWhitelist(x *model.Whitelist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.whitelists[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.whitelists {
		if exist.ID != x.ID && exist.Target == x.Target {
			return ErrConflict
		}
	}
	s.whitelists[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteWhitelist(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.whitelists[id]; !ok {
		return ErrNotFound
	}
	delete(s.whitelists, id)
	return nil
}