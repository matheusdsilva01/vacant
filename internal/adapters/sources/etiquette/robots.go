package etiquette

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"vacant/internal/app"
)

const (
	robotsCacheTime    = 24 * time.Hour
	robotsRetryTime    = time.Hour
	robotsMaxBytes     = 512 << 10
	robotsMaxRedirects = 5
)

var (
	ErrBlockedByRobots   = errors.New("blocked by robots.txt")
	ErrRobotsUnreachable = errors.New("robots.txt unreachable")
)

type BlockedError struct {
	URL  string
	Rule string
}

func (e *BlockedError) Error() string {
	return fmt.Sprintf("%s: %s: %s", ErrBlockedByRobots, e.URL, e.Rule)
}

func (e *BlockedError) Unwrap() error { return ErrBlockedByRobots }

type robotsEntry struct {
	rules       robotsRules
	unreachable string
	expires     time.Time
}

type RobotsChecker struct {
	client    *http.Client
	clock     app.Clock
	limiter   app.RateLimiter
	userAgent string

	mu      sync.Mutex
	entries map[string]robotsEntry
}

func NewRobotsChecker(client *http.Client, clock app.Clock, limiter app.RateLimiter, userAgent string) *RobotsChecker {
	return &RobotsChecker{
		client:    client,
		clock:     clock,
		limiter:   limiter,
		userAgent: userAgent,
		entries:   map[string]robotsEntry{},
	}
}

func (c *RobotsChecker) Check(ctx context.Context, target *url.URL) error {
	if target == nil || target.Host == "" {
		return errors.New("check robots.txt: the URL has no host")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("check robots.txt of %s: %w", target.Host, err)
	}
	entry, err := c.entry(ctx, target.Scheme, target.Host)
	if err != nil {
		return err
	}
	if entry.unreachable != "" {
		return fmt.Errorf("%w: %s: %s", ErrRobotsUnreachable, target.Host, entry.unreachable)
	}
	if rule, blocked := entry.rules.blocking(target.RequestURI()); blocked {
		return &BlockedError{URL: target.String(), Rule: rule}
	}
	return nil
}

func (c *RobotsChecker) entry(ctx context.Context, scheme, host string) (robotsEntry, error) {
	key := strings.ToLower(scheme + "://" + host)
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached, ok := c.entries[key]; ok && c.clock.Now().Before(cached.expires) {
		return cached, nil
	}
	fetched, err := c.fetch(ctx, key, host)
	if err != nil {
		return robotsEntry{}, err
	}
	c.entries[key] = fetched
	return fetched, nil
}

func (c *RobotsChecker) fetch(ctx context.Context, origin, host string) (robotsEntry, error) {
	if err := c.limiter.Wait(ctx, host); err != nil {
		return robotsEntry{}, fmt.Errorf("wait before robots.txt of %s: %w", host, err)
	}
	now := c.clock.Now()
	exchangeCtx, cancel := c.exchangeContext(ctx)
	defer cancel()
	resp, err := c.get(exchangeCtx, origin+"/robots.txt")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return robotsEntry{}, fmt.Errorf("fetch robots.txt of %s: %w", host, ctxErr)
		}
		return unreachableRobots(now, err.Error()), nil
	}
	entry := c.readRobots(resp, now)
	if err := resp.Body.Close(); err != nil {
		return unreachableRobots(now, fmt.Sprintf("close body: %v", err)), nil
	}
	return entry, nil
}

func (c *RobotsChecker) exchangeContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.client.Timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, c.client.Timeout)
}

func (c *RobotsChecker) get(ctx context.Context, target string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("build robots.txt request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	client := *c.client
	client.CheckRedirect = func(_ *http.Request, via []*http.Request) error {
		if len(via) > robotsMaxRedirects {
			return fmt.Errorf("stopped after %d redirects", robotsMaxRedirects)
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch robots.txt: %w", err)
	}
	return resp, nil
}

func (c *RobotsChecker) readRobots(resp *http.Response, now time.Time) robotsEntry {
	code := resp.StatusCode
	switch {
	case code >= 200 && code < 300:
		body, err := io.ReadAll(io.LimitReader(resp.Body, robotsMaxBytes))
		if err != nil {
			return unreachableRobots(now, fmt.Sprintf("read body: %v", err))
		}
		return robotsEntry{rules: parseRobots(string(body), RobotsToken), expires: now.Add(robotsCacheTime)}
	case code == http.StatusUnauthorized || code == http.StatusForbidden || code == http.StatusTooManyRequests:
		return unreachableRobots(now, fmt.Sprintf("status %d", code))
	case code >= 400 && code < 500:
		return robotsEntry{expires: now.Add(robotsCacheTime)}
	}
	return unreachableRobots(now, fmt.Sprintf("status %d", code))
}

func unreachableRobots(now time.Time, reason string) robotsEntry {
	return robotsEntry{unreachable: reason, expires: now.Add(robotsRetryTime)}
}
