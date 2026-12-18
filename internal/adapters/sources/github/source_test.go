package github_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"vacant/internal/adapters/sources/etiquette"
	"vacant/internal/adapters/sources/github"
	"vacant/internal/app"
	"vacant/internal/testkit"
)

var testStart = time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)

type seenRequest struct {
	path      string
	query     string
	userAgent string
}

type issuesHost struct {
	base    string
	mu      sync.Mutex
	seen    []seenRequest
	respond func(w http.ResponseWriter, call int)
}

func (h *issuesHost) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/robots.txt" {
		http.NotFound(w, r)
		return
	}
	h.mu.Lock()
	h.seen = append(h.seen, seenRequest{
		path:      r.URL.Path,
		query:     r.URL.RawQuery,
		userAgent: r.Header.Get("User-Agent"),
	})
	call := len(h.seen)
	h.mu.Unlock()
	h.respond(w, call)
}

func (h *issuesHost) requests() []seenRequest {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]seenRequest(nil), h.seen...)
}

func startHost(t *testing.T, respond func(w http.ResponseWriter, call int)) *issuesHost {
	t.Helper()
	host := &issuesHost{respond: respond}
	host.base = testkit.NewServer(t, host).URL
	return host
}

func writeText(t *testing.T, w http.ResponseWriter, body []byte) {
	t.Helper()
	if written, err := w.Write(body); err != nil || written != len(body) {
		t.Errorf("write body: %d of %d bytes: %v", written, len(body), err)
	}
}

func answerFixture(t *testing.T, name string) func(http.ResponseWriter, int) {
	body := testkit.LoadFixture(t, name)
	return func(w http.ResponseWriter, _ int) {
		writeText(t, w, body)
	}
}

type rig struct {
	source *github.Source
	sleeps []time.Duration
}

func newRig(t *testing.T, host *issuesHost) *rig {
	t.Helper()
	r := &rig{}
	clock := testkit.NewFakeClock(testStart)
	sleep := func(_ context.Context, d time.Duration) error {
		r.sleeps = append(r.sleeps, d)
		clock.Advance(d)
		return nil
	}
	client := etiquette.NewClient(etiquette.DefaultClientConfig("1.2.3"), clock, sleep)
	source, err := github.NewSource(client, github.Config{
		BaseURL: host.base,
		Owner:   "example-org",
		Repo:    "jobs",
	})
	if err != nil {
		t.Fatalf("new source: %v", err)
	}
	r.source = source
	return r
}

func (r *rig) fetch(t *testing.T) []app.RawJob {
	t.Helper()
	jobs, err := r.source.Fetch(context.Background())
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	return jobs
}

func (r *rig) fetchError(t *testing.T) error {
	t.Helper()
	jobs, err := r.source.Fetch(context.Background())
	if err == nil {
		t.Fatal("fetch succeeded, want an error")
	}
	if jobs != nil {
		t.Errorf("raw jobs = %+v, want none with an error", jobs)
	}
	return fmt.Errorf("fetch in test: %w", err)
}

func newConfigError(t *testing.T, cfg github.Config) error {
	t.Helper()
	source, err := github.NewSource(idleClient(), cfg)
	if err == nil {
		t.Errorf("config %+v accepted as %v, want an error", cfg, source)
	}
	return fmt.Errorf("new source in test: %w", err)
}

func idleClient() *etiquette.Client {
	return etiquette.NewClient(etiquette.DefaultClientConfig("1"), testkit.NewFakeClock(testStart), nil)
}

func TestSourceNameFollowsADR010(t *testing.T) {
	host := startHost(t, answerFixture(t, "issues.json"))

	if got := newRig(t, host).source.Name(); got != "github:example-org/jobs" {
		t.Errorf("name = %q, want github:example-org/jobs", got)
	}
}

func TestNewSourceRejectsANameOverTheLimit(t *testing.T) {
	cfg := github.Config{
		BaseURL: "http://127.0.0.1",
		Owner:   strings.Repeat("o", 20),
		Repo:    strings.Repeat("r", 14),
	}

	if err := newConfigError(t, cfg); !errors.Is(err, github.ErrInvalidConfig) {
		t.Errorf("error = %v, want ErrInvalidConfig", err)
	}
}

func TestNewSourceRejectsAnIncompleteConfig(t *testing.T) {
	for _, cfg := range []github.Config{
		{BaseURL: "http://127.0.0.1", Repo: "jobs"},
		{BaseURL: "http://127.0.0.1", Owner: "example-org"},
		{Owner: "example-org", Repo: "jobs"},
	} {
		if err := newConfigError(t, cfg); !errors.Is(err, github.ErrInvalidConfig) {
			t.Errorf("error = %v, want ErrInvalidConfig", err)
		}
	}
}

func TestFetchReturnsTheRawJobsOfTheIssues(t *testing.T) {
	host := startHost(t, answerFixture(t, "issues.json"))

	got := newRig(t, host).fetch(t)

	want := []app.RawJob{
		{
			SourceName:  "github:example-org/jobs",
			SourceURL:   "https://jobs.example/issues/101",
			Title:       "[Remote] Backend Developer at Example Co",
			Body:        "### Location\n\nBrazil\n\n### Salary\n\n5000 BRL per month",
			PublishedAt: time.Date(2026, time.November, 7, 10, 30, 0, 0, time.UTC),
		},
		{
			SourceName:  "github:example-org/jobs",
			SourceURL:   "https://jobs.example/issues/103",
			Title:       "DevOps Engineer at Other Co",
			PublishedAt: time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC),
		},
	}
	if len(got) != len(want) {
		t.Fatalf("raw jobs = %+v, want %d jobs and no pull request", got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("raw job %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestFetchAsksForTheOpenIssuesOfTheRepository(t *testing.T) {
	host := startHost(t, answerFixture(t, "issues.json"))

	newRig(t, host).fetch(t)

	seen := host.requests()
	if len(seen) != 1 {
		t.Fatalf("requests = %+v, want 1", seen)
	}
	if seen[0].path != "/repos/example-org/jobs/issues" {
		t.Errorf("path = %q, want /repos/example-org/jobs/issues", seen[0].path)
	}
	wantQuery := "state=open&sort=created&direction=desc&per_page=50"
	if seen[0].query != wantQuery {
		t.Errorf("query = %q, want %q", seen[0].query, wantQuery)
	}
}

func TestFetchUsesTheIdentifyingUserAgentAndTheRateLimit(t *testing.T) {
	host := startHost(t, answerFixture(t, "issues.json"))
	rig := newRig(t, host)

	for range 2 {
		rig.fetch(t)
	}

	seen := host.requests()
	if len(seen) != 2 {
		t.Fatalf("requests = %+v, want 2", seen)
	}
	for _, request := range seen {
		if request.userAgent != etiquette.UserAgent("1.2.3") {
			t.Errorf("User-Agent = %q, want %q", request.userAgent, etiquette.UserAgent("1.2.3"))
		}
	}
	if len(rig.sleeps) == 0 || rig.sleeps[len(rig.sleeps)-1] != 5*time.Second {
		t.Errorf("sleeps = %v, want the last wait to be 5s", rig.sleeps)
	}
}

func TestFetchReturnsNoJobWhenNothingChanged(t *testing.T) {
	host := startHost(t, func(w http.ResponseWriter, _ int) {
		w.WriteHeader(http.StatusNotModified)
	})

	if got := newRig(t, host).fetch(t); len(got) != 0 {
		t.Errorf("raw jobs = %+v, want none for a 304", got)
	}
}

func TestFetchReturnsNoJobForAnEmptyList(t *testing.T) {
	host := startHost(t, func(w http.ResponseWriter, _ int) {
		writeText(t, w, []byte("[]"))
	})

	if got := newRig(t, host).fetch(t); len(got) != 0 {
		t.Errorf("raw jobs = %+v, want none", got)
	}
}

func TestFetchFailsOnABadResponseAndReturnsNoJob(t *testing.T) {
	cases := map[string]func(http.ResponseWriter, int){
		"empty body": func(http.ResponseWriter, int) {},
		"not json": func(w http.ResponseWriter, _ int) {
			writeText(t, w, []byte("<html>oops</html>"))
		},
		"object instead of list": func(w http.ResponseWriter, _ int) {
			writeText(t, w, []byte(`{"message":"Not Found"}`))
		},
		"truncated json": func(w http.ResponseWriter, _ int) {
			writeText(t, w, []byte(`[{"number":1,"html_url":"https://jobs.example/issues/1"`))
		},
		"issue without a title": answerFixture(t, "issue-without-title.json"),
		"server error": func(w http.ResponseWriter, _ int) {
			w.WriteHeader(http.StatusInternalServerError)
		},
		"not found": func(w http.ResponseWriter, _ int) {
			w.WriteHeader(http.StatusNotFound)
		},
	}
	for name, respond := range cases {
		t.Run(name, func(t *testing.T) {
			err := newRig(t, startHost(t, respond)).fetchError(t)

			if !errors.Is(err, github.ErrUnexpected) {
				t.Errorf("error = %v, want ErrUnexpected", err)
			}
		})
	}
}

func TestFetchSeparatesARateLimitFromARefusal(t *testing.T) {
	limited := func(w http.ResponseWriter, _ int) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusForbidden)
	}
	retryAfter := func(w http.ResponseWriter, _ int) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	refused := func(w http.ResponseWriter, _ int) {
		w.WriteHeader(http.StatusForbidden)
	}

	for name, respond := range map[string]func(http.ResponseWriter, int){
		"remaining 0": limited,
		"retry-after": retryAfter,
	} {
		t.Run(name, func(t *testing.T) {
			err := newRig(t, startHost(t, respond)).fetchError(t)

			if !errors.Is(err, github.ErrRateLimited) {
				t.Errorf("error = %v, want ErrRateLimited", err)
			}
		})
	}
	t.Run("plain 403", func(t *testing.T) {
		err := newRig(t, startHost(t, refused)).fetchError(t)

		if errors.Is(err, github.ErrRateLimited) {
			t.Errorf("error = %v, want a refusal that is not a rate limit", err)
		}
	})
}
