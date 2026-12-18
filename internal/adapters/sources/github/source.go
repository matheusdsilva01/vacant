package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"vacant/internal/adapters/sources/etiquette"
	"vacant/internal/app"
)

const (
	namePrefix    = "github:"
	maxNameLength = 40
	issuesQuery   = "state=open&sort=created&direction=desc&per_page=50"
)

var (
	ErrRateLimited   = errors.New("github rate limit")
	ErrUnexpected    = errors.New("unexpected github response")
	ErrInvalidConfig = errors.New("invalid github source config")
)

type Config struct {
	BaseURL string
	Owner   string
	Repo    string
}

type Source struct {
	client *etiquette.Client
	name   string
	target string
}

type issue struct {
	HTMLURL     string          `json:"html_url"`
	Title       string          `json:"title"`
	Body        *string         `json:"body"`
	CreatedAt   time.Time       `json:"created_at"`
	PullRequest json.RawMessage `json:"pull_request"`
}

func NewSource(client *etiquette.Client, cfg Config) (*Source, error) {
	if cfg.BaseURL == "" || cfg.Owner == "" || cfg.Repo == "" {
		return nil, fmt.Errorf("%w: base URL, owner and repo are required", ErrInvalidConfig)
	}
	name := namePrefix + cfg.Owner + "/" + cfg.Repo
	if len([]rune(name)) > maxNameLength {
		return nil, fmt.Errorf("%w: name %q is over %d characters", ErrInvalidConfig, name, maxNameLength)
	}
	target := strings.TrimRight(cfg.BaseURL, "/") + "/repos/" +
		url.PathEscape(cfg.Owner) + "/" + url.PathEscape(cfg.Repo) + "/issues?" + issuesQuery
	return &Source{client: client, name: name, target: target}, nil
}

func (s *Source) Name() string {
	return s.name
}

func (s *Source) Fetch(ctx context.Context) ([]app.RawJob, error) {
	resp, err := s.client.Get(ctx, s.target)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", s.name, err)
	}
	if resp.NotModified {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: %w", s.name, statusError(resp))
	}
	jobs, err := s.parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", s.name, err)
	}
	return jobs, nil
}

func statusError(resp etiquette.Response) error {
	limited := resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusForbidden &&
			(resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != "")
	if limited {
		return fmt.Errorf("%w: status %d", ErrRateLimited, resp.StatusCode)
	}
	return fmt.Errorf("%w: status %d", ErrUnexpected, resp.StatusCode)
}

func (s *Source) parse(body []byte) ([]app.RawJob, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("%w: empty body", ErrUnexpected)
	}
	var issues []issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("%w: decode issues: %w", ErrUnexpected, err)
	}
	var jobs []app.RawJob
	for i, item := range issues {
		if len(item.PullRequest) > 0 && string(item.PullRequest) != "null" {
			continue
		}
		if item.HTMLURL == "" || strings.TrimSpace(item.Title) == "" || item.CreatedAt.IsZero() {
			return nil, fmt.Errorf("%w: issue %d lacks a URL, a title or a creation date", ErrUnexpected, i)
		}
		raw := app.RawJob{
			SourceName:  s.name,
			SourceURL:   item.HTMLURL,
			Title:       item.Title,
			PublishedAt: item.CreatedAt,
		}
		if item.Body != nil {
			raw.Body = *item.Body
		}
		jobs = append(jobs, raw)
	}
	return jobs, nil
}
