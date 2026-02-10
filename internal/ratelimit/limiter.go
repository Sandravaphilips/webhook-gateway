package ratelimit

import (
	"sync"
	"time"
)

type Limiter struct {
	mu         sync.Mutex
	tokens     float64
	capacity   float64
	refillRate float64
	lastRefill time.Time
}

func NewLimiter(capacity, refillPerMinute int) *Limiter {
	return &Limiter{
		tokens:     float64(capacity),
		capacity:   float64(capacity),
		refillRate: float64(refillPerMinute) / 60.0,
		lastRefill: time.Now(),
	}
}

func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.lastRefill).Seconds()
	l.lastRefill = now

	l.tokens += elapsed * l.refillRate
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}

	if l.tokens > 0 {
		l.tokens--
		return true
	}

	return false
}
