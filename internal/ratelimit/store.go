package ratelimit

import (
	"sync"
)

type Store struct {
	mu       sync.Mutex
	limiters map[string]*Limiter
}

func NewStore() *Store {
	return &Store{
		limiters: make(map[string]*Limiter),
	}
}

func (s *Store) GetLimiter(provider string) *Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()

	limiter, exists := s.limiters[provider]
	if !exists {
		limiter = NewLimiter(60, 60)
		s.limiters[provider] = limiter
	}

	return limiter
}
