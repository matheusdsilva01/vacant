package etiquette_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"vacant/internal/adapters/sources/etiquette"
	"vacant/internal/app"
	"vacant/internal/testkit"
)

const testInterval = 5 * time.Second

var testStart = time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)

type limiterRig struct {
	limiter   *etiquette.HostLimiter
	clock     *testkit.FakeClock
	durations []time.Duration
	err       error
}

func (r *limiterRig) sleep(ctx context.Context, d time.Duration) error {
	if r.err != nil {
		return r.err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("sleep: %w", err)
	}
	r.durations = append(r.durations, d)
	r.clock.Advance(d)
	return nil
}

func newLimiterRig() *limiterRig {
	rig := &limiterRig{clock: testkit.NewFakeClock(testStart)}
	rig.limiter = etiquette.NewHostLimiter(rig.clock, testInterval, rig.sleep)
	return rig
}

func mustWait(t *testing.T, limiter app.RateLimiter, host string) {
	t.Helper()
	if err := limiter.Wait(context.Background(), host); err != nil {
		t.Fatalf("Wait(%q): %v", host, err)
	}
}

func TestHostLimiterLetsTheFirstRequestToAHostGoAtOnce(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "example.com")
	if len(rig.durations) != 0 {
		t.Fatalf("first request waited %v", rig.durations)
	}
}

func TestHostLimiterMakesTheSecondRequestToOneHostWaitForTheInterval(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "example.com")
	mustWait(t, rig.limiter, "example.com")
	if want := []time.Duration{testInterval}; !slices.Equal(rig.durations, want) {
		t.Fatalf("waits %v, want %v", rig.durations, want)
	}
	if got := rig.clock.Now().Sub(testStart); got != testInterval {
		t.Fatalf("clock moved %v, want %v", got, testInterval)
	}
}

func TestHostLimiterWaitsOnlyForTheRestOfTheInterval(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "example.com")
	rig.clock.Advance(2 * time.Second)
	mustWait(t, rig.limiter, "example.com")
	if want := []time.Duration{3 * time.Second}; !slices.Equal(rig.durations, want) {
		t.Fatalf("waits %v, want %v", rig.durations, want)
	}
}

func TestHostLimiterDoesNotWaitAfterTheIntervalHasPassed(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "example.com")
	rig.clock.Advance(testInterval)
	mustWait(t, rig.limiter, "example.com")
	if len(rig.durations) != 0 {
		t.Fatalf("waited %v after the interval", rig.durations)
	}
}

func TestHostLimiterKeepsEveryHostApart(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "a.example.com")
	mustWait(t, rig.limiter, "b.example.com")
	if len(rig.durations) != 0 {
		t.Fatalf("a second host waited %v", rig.durations)
	}
}

func TestHostLimiterSpacesThreeRequestsByTheInterval(t *testing.T) {
	rig := newLimiterRig()
	for range 3 {
		mustWait(t, rig.limiter, "example.com")
	}
	if want := []time.Duration{testInterval, testInterval}; !slices.Equal(rig.durations, want) {
		t.Fatalf("waits %v, want %v", rig.durations, want)
	}
	if got := rig.clock.Now().Sub(testStart); got != 2*testInterval {
		t.Fatalf("clock moved %v, want %v", got, 2*testInterval)
	}
}

func TestHostLimiterTreatsHostNamesWithoutCase(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "Example.COM")
	mustWait(t, rig.limiter, "example.com")
	if len(rig.durations) != 1 {
		t.Fatalf("waits %v, want one", rig.durations)
	}
}

func TestHostLimiterStopsOnACancelledContext(t *testing.T) {
	rig := newLimiterRig()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := rig.limiter.Wait(ctx, "example.com")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
}

func TestHostLimiterReturnsTheErrorOfASleepThatFails(t *testing.T) {
	rig := newLimiterRig()
	mustWait(t, rig.limiter, "example.com")
	boom := errors.New("sleep failed")
	rig.err = boom
	if err := rig.limiter.Wait(context.Background(), "example.com"); !errors.Is(err, boom) {
		t.Fatalf("error %v, want %v", err, boom)
	}
}

func TestSleepContextReturnsAtOnceForNoDuration(t *testing.T) {
	if err := etiquette.SleepContext(context.Background(), 0); err != nil {
		t.Fatalf("SleepContext(0): %v", err)
	}
}

func TestSleepContextStopsOnACancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := etiquette.SleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
}

func TestUserAgentNamesTheProjectAndTheVersion(t *testing.T) {
	cases := map[string]string{
		"1.4.0": "Vacant/1.4.0 (+" + etiquette.ProjectURL + ")",
		"":      "Vacant/dev (+" + etiquette.ProjectURL + ")",
	}
	for version, want := range cases {
		if got := etiquette.UserAgent(version); got != want {
			t.Errorf("UserAgent(%q) = %q, want %q", version, got, want)
		}
	}
}
