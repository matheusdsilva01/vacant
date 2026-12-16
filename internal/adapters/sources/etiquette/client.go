package etiquette

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	defaultTimeout      = 15 * time.Second
	defaultMaxBodyBytes = 2 << 20
	defaultMaxRedirects = 5
)

var (
	ErrBodyTooLarge     = errors.New("response body over the size limit")
	ErrTooManyRedirects = errors.New("too many redirects")
)

type ClientConfig struct {
	Version      string
	Timeout      time.Duration
	MaxBodyBytes int64
	MaxRedirects int
}

func DefaultClientConfig(version string) ClientConfig {
	return ClientConfig{
		Version:      version,
		Timeout:      defaultTimeout,
		MaxBodyBytes: defaultMaxBodyBytes,
		MaxRedirects: defaultMaxRedirects,
	}
}

type Response struct {
	StatusCode  int
	Header      http.Header
	Body        []byte
	NotModified bool
}

type cachedPage struct {
	etag         string
	lastModified string
	body         []byte
}

type Client struct {
	http         *http.Client
	userAgent    string
	timeout      time.Duration
	maxBodyBytes int64

	mu    sync.Mutex
	pages map[string]cachedPage
}

func NewClient(cfg ClientConfig) *Client {
	maxRedirects := cfg.MaxRedirects
	return &Client{
		http: &http.Client{
			Timeout: cfg.Timeout,
			CheckRedirect: func(_ *http.Request, via []*http.Request) error {
				if len(via) > maxRedirects {
					return fmt.Errorf("%w: stopped after %d", ErrTooManyRedirects, maxRedirects)
				}
				return nil
			},
		},
		userAgent:    UserAgent(cfg.Version),
		timeout:      cfg.Timeout,
		maxBodyBytes: cfg.MaxBodyBytes,
		pages:        map[string]cachedPage{},
	}
}

func (c *Client) Get(ctx context.Context, target string) (Response, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Response{}, fmt.Errorf("build request for %s: %w", target, err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	cached := c.cached(target)
	setValidators(req.Header, cached)
	resp, err := c.http.Do(req)
	if err != nil {
		return Response{}, fmt.Errorf("get %s: %w", target, err)
	}
	body, readErr := c.readBody(resp.Body)
	if closeErr := resp.Body.Close(); readErr == nil && closeErr != nil {
		readErr = fmt.Errorf("close body: %w", closeErr)
	}
	if readErr != nil {
		return Response{}, fmt.Errorf("read %s: %w", target, readErr)
	}
	return c.answer(target, resp, body, cached), nil
}

func (c *Client) answer(target string, resp *http.Response, body []byte, cached cachedPage) Response {
	answer := Response{StatusCode: resp.StatusCode, Header: resp.Header, Body: body}
	switch resp.StatusCode {
	case http.StatusNotModified:
		answer.NotModified = true
		answer.Body = cached.body
	case http.StatusOK:
		c.remember(target, resp.Header, body)
	}
	return answer
}

func (c *Client) readBody(body io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, c.maxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(data)) > c.maxBodyBytes {
		return nil, fmt.Errorf("%w of %d bytes", ErrBodyTooLarge, c.maxBodyBytes)
	}
	if len(data) == 0 {
		return nil, nil
	}
	return data, nil
}

func setValidators(header http.Header, page cachedPage) {
	if page.etag != "" {
		header.Set("If-None-Match", page.etag)
	}
	if page.lastModified != "" {
		header.Set("If-Modified-Since", page.lastModified)
	}
}

func (c *Client) cached(target string) cachedPage {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pages[target]
}

func (c *Client) remember(target string, header http.Header, body []byte) {
	page := cachedPage{etag: header.Get("ETag"), lastModified: header.Get("Last-Modified"), body: body}
	c.mu.Lock()
	defer c.mu.Unlock()
	if page.etag == "" && page.lastModified == "" {
		delete(c.pages, target)
		return
	}
	c.pages[target] = page
}
