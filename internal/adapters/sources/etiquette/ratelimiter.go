package etiquette

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"vacant/internal/app"
)

var _ app.RateLimiter = (*HostLimiter)(nil)

type Sleep func(ctx context.Context, d time.Duration) error

type HostLimiter struct {
	clock    app.Clock
	interval time.Duration
	sleep    Sleep

	mu   sync.Mutex
	next map[string]time.Time
}

func NewHostLimiter(clock app.Clock, interval time.Duration, sleep Sleep) *HostLimiter {
	return &HostLimiter{
		clock:    clock,
		interval: interval,
		sleep:    sleep,
		next:     map[string]time.Time{},
	}
}

func (l *HostLimiter) Wait(ctx context.Context, host string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("wait for %s: %w", host, err)
	}
	delay := l.reserve(strings.ToLower(host))
	if delay <= 0 {
		return nil
	}
	if err := l.sleep(ctx, delay); err != nil {
		return fmt.Errorf("wait for %s: %w", host, err)
	}
	return nil
}

func (l *HostLimiter) reserve(host string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.clock.Now()
	slot := l.next[host]
	if slot.Before(now) {
		slot = now
	}
	l.next[host] = slot.Add(l.interval)
	return slot.Sub(now)
}

func SleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("sleep: %w", ctx.Err())
	case <-timer.C:
		return nil
	}
}
