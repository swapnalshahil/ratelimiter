package limiter

import (
	"math"
	"testing"
)

func TestNewTokenBucket(t *testing.T) {
	capacity := 10.0
	refillRate := 2.0

	bucket, err := NewTokenBucket(capacity, refillRate)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if bucket == nil {
		t.Fatal("expected a non nil bucket")
	}
	if bucket.capacity != capacity {
		t.Errorf("expected capacity %v, got %v", capacity, bucket.capacity)
	}
	if bucket.tokens != capacity {
		t.Errorf("expected tokens %v, got %v", capacity, bucket.tokens)
	}
	if bucket.refillRate != refillRate {
		t.Errorf("expected refill rate %v, got %v", refillRate, bucket.refillRate)
	}
	if bucket.lastRefill.IsZero() {
		t.Error("expected a non-zero last refill timestamp")
	}
}

func TestNewTokenBucketInvalidInput(t *testing.T) {
	tests := []struct {
		name       string
		capacity   float64
		refillRate float64
	}{
		{
			name:       "zero capacity",
			capacity:   0,
			refillRate: 2,
		},
		{
			name:       "negative capacity",
			capacity:   -1,
			refillRate: 2,
		},
		{
			name:       "capacity below one",
			capacity:   0.5,
			refillRate: 2,
		},
		{
			name:       "zero refill rate",
			capacity:   10,
			refillRate: 0,
		},
		{
			name:       "negative refill rate",
			capacity:   10,
			refillRate: -1,
		},
		{
			name:       "NaN capacity",
			capacity:   math.NaN(),
			refillRate: 2,
		},
		{
			name:       "positive infinite capacity",
			capacity:   math.Inf(1),
			refillRate: 2,
		},
		{
			name:       "NaN refill rate",
			capacity:   10,
			refillRate: math.NaN(),
		},
		{
			name:       "positive infinite refill rate",
			capacity:   10,
			refillRate: math.Inf(1),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTokenBucket(tt.capacity, tt.refillRate)

			if err == nil {
				t.Error("expected an error, got nil")
			}
			if got != nil {
				t.Errorf("expected nil bucket, got %+v", got)
			}

		})
	}
}
