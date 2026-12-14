package etiquette_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"vacant/internal/adapters/sources/etiquette"
	"vacant/internal/testkit"
)

type robotsHost struct {
	t          *testing.T
	base       string
	mu         sync.Mutex
	status     int
	body       string
	robotsHits int
	otherHits  int
	agent      string
}

func (h *robotsHost) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.URL.Path != "/robots.txt" {
		h.otherHits++
		w.WriteHeader(http.StatusOK)
		return
	}
	h.robotsHits++
	h.agent = r.Header.Get("User-Agent")
	w.WriteHeader(h.status)
	if written, err := io.WriteString(w, h.body); err != nil || written != len(h.body) {
		h.t.Errorf("write robots.txt: %d of %d bytes: %v", written, len(h.body), err)
	}
}

func (h *robotsHost) set(status int, body string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.status, h.body = status, body
}

func (h *robotsHost) robotsRequests() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.robotsHits
}

func (h *robotsHost) otherRequests() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.otherHits
}

func startHost(t *testing.T, status int, body string) *robotsHost {
	t.Helper()
	host := &robotsHost{t: t, status: status, body: body}
	host.base = testkit.NewServer(t, host).URL
	return host
}

type robotsRig struct {
	checker *etiquette.RobotsChecker
	clock   *testkit.FakeClock
	limiter *testkit.FakeRateLimiter
}

func newRobotsRig() robotsRig {
	clock := testkit.NewFakeClock(testStart)
	limiter := testkit.NewFakeRateLimiter()
	return robotsRig{
		checker: etiquette.NewRobotsChecker(&http.Client{}, clock, limiter, etiquette.UserAgent("test")),
		clock:   clock,
		limiter: limiter,
	}
}

func parseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func (r robotsRig) check(t *testing.T, host *robotsHost, path string) error {
	t.Helper()
	if err := r.checker.Check(context.Background(), parseURL(t, host.base+path)); err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	return nil
}

func (r robotsRig) probe(t *testing.T, host *robotsHost, path string) {
	t.Helper()
	if err := r.check(t, host, path); err != nil && !errors.Is(err, etiquette.ErrBlockedByRobots) {
		t.Fatalf("Check(%q): %v", path, err)
	}
}

func TestRobotsCheckerBlocksADisallowedPathAndNamesTheRule(t *testing.T) {
	host := startHost(t, http.StatusOK, "User-agent: *\nDisallow: /private/\n")
	rig := newRobotsRig()

	err := rig.check(t, host, "/private/jobs")
	if !errors.Is(err, etiquette.ErrBlockedByRobots) {
		t.Fatalf("error %v, want ErrBlockedByRobots", err)
	}
	var blocked *etiquette.BlockedError
	if !errors.As(err, &blocked) || blocked.Rule != "Disallow: /private/" {
		t.Fatalf("error %v, want the rule %q", err, "Disallow: /private/")
	}
	if robots, other := host.robotsRequests(), host.otherRequests(); robots != 1 || other != 0 {
		t.Fatalf("hits robots=%d other=%d, want 1 and 0", robots, other)
	}
}

func TestRobotsCheckerAllowsAPathNoRuleMatches(t *testing.T) {
	host := startHost(t, http.StatusOK, "User-agent: *\nDisallow: /private/\n")
	if err := newRobotsRig().check(t, host, "/jobs"); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestRobotsCheckerSendsTheIdentifyingUserAgent(t *testing.T) {
	host := startHost(t, http.StatusOK, "")
	if err := newRobotsRig().check(t, host, "/"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if want := "Vacant/test (+" + etiquette.ProjectURL + ")"; host.agent != want {
		t.Fatalf("User-Agent %q, want %q", host.agent, want)
	}
}

func TestRobotsCheckerWaitsOnTheRateLimiterBeforeFetching(t *testing.T) {
	host := startHost(t, http.StatusOK, "")
	rig := newRobotsRig()
	if err := rig.check(t, host, "/"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	want := []string{parseURL(t, host.base).Host}
	if got := rig.limiter.Hosts(); !slices.Equal(got, want) {
		t.Fatalf("limiter hosts %v, want %v", got, want)
	}
}

func TestRobotsCheckerRulesTable(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		path    string
		blocked string
	}{
		{"empty file allows all", "", "/a", ""},
		{"empty disallow allows all", "User-agent: *\nDisallow:\n", "/a", ""},
		{"disallow all", "User-agent: *\nDisallow: /\n", "/a", "Disallow: /"},
		{"vacant group beats star group", "User-agent: *\nDisallow: /\n\nUser-agent: Vacant\nAllow: /\n", "/a", ""},
		{"vacant group is matched without case", "User-agent: *\nAllow: /\n\nuser-agent: VACANT\ndisallow: /a\n", "/a/b", "disallow: /a"},
		{"star group applies without a vacant group", "User-agent: otherbot\nAllow: /\n\nUser-agent: *\nDisallow: /a\n", "/a", "Disallow: /a"},
		{"another bot group is ignored", "User-agent: otherbot\nDisallow: /\n", "/a", ""},
		{"two agent lines share one group", "User-agent: otherbot\nUser-agent: Vacant\nDisallow: /a\n", "/a", "Disallow: /a"},
		{"groups of the same agent are merged", "User-agent: Vacant\nDisallow: /a\n\nUser-agent: Vacant\nDisallow: /b\n", "/b", "Disallow: /b"},
		{"longest rule wins for allow", "User-agent: *\nDisallow: /a/\nAllow: /a/b\n", "/a/b/c", ""},
		{"longest rule wins for disallow", "User-agent: *\nAllow: /a/\nDisallow: /a/b\n", "/a/b/c", "Disallow: /a/b"},
		{"allow wins a tie", "User-agent: *\nDisallow: /x\nAllow: /x\n", "/x", ""},
		{"wildcard", "User-agent: *\nDisallow: /*/draft\n", "/jobs/draft", "Disallow: /*/draft"},
		{"wildcard does not match another path", "User-agent: *\nDisallow: /*/draft\n", "/jobs/final", ""},
		{"end anchor blocks the end", "User-agent: *\nDisallow: /*.json$\n", "/data.json", "Disallow: /*.json$"},
		{"end anchor allows a longer path", "User-agent: *\nDisallow: /*.json$\n", "/data.jsonl", ""},
		{"end anchor allows a query", "User-agent: *\nDisallow: /*.json$\n", "/data.json?page=2", ""},
		{"query is part of the path", "User-agent: *\nDisallow: /search?q=\n", "/search?q=go", "Disallow: /search?q="},
		{"comments and blank lines", "# note\n\nUser-agent: * # all\nDisallow: /a # no\n", "/a", "Disallow: /a"},
		{"byte order mark", "\xef\xbb\xbfUser-agent: *\nDisallow: /a\n", "/a", "Disallow: /a"},
		{"windows line endings", "User-agent: *\r\nDisallow: /a\r\n", "/a", "Disallow: /a"},
		{"unknown lines are ignored", "User-agent: *\nCrawl-delay: 10\nSitemap: /s.xml\nDisallow: /a\n", "/a", "Disallow: /a"},
		{"rule before any agent is ignored", "Disallow: /a\nUser-agent: *\nAllow: /\n", "/a", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			host := startHost(t, http.StatusOK, c.file)
			err := newRobotsRig().check(t, host, c.path)
			if c.blocked == "" {
				if err != nil {
					t.Fatalf("Check(%q): %v", c.path, err)
				}
				return
			}
			var blocked *etiquette.BlockedError
			if !errors.As(err, &blocked) || blocked.Rule != c.blocked {
				t.Fatalf("Check(%q) = %v, want the rule %q", c.path, err, c.blocked)
			}
		})
	}
}

func TestRobotsCheckerFollowsRobotsTxtAnswersOfAdr007(t *testing.T) {
	cases := []struct {
		status      int
		unreachable bool
	}{
		{http.StatusOK, false},
		{http.StatusNotFound, false},
		{http.StatusGone, false},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, true},
		{http.StatusForbidden, true},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusServiceUnavailable, true},
	}
	for _, c := range cases {
		t.Run(fmt.Sprint(c.status), func(t *testing.T) {
			host := startHost(t, c.status, "User-agent: *\nAllow: /\n")
			err := newRobotsRig().check(t, host, "/jobs")
			if !c.unreachable {
				if err != nil {
					t.Fatalf("status %d: %v", c.status, err)
				}
				return
			}
			if !errors.Is(err, etiquette.ErrRobotsUnreachable) {
				t.Fatalf("status %d: error %v, want ErrRobotsUnreachable", c.status, err)
			}
			if errors.Is(err, etiquette.ErrBlockedByRobots) {
				t.Fatalf("status %d: an unreachable file is not a rule", c.status)
			}
		})
	}
}

func TestRobotsCheckerDisallowsEverythingWhenTheHostIsDown(t *testing.T) {
	host := &robotsHost{t: t, status: http.StatusOK}
	server := testkit.NewServer(t, host)
	host.base = server.URL
	server.Close()
	err := newRobotsRig().check(t, host, "/jobs")
	if !errors.Is(err, etiquette.ErrRobotsUnreachable) {
		t.Fatalf("error %v, want ErrRobotsUnreachable", err)
	}
}

func redirectingHost(t *testing.T, hops int) *robotsHost {
	t.Helper()
	const body = "User-agent: *\nDisallow: /a\n"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		done := 0
		if r.URL.Path != "/robots.txt" {
			var err error
			if done, err = strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/hop/")); err != nil {
				t.Errorf("unexpected path %q", r.URL.Path)
			}
		}
		if done >= hops {
			if written, err := io.WriteString(w, body); err != nil || written != len(body) {
				t.Errorf("write: %d of %d bytes: %v", written, len(body), err)
			}
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/hop/%d", done+1), http.StatusFound)
	})
	return &robotsHost{t: t, base: testkit.NewServer(t, handler).URL}
}

func TestRobotsCheckerFollowsFiveRedirectsOfRobotsTxt(t *testing.T) {
	host := redirectingHost(t, 5)
	err := newRobotsRig().check(t, host, "/a")
	if !errors.Is(err, etiquette.ErrBlockedByRobots) {
		t.Fatalf("error %v, want the rule found after five redirects", err)
	}
}

func TestRobotsCheckerTreatsSixRedirectsOfRobotsTxtAsUnreachable(t *testing.T) {
	host := redirectingHost(t, 6)
	err := newRobotsRig().check(t, host, "/jobs")
	if !errors.Is(err, etiquette.ErrRobotsUnreachable) {
		t.Fatalf("error %v, want ErrRobotsUnreachable", err)
	}
}

func TestRobotsCheckerReadsOnlyTheFirst512KiB(t *testing.T) {
	padding := strings.Repeat("# padding\n", 60*1024)
	file := "User-agent: *\nDisallow: /early\n" + padding + "Disallow: /late\n"
	host := startHost(t, http.StatusOK, file)
	rig := newRobotsRig()
	if err := rig.check(t, host, "/late"); err != nil {
		t.Fatalf("a rule past the limit applied: %v", err)
	}
	if err := rig.check(t, host, "/early"); !errors.Is(err, etiquette.ErrBlockedByRobots) {
		t.Fatalf("error %v, want the early rule", err)
	}
}

func TestRobotsCheckerCachesTheFileForTwentyFourHours(t *testing.T) {
	host := startHost(t, http.StatusOK, "User-agent: *\nDisallow: /a\n")
	rig := newRobotsRig()
	for _, path := range []string{"/x", "/y", "/a"} {
		rig.probe(t, host, path)
	}
	if robots := host.robotsRequests(); robots != 1 {
		t.Fatalf("%d fetches inside the cache time, want 1", robots)
	}
	rig.clock.Advance(24*time.Hour - time.Second)
	if err := rig.check(t, host, "/x"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if robots := host.robotsRequests(); robots != 1 {
		t.Fatalf("%d fetches before 24 hours, want 1", robots)
	}
	rig.clock.Advance(time.Second)
	host.set(http.StatusOK, "User-agent: *\nDisallow: /x\n")
	if err := rig.check(t, host, "/x"); !errors.Is(err, etiquette.ErrBlockedByRobots) {
		t.Fatalf("error %v, want the new rule after 24 hours", err)
	}
	if robots := host.robotsRequests(); robots != 2 {
		t.Fatalf("%d fetches after 24 hours, want 2", robots)
	}
}

func TestRobotsCheckerRetriesAnUnreachableFileAfterAnHour(t *testing.T) {
	host := startHost(t, http.StatusServiceUnavailable, "")
	rig := newRobotsRig()
	for range 3 {
		if err := rig.check(t, host, "/jobs"); !errors.Is(err, etiquette.ErrRobotsUnreachable) {
			t.Fatalf("error %v, want ErrRobotsUnreachable", err)
		}
	}
	if robots := host.robotsRequests(); robots != 1 {
		t.Fatalf("%d fetches in a loop, want 1", robots)
	}
	host.set(http.StatusOK, "User-agent: *\nAllow: /\n")
	rig.clock.Advance(time.Hour)
	if err := rig.check(t, host, "/jobs"); err != nil {
		t.Fatalf("Check after the host recovered: %v", err)
	}
	if robots := host.robotsRequests(); robots != 2 {
		t.Fatalf("%d fetches after an hour, want 2", robots)
	}
}

func TestRobotsCheckerNeverRequestsTheTargetPath(t *testing.T) {
	host := startHost(t, http.StatusOK, "User-agent: *\nDisallow: /\n")
	rig := newRobotsRig()
	rig.probe(t, host, "/jobs")
	rig.probe(t, host, "/other")
	if other := host.otherRequests(); other != 0 {
		t.Fatalf("%d requests to a disallowed path", other)
	}
}

func TestRobotsCheckerRejectsAURLWithoutAHost(t *testing.T) {
	err := newRobotsRig().checker.Check(context.Background(), &url.URL{Path: "/jobs"})
	if err == nil {
		t.Fatal("Check accepted a URL without a host")
	}
}

func TestRobotsCheckerStopsOnACancelledContext(t *testing.T) {
	host := startHost(t, http.StatusOK, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := newRobotsRig().checker.Check(ctx, parseURL(t, host.base+"/jobs"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
}

func TestRobotsCheckerStopsWhenTheRateLimiterFails(t *testing.T) {
	host := startHost(t, http.StatusOK, "")
	clock := testkit.NewFakeClock(testStart)
	boom := errors.New("limiter failed")
	checker := etiquette.NewRobotsChecker(&http.Client{}, clock, failingLimiter{err: boom}, etiquette.UserAgent("test"))
	err := checker.Check(context.Background(), parseURL(t, host.base+"/jobs"))
	if !errors.Is(err, boom) {
		t.Fatalf("error %v, want %v", err, boom)
	}
}

type failingLimiter struct{ err error }

func (l failingLimiter) Wait(context.Context, string) error { return l.err }
