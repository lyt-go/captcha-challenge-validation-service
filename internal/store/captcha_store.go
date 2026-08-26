package store

import (
	"captcha/internal/model"
)

func (s *MemoryStore) CreateCaptcha(x *model.Captcha) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.captchas[x.ID] = x
	return nil
}

func (s *MemoryStore) GetCaptcha(id string) (*model.Captcha, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.captchas[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListCaptchas() []*model.Captcha {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Captcha, 0, len(s.captchas))
	for _, x := range s.captchas {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateCaptcha(x *model.Captcha) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.captchas[x.ID]; !ok {
		return ErrNotFound
	}
	s.captchas[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteCaptcha(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.captchas[id]; !ok {
		return ErrNotFound
	}
	delete(s.captchas, id)
	return nil
}
