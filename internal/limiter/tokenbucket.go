package limiter

import (
	"errors"
	"math"
	"time"
)

// TokenBucket implements a token bucket rate limiter that allows bursts
// up to a configured capacity and replenishes tokens at a fixed rate.
type TokenBucket struct {
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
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
