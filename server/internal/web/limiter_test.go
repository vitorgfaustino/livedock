package web

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	limiter := newRateLimiter(2, time.Minute)
	if !limiter.Allow("a") {
		t.Fatal("initial attempt blocked")
	}
	limiter.Fail("a")
	limiter.Fail("a")
	if limiter.Allow("a") {
		t.Fatal("limit not enforced")
	}
	limiter.Success("a")
	if !limiter.Allow("a") {
		t.Fatal("success did not reset limit")
	}
}
