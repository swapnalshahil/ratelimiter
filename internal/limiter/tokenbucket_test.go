package limiter

import (
	"math"
	"sync"
	"testing"
	"time"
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

func TestTokenBucketInitialBurst(t *testing.T) {
	bucket, err := NewTokenBucket(2, 2)
	if err != nil {
		t.Fatalf("failed to initialize bucket: %v", err)
	}
	prevRefill := bucket.lastRefill

	if !bucket.allowAt(prevRefill) {
		t.Error("expected first request to be allowed")
	}
	if !bucket.allowAt(prevRefill) {
		t.Error("expected second request to be allowed")
	}
	if bucket.allowAt(prevRefill) {
		t.Error("expected third request to be rejected")
	}
	t.Logf("remaining tokens, %f", bucket.tokens)
	if bucket.tokens != 0 {
		t.Errorf("expected 0 remaining tokens, got %v", bucket.tokens)
	}
}

func TestTokenBucketFractionalRefill(t *testing.T) {
	bucket, err := NewTokenBucket(1, 2)
	if err != nil {
		t.Fatalf("error while initialising bucket, %s", err)
	}
	start := bucket.lastRefill

	if !bucket.allowAt(start) {
		t.Error("allowed")
	}
	if bucket.allowAt(start.Add(250 * time.Millisecond)) {
		t.Error("to be allowed")
	}
	if bucket.tokens != 0.5 {
		t.Errorf("expected 0.5 tokens, got %v", bucket.tokens)
	}
	if !bucket.allowAt(start.Add(500 * time.Millisecond)) {
		t.Error("to be allowed")
	}
	if bucket.tokens != 0 {
		t.Errorf("expected 0 remaining tokens, got %v", bucket.tokens)
	}
}
func TestTokenBucketCapacityLimit(t *testing.T) {
	bucket, err := NewTokenBucket(3, 2)
	if err != nil {
		t.Fatalf("error while initialising bucket, %s", err)
	}
	start := bucket.lastRefill
	if !bucket.allowAt(start) {
		t.Error("first request is allowed")
	}
	if !bucket.allowAt(start) {
		t.Error("second request is allowed")
	}
	if !bucket.allowAt(start) {
		t.Error("third request is allowed")
	}
	t.Logf("tokens before 100sec, %f", bucket.tokens)
	if bucket.tokens != 0 {
		t.Errorf("expected 0 remaining tokens, got %v", bucket.tokens)
	}

	if !bucket.allowAt(start.Add(100 * time.Second)) {
		t.Error("request after 100s is allowed")
	}
	t.Logf("tokens after 100sec, %f", bucket.tokens)
	if bucket.tokens != 2 {
		t.Errorf("expected 2 remaining tokens, got %v", bucket.tokens)
	}
}
func TestTokenBucketBackwardTime(t *testing.T) {
	bucket, err := NewTokenBucket(2, 1)
	if err != nil {
		t.Fatalf("error while initialising bucket, %s", err)
	}
	start := bucket.lastRefill
	if !bucket.allowAt(start) {
		t.Error("first request is allowed")
	}

	if !bucket.allowAt(start.Add(-5 * time.Second)) {
		t.Error("second request is allowed")
	}
	if !bucket.lastRefill.Equal(start) {
		t.Error("last refill timestamp should not move backward")
	}
	if bucket.allowAt(start) {
		t.Error("third request is not allowed")
	}
	if bucket.tokens != 0 {
		t.Errorf("expected 0 remaining tokens, got %v", bucket.tokens)
	}
}

func TestTokenBucketAllow(t *testing.T) {
	bucket, err := NewTokenBucket(2, 1)
	if err != nil {
		t.Fatalf("error while initialising bucket, %s", err)
	}

	if !bucket.Allow() {
		t.Error("first request is allowed")
	}
	if bucket.tokens != 1 {
		t.Errorf("expected 1 remaining token, got %v", bucket.tokens)
	}

}

func TestTokenBucketConcurrentAccess(t *testing.T) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var allowed int
	bucket, err := NewTokenBucket(100, 1)
	if err != nil {
		t.Fatalf("error while initialising bucket, %s", err)
	}
	start := bucket.lastRefill
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if bucket.allowAt(start) {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 100 {
		t.Errorf("expected 100 allowed requests, got %d", allowed)
	}
	if bucket.tokens != 0 {
		t.Errorf("expected 0 remaining tokens, got %v", bucket.tokens)
	}

}
