package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateBlacklist(x *model.Blacklist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.blacklists {
		if exist.Target == x.Target {
			return ErrConflict
		}
	}
	s.blacklists[x.ID] = x
	return nil
}

func (s *MemoryStore) GetBlacklist(id string) (*model.Blacklist, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.blacklists[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListBlacklists() []*model.Blacklist {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Blacklist, 0, len(s.blacklists))
	for _, x := range s.blacklists {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateBlacklist(x *model.Blacklist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.blacklists[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.blacklists {
		if exist.ID != x.ID && exist.Target == x.Target {
			return ErrConflict
		}
	}
	s.blacklists[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteBlacklist(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.blacklists[id]; !ok {
		return ErrNotFound
	}
	delete(s.blacklists, id)
	return nil
}