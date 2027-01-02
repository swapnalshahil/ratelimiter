package limiter

import (
	"errors"
	"math"
	"sync"
	"time"
)

// TokenBucket implements a token bucket rate limiter that allows bursts
// up to a configured capacity and replenishes tokens at a fixed rate.
type TokenBucket struct {
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
	mu         sync.Mutex
}

// NewTokenBucket creates a full token bucket with the specified capacity
// and refill rate in tokens per second.
//
// It returns an error if capacity is less than 1, refillRate is not positive,
// or either parameter is NaN or infinite.
func NewTokenBucket(capacity, refillRate float64) (*TokenBucket, error) {
	if math.IsNaN(capacity) || math.IsInf(capacity, 0) || capacity < 1 {
		return nil, errors.New("capacity must be finite and at least 1")
	}
	if math.IsNaN(refillRate) || math.IsInf(refillRate, 0) || refillRate <= 0 {
		return nil, errors.New("refill rate must be finite and positive")
	}
	newBucket := &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}

	return newBucket, nil
}

// Allow reports whether a request is permitted and consumes
// one token if available.
//
// Allow is safe for concurrent use.
func (b *TokenBucket) Allow() bool {
	return b.allowAt(time.Now())
}

// allowAt evaluates a request at the supplied time, enabling
// deterministic testing of token refill behavior.
func (b *TokenBucket) allowAt(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if now.After(b.lastRefill) {
		elapsed := now.Sub(b.lastRefill).Seconds()
		tokensGenerated := elapsed * b.refillRate
		b.tokens = min(tokensGenerated+b.tokens, b.capacity)
		b.lastRefill = now
	}

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
