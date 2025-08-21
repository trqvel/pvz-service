package middleware

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RateLimiter struct {
	requestsPerSecond int
	mu                sync.Mutex
	requests          map[string][]time.Time
}

func NewRateLimiter(rps int) *RateLimiter {
	return &RateLimiter{
		requestsPerSecond: rps,
		requests:          make(map[string][]time.Time),
	}
}

func (rl *RateLimiter) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if rl.isRateLimited(info.FullMethod) {
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded")
		}
		return handler(ctx, req)
	}
}

func (rl *RateLimiter) isRateLimited(method string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.cleanupOldRequests(method, now)
	rl.requests[method] = append(rl.requests[method], now)
	return len(rl.requests[method]) > rl.requestsPerSecond
}

func (rl *RateLimiter) cleanupOldRequests(method string, now time.Time) {
	oneSecondAgo := now.Add(-time.Second)
	reqs := rl.requests[method]
	i := 0

	for i < len(reqs) && reqs[i].Before(oneSecondAgo) {
		i++
	}

	if i > 0 {
		rl.requests[method] = reqs[i:]
	}
}
