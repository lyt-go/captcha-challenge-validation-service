package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateScene(x *model.Scene) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.scenes {
		if exist.Code == x.Code {
			return ErrConflict
		}
	}
	s.scenes[x.ID] = x
	return nil
}

func (s *MemoryStore) GetScene(id string) (*model.Scene, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.scenes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListScenes() []*model.Scene {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Scene, 0, len(s.scenes))
	for _, x := range s.scenes {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateScene(x *model.Scene) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scenes[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.scenes {
		if exist.ID != x.ID && exist.Code == x.Code {
			return ErrConflict
		}
	}
	s.scenes[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteScene(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scenes[id]; !ok {
		return ErrNotFound
	}
	delete(s.scenes, id)
	return nil
}